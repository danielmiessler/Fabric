package openai

import (
	"context"
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"path"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/danielmiessler/fabric/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// openAIPages has excerpts of https://developers.openai.com/api/docs/models/<model>.md,
// read on 2026-12-26. "gpt-next" is not a real model.
var openAIPages = map[string]string{
	"gpt-5.1":       "Learn more in our [GPT-5.1 model guidance](/api/docs/guides/latest-model?model=gpt-5.1). Reasoning.effort supports: none (default), low, medium, and high.\n\n## Snapshots\n\n- `gpt-5.1-2025-11-13` — Deprecated\n",
	"gpt-5.4-mini":  "Reasoning.effort supports: none (default), low, medium, high and xhigh.\n\n- `gpt-5.4-mini-2026-03-17`\n",
	"gpt-5.6-terra": "Reasoning.effort supports: none, low, medium (default), high, xhigh, and max.\n",
	"gpt-5.6-sol":   "Reasoning.effort supports: none, low, medium (default), high, xhigh, and max.\n",
	"gpt-slow":      "`reasoning.effort` supports `none` and `high`.\n",
	"gpt-6.1-terra": "`reasoning.effort` supports `none`, `low`, `medium` (default), `high`,\n`xhigh`, and `max`.\n\nTool calling requires the Responses API.\n",
	"gpt-next":      "`reasoning.effort` supports `none` and `high`.\n",

	"gpt-5":       "Reasoning.effort supports: minimal, low, medium, and high.\n\n- `gpt-5-2025-08-07`\n",
	"gpt-6-astra": "`reasoning.effort` supports `low`, `medium`, `high`, `xhigh`, and `max`.\n",
	"gpt-6.2-sol": "The API rejects requests that set reasoning effort to `none`.\n",

	"gpt-4o":        "GPT-4o is our versatile flagship model.\n",
	"gpt-5.3-codex": "GPT-5.3-Codex supports `low`, `medium`, `high`, and `xhigh` reasoning effort settings.\n",
	"gpt-malformed": "`reasoning.effort` supports everything except `none`.\n",
}

type docsServer struct {
	*httptest.Server
	pages     map[string]string
	redirects map[string]string        // page name to the path that it redirects to
	gates     map[string]chan struct{} // page name to a channel that holds the response until it closes
	reached   chan string              // receives the name of each page that a gate holds
	calls     atomic.Int32
	down      atomic.Bool
}

// withOpenAIDocs replaces the OpenAI documentation site with a local HTTPS server.
func withOpenAIDocs(t *testing.T) *docsServer {
	t.Helper()
	withTempModelsCache(t)
	docs := &docsServer{
		pages:     maps.Clone(openAIPages),
		redirects: map[string]string{},
		gates:     map[string]chan struct{}{},
		reached:   make(chan string, 16),
	}
	docs.Server = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		docs.calls.Add(1)
		assert.Empty(t, r.Header.Get("Authorization"), "the documentation site must not get the API key")
		assert.Empty(t, r.URL.RawQuery)
		name := strings.TrimSuffix(path.Base(r.URL.Path), ".md")
		if gate, ok := docs.gates[name]; ok {
			docs.reached <- name
			<-gate
		}
		if target, ok := docs.redirects[name]; ok {
			http.Redirect(w, r, target, http.StatusMovedPermanently)
			return
		}
		page, ok := docs.pages[name]
		if !ok || docs.down.Load() {
			http.NotFound(w, r)
			return
		}
		_, _ = io.WriteString(w, page)
	}))
	t.Cleanup(docs.Close)
	origURL, origTransport := openAIModelPagesURL, openAIDocsTransport
	openAIModelPagesURL = docs.URL + "/api/docs/models"
	openAIDocsTransport = docs.Client().Transport
	t.Cleanup(func() { openAIModelPagesURL, openAIDocsTransport = origURL, origTransport })
	return docs
}

func openAIClient() *Client {
	client := NewClient()
	client.ApiKey.Value = "test-key"
	return client
}

// Each OpenAI model page lists the reasoning efforts that the model accepts.
// The API rejects a request with an effort that is not in that list.
func TestThinkingOffFromOpenAIModelPage(t *testing.T) {
	withOpenAIDocs(t)
	for _, model := range []string{
		"gpt-5.1", "gpt-5.1-2025-11-13", "gpt-5.4-mini-2026-03-17", "gpt-5.6-terra", "gpt-6.1-terra", "gpt-next",
	} {
		t.Run(model, func(t *testing.T) { assertEffortNone(t, openAIClient(), model) })
	}
	for _, model := range []string{"gpt-5", "gpt-5-2025-08-07", "gpt-6-astra", "gpt-6.2-sol"} {
		t.Run(model, func(t *testing.T) { assertOmitted(t, openAIClient(), model, mandatoryWarning) })
	}
	for _, model := range []string{
		"gpt-4o", "gpt-5.3-codex", "gpt-malformed", "gpt-no-page",
		"gpt-5.1-2030-01-01", // The page does not list this snapshot.
	} {
		t.Run(model, func(t *testing.T) { assertOmitted(t, openAIClient(), model, unknownWarning) })
	}
}

func TestOpenAIModelPageCache(t *testing.T) {
	docs := withOpenAIDocs(t)
	for range 3 {
		assertEffortNone(t, openAIClient(), "gpt-5.6-terra")
	}
	assert.EqualValues(t, 1, docs.calls.Load())

	age := func(d time.Duration) {
		key := openAIModelPagesURL + "/gpt-5.6-terra.md"
		entry, ok := readCacheEntry("OpenAI", key, 0)
		require.True(t, ok)
		entry.FetchedAt = entry.FetchedAt.Add(-d)
		require.NoError(t, writeCacheEntry("OpenAI", entry))
	}
	docs.pages["gpt-5.6-terra"] = openAIPages["gpt-6-astra"]
	age(modelsCacheTTL + time.Minute)
	assertOmitted(t, openAIClient(), "gpt-5.6-terra", mandatoryWarning)

	age(modelsCacheTTL + time.Minute)
	docs.down.Store(true)
	before := docs.calls.Load()
	for range 3 {
		assertOmitted(t, openAIClient(), "gpt-5.6-terra", unknownWarning)
	}
	assert.EqualValues(t, before+1, docs.calls.Load())
}

// Fabric must not send a private model name to the documentation site, and
// must not use an OpenAI page for a different endpoint.
func TestOpenAIModelPageNotRequested(t *testing.T) {
	docs := withOpenAIDocs(t)
	assertOmitted(t, openAIClient(), "ft:gpt-5.1:my-org::abc123", unknownWarning)
	assertOmitted(t, openAIClient(), "../gpt-5.1", unknownWarning)

	proxy := openAIClient()
	proxy.ApiBaseURL.Value = "https://proxy.example.com/v1"
	assertOmitted(t, proxy, "gpt-5.6-terra", unknownWarning)

	// With no base URL in the settings, the SDK reads OPENAI_BASE_URL.
	t.Setenv("OPENAI_BASE_URL", "https://proxy.example.com/v1")
	fromEnv := openAIClient()
	fromEnv.ApiBaseURL.Value = ""
	assertOmitted(t, fromEnv, "gpt-5.6-terra", unknownWarning)

	other := NewClientCompatible("Other", "https://api.openai.com/v1", nil)
	assertOmitted(t, other, "gpt-5.6-terra", unknownWarning)
	assert.Zero(t, docs.calls.Load())
}

// OpenAI documents regional hosts, for example eu.api.openai.com, for data residency.
func TestOpenAIRegionalHost(t *testing.T) {
	withOpenAIDocs(t)
	for baseURL, supported := range map[string]bool{
		"https://eu.api.openai.com/v1":          true,
		"https://notapi.openai.com/v1":          false,
		"https://api.openai.com.example.com/v1": false,
	} {
		client := openAIClient()
		client.ApiBaseURL.Value = baseURL
		if supported {
			assertEffortNone(t, client, "gpt-5.6-terra")
		} else {
			assertOmitted(t, client, "gpt-5.6-terra", unknownWarning)
		}
	}
}

func TestReasoningEffortJSON(t *testing.T) {
	docs := withOpenAIDocs(t)
	for _, tt := range []struct {
		thinking domain.ThinkingLevel
		want     string // empty: the request must have no effort
	}{
		{"OFF", "none"}, {"", ""}, {"1024", ""}, {"low", "low"}, {"medium", "medium"}, {"high", "high"},
	} {
		opts := &domain.ChatOptions{Model: "gpt-5.6-terra", Thinking: tt.thinking}
		client := openAIClient()
		require.NoError(t, client.prepareReasoning(context.Background(), opts))
		chatBody := requestJSON(t, client.buildChatCompletionParams(rawMaxTokensMessages(), opts))
		responsesBody := requestJSON(t, client.buildResponseParams(rawMaxTokensMessages(), opts))
		if tt.want == "" {
			assert.NotContains(t, chatBody, "reasoning_effort")
			assert.NotContains(t, responsesBody, "reasoning")
			continue
		}
		assert.Equal(t, tt.want, chatBody["reasoning_effort"])
		assert.Equal(t, map[string]any{"effort": tt.want}, responsesBody["reasoning"])
	}
	assert.EqualValues(t, 1, docs.calls.Load(), "only an explicit off reads the page")
}

func requestJSON(t *testing.T, params any) (body map[string]any) {
	t.Helper()
	data, err := json.Marshal(params)
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(data, &body))
	return
}
