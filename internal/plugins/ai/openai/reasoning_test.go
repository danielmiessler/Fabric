package openai

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/danielmiessler/fabric/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// catalogServer is a models endpoint with a body and a status that a test can change.
type catalogServer struct {
	*httptest.Server
	body    atomic.Value
	status  atomic.Int32
	calls   atomic.Int32
	delay   time.Duration // each request waits this long before it answers
	arrived chan struct{} // when set, each request sends here before it waits on gate
	gate    chan struct{} // when set, each request waits until it is closed
}

func newCatalogServer(t *testing.T, body string) *catalogServer {
	t.Helper()
	s := &catalogServer{}
	s.body.Store(body)
	s.status.Store(http.StatusOK)
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.calls.Add(1)
		if s.arrived != nil {
			s.arrived <- struct{}{}
		}
		if s.gate != nil {
			<-s.gate
		}
		time.Sleep(s.delay)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(int(s.status.Load()))
		_, _ = io.WriteString(w, s.body.Load().(string))
	}))
	t.Cleanup(s.Close)
	return s
}

func metadataClient(t *testing.T, baseURL, apiKey string) *Client {
	t.Helper()
	client := NewClientCompatible("OpenRouter", baseURL, nil)
	client.SetReasoningOffSource(ReasoningOffModelList)
	client.ApiKey.Value = apiKey
	require.NoError(t, client.configure())
	return client
}

func modelWithReasoning(id, reasoning string) string {
	return fmt.Sprintf(`{"data":[{"id":%q,"reasoning":%s}]}`, id, reasoning)
}

const (
	optionalReasoning  = `{"mandatory":false,"supported_efforts":["high","low","none"]}`
	mandatoryReasoning = `{"mandatory":true,"supported_efforts":["high","low"]}`
)

func captureStderr(t *testing.T, run func()) string {
	t.Helper()
	orig := os.Stderr
	r, w, err := os.Pipe()
	require.NoError(t, err)
	os.Stderr = w
	defer func() { os.Stderr = orig }()
	run()
	require.NoError(t, w.Close())
	out, err := io.ReadAll(r)
	require.NoError(t, err)
	return string(out)
}

// offBodies returns the JSON of both APIs for --thinking=off, and the warnings.
func offBodies(t *testing.T, client *Client, model string) (chatBody, responsesBody map[string]any, warnings string) {
	t.Helper()
	opts := &domain.ChatOptions{Model: model, Thinking: domain.ThinkingOff}
	require.NoError(t, client.prepareReasoning(context.Background(), opts))
	warnings = captureStderr(t, func() {
		chatBody = requestJSON(t, client.buildChatCompletionParams(rawMaxTokensMessages(), opts))
		responsesBody = requestJSON(t, client.buildResponseParams(rawMaxTokensMessages(), opts))
	})
	return
}

func assertEffortNone(t *testing.T, client *Client, model string) {
	t.Helper()
	chatBody, responsesBody, warnings := offBodies(t, client, model)
	assert.Equal(t, "none", chatBody["reasoning_effort"])
	assert.NotContains(t, chatBody, "reasoning")
	assert.Equal(t, map[string]any{"effort": "none"}, responsesBody["reasoning"])
	assert.Empty(t, warnings)
}

func assertOmitted(t *testing.T, client *Client, model, warning string) {
	t.Helper()
	chatBody, responsesBody, warnings := offBodies(t, client, model)
	assert.NotContains(t, chatBody, "reasoning_effort")
	assert.NotContains(t, chatBody, "reasoning")
	assert.NotContains(t, responsesBody, "reasoning")
	assert.Contains(t, warnings, warning)
	assert.Contains(t, warnings, model)
}

const (
	mandatoryWarning = "does not support turning reasoning off"
	unknownWarning   = "cannot verify"
)

// The cases follow the ModelReasoning schema of OpenRouter:
// https://openrouter.ai/docs/guides/best-practices/reasoning-tokens
func TestThinkingOffFromModelMetadata(t *testing.T) {
	tests := []struct {
		name, reasoning, want string // want: none, disabled, mandatory or unknown
	}{
		{"none in the list", optionalReasoning, "none"},
		{"null list accepts all efforts", `{"mandatory":false,"supported_efforts":null}`, "none"},
		{"no list has no effort selection", `{"mandatory":false}`, "disabled"},
		{"list without none", `{"mandatory":false,"supported_efforts":["high","low"]}`, "disabled"},
		{"mandatory", mandatoryReasoning, "mandatory"},
		{"mandatory with null list", `{"mandatory":true,"supported_efforts":null}`, "mandatory"},
		{"mandatory without list", `{"mandatory":true}`, "mandatory"},
		{"null metadata", `null`, "unknown"},
		{"empty metadata", `{}`, "unknown"},
		{"no mandatory field", `{"supported_efforts":["none"]}`, "unknown"},
		{"malformed mandatory", `{"mandatory":"no","supported_efforts":["none"]}`, "unknown"},
		{"malformed list", `{"mandatory":false,"supported_efforts":"none"}`, "unknown"},
		{"malformed metadata", `[1]`, "unknown"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			withTempModelsCache(t)
			client := metadataClient(t, newCatalogServer(t, modelWithReasoning("lab/new-model", tt.reasoning)).URL, "key")

			switch tt.want {
			case "none":
				assertEffortNone(t, client, "lab/new-model")
			case "disabled":
				chatBody, responsesBody, warnings := offBodies(t, client, "lab/new-model")
				assert.Equal(t, map[string]any{"enabled": false}, chatBody["reasoning"])
				assert.NotContains(t, chatBody, "reasoning_effort")
				assert.Equal(t, map[string]any{"enabled": false}, responsesBody["reasoning"])
				assert.Empty(t, warnings)
			case "mandatory":
				assertOmitted(t, client, "lab/new-model", mandatoryWarning)
			default:
				assertOmitted(t, client, "lab/new-model", unknownWarning)
			}
		})
	}
}

// One malformed entry must not hide the metadata of the other models.
func TestThinkingOffMissingAndMixedMetadata(t *testing.T) {
	withTempModelsCache(t)
	client := metadataClient(t, newCatalogServer(t,
		`{"data":[{"id":"plain"},{"id":"bad","reasoning":"x"},{"id":"good","reasoning":`+optionalReasoning+`}]}`).URL, "key")

	assertEffortNone(t, client, "good")
	assertOmitted(t, client, "plain", unknownWarning)
	assertOmitted(t, client, "bad", unknownWarning)
	assertOmitted(t, client, "not-listed", unknownWarning)
}

func TestReasoningMetadataUsesModelDiscovery(t *testing.T) {
	withTempModelsCache(t)
	server := newCatalogServer(t, modelWithReasoning("m", mandatoryReasoning))
	client := metadataClient(t, server.URL, "key")

	_, err := client.ListModels(context.Background())
	require.NoError(t, err)
	assertOmitted(t, client, "m", mandatoryWarning)
	assert.EqualValues(t, 1, server.calls.Load(), "the model list has the metadata, so there is no second request")

	// A refresh of the model list applies the change. A new process reads it from the disk.
	server.body.Store(modelWithReasoning("m", optionalReasoning))
	_, err = client.ListModels(context.Background())
	require.NoError(t, err)
	assertEffortNone(t, client, "m")
	assertEffortNone(t, metadataClient(t, server.URL, "key"), "m")
	assert.EqualValues(t, 2, server.calls.Load())
}

func TestReasoningMetadataIsolation(t *testing.T) {
	dir := withTempModelsCache(t)
	optional := newCatalogServer(t, modelWithReasoning("m", optionalReasoning))
	mandatory := newCatalogServer(t, modelWithReasoning("m", mandatoryReasoning))

	assertEffortNone(t, metadataClient(t, optional.URL, "secret-a"), "m")
	assertOmitted(t, metadataClient(t, mandatory.URL, "secret-a"), "m", mandatoryWarning)

	// A second account on the same endpoint gets its own metadata.
	optional.body.Store(modelWithReasoning("m", mandatoryReasoning))
	assertOmitted(t, metadataClient(t, optional.URL, "secret-b"), "m", mandatoryWarning)
	assertEffortNone(t, metadataClient(t, optional.URL, "secret-a"), "m")

	// The cache must not hold the API key.
	files, err := os.ReadDir(dir)
	require.NoError(t, err)
	assert.Len(t, files, 3)
	for _, f := range files {
		data, err := os.ReadFile(dir + "/" + f.Name())
		require.NoError(t, err)
		assert.NotContains(t, f.Name()+string(data), "secret-")
	}
}

func TestReasoningMetadataStaleAndFailed(t *testing.T) {
	withTempModelsCache(t)
	server := newCatalogServer(t, modelWithReasoning("m", optionalReasoning))
	assertEffortNone(t, metadataClient(t, server.URL, "key"), "m")

	age := func(d time.Duration) {
		client := metadataClient(t, server.URL, "key")
		entry, ok := readCacheEntry(client.GetName(), client.metadataCacheKey(), 0)
		require.True(t, ok)
		entry.FetchedAt = entry.FetchedAt.Add(-d)
		require.NoError(t, writeCacheEntry(client.GetName(), entry))
	}

	// Fabric cannot verify an expired entry when the refresh fails.
	age(modelsCacheTTL + time.Minute)
	server.status.Store(http.StatusInternalServerError)
	before := server.calls.Load()
	for range 3 {
		assertOmitted(t, metadataClient(t, server.URL, "key"), "m", unknownWarning)
	}
	assert.EqualValues(t, before+1, server.calls.Load(), "a failed discovery must not repeat for each inference")

	// After the retry delay, Fabric tries again.
	server.status.Store(http.StatusOK)
	age(reasoningRetryDelay + time.Minute)
	assertEffortNone(t, metadataClient(t, server.URL, "key"), "m")

	// An expired entry gets the new capability.
	age(modelsCacheTTL + time.Minute)
	server.body.Store(modelWithReasoning("m", mandatoryReasoning))
	assertOmitted(t, metadataClient(t, server.URL, "key"), "m", mandatoryWarning)
}

// The memory entry prevents one request for each inference when the disk is read-only.
func TestReasoningMetadataWithoutDiskCache(t *testing.T) {
	orig := modelsCacheDir
	modelsCacheDir = func() (string, error) { return "", os.ErrPermission }
	defer func() { modelsCacheDir = orig }()
	server := newCatalogServer(t, modelWithReasoning("m", optionalReasoning))
	client := metadataClient(t, server.URL, "key")

	for range 3 {
		assertEffortNone(t, client, "m")
	}
	assert.EqualValues(t, 1, server.calls.Load())
}

func TestReasoningDiscoveryOnlyForExplicitOff(t *testing.T) {
	withTempModelsCache(t)
	server := newCatalogServer(t, modelWithReasoning("m", mandatoryReasoning))
	client := metadataClient(t, server.URL, "key")

	for _, level := range []domain.ThinkingLevel{"", "low", "medium", "high", "1024"} {
		opts := &domain.ChatOptions{Model: "m", Thinking: level}
		var chatBody, responsesBody map[string]any
		warnings := captureStderr(t, func() {
			chatBody = requestJSON(t, client.buildChatCompletionParams(rawMaxTokensMessages(), opts))
			responsesBody = requestJSON(t, client.buildResponseParams(rawMaxTokensMessages(), opts))
		})
		assert.Empty(t, warnings)
		if level == "" || level == "1024" {
			assert.NotContains(t, chatBody, "reasoning_effort")
			assert.NotContains(t, responsesBody, "reasoning")
			continue
		}
		assert.Equal(t, string(level), chatBody["reasoning_effort"])
		assert.Equal(t, map[string]any{"effort": string(level)}, responsesBody["reasoning"])
	}
	assert.Zero(t, server.calls.Load())
}

func TestReasoningDiscoveryConcurrent(t *testing.T) {
	withTempModelsCache(t)
	server := newCatalogServer(t, modelWithReasoning("m", optionalReasoning))
	client := metadataClient(t, server.URL, "key")

	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			opts := &domain.ChatOptions{Model: "m", Thinking: domain.ThinkingOff}
			assert.NoError(t, client.prepareReasoning(context.Background(), opts))
			assert.Equal(t, "none", string(client.buildChatCompletionParams(rawMaxTokensMessages(), opts).ReasoningEffort))
		})
		wg.Go(func() {
			_, err := client.ListModels(context.Background())
			assert.NoError(t, err)
		})
	}
	wg.Wait()
	// One metadata request for the eight lookups, plus one model list per ListModels call.
	assert.LessOrEqual(t, server.calls.Load(), int32(9))
}
