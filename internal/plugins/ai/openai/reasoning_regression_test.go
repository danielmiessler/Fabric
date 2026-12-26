package openai

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/danielmiessler/fabric/internal/chat"
	"github.com/danielmiessler/fabric/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func regressionMessages() []*chat.ChatCompletionMessage {
	return []*chat.ChatCompletionMessage{{Role: chat.ChatMessageRoleUser, Content: "What is 2 + 2?"}}
}

// buildOff runs the discovery and then the builder, in the order that Send uses.
func buildOff(ctx context.Context, client *Client, model string) (string, error) {
	opts := &domain.ChatOptions{Model: model, Thinking: domain.ThinkingOff}
	if err := client.prepareReasoning(ctx, opts); err != nil {
		return "", err
	}
	return string(client.buildChatCompletionParams(regressionMessages(), opts).ReasoningEffort), nil
}

// Regression: OpenAI's gpt-5.6.md redirects to gpt-5.6-sol.md on the same origin.
// Before this fix, that model was unknown, so only 12 of the 13 models from #2480 passed.
func TestOpenAIDocsFollowsSameOriginRedirect(t *testing.T) {
	docs := withOpenAIDocs(t)
	docs.redirects["gpt-5.6-terra"] = "/api/docs/models/gpt-5.6-sol.md"
	assertEffortNone(t, openAIClient(), "gpt-5.6-terra")
	assert.EqualValues(t, 2, docs.calls.Load())
}

// A public page may redirect only to the same HTTPS origin.
func TestOpenAIDocsRefusesOtherRedirects(t *testing.T) {
	cases := map[string]func(docs *docsServer, other string) string{
		"other origin": func(_ *docsServer, other string) string {
			return other + "/api/docs/models/gpt-5.6-sol.md"
		},
		"http downgrade": func(docs *docsServer, _ string) string {
			return "http://" + strings.TrimPrefix(docs.URL, "https://") + "/api/docs/models/gpt-5.6-sol.md"
		},
	}
	for name, target := range cases {
		t.Run(name, func(t *testing.T) {
			docs := withOpenAIDocs(t)
			var otherCalls atomic.Int32
			other := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				otherCalls.Add(1)
				_, _ = io.WriteString(w, openAIPages["gpt-5.6-sol"])
			}))
			t.Cleanup(other.Close)
			docs.redirects["gpt-5.6-terra"] = target(docs, other.URL)
			assertOmitted(t, openAIClient(), "gpt-5.6-terra", unknownWarning)
			assert.Zero(t, otherCalls.Load())
		})
	}
}

func TestOpenAIDocsStopsRedirectLoop(t *testing.T) {
	docs := withOpenAIDocs(t)
	docs.redirects["gpt-loop"] = "/api/docs/models/gpt-loop.md"
	assertOmitted(t, openAIClient(), "gpt-loop", unknownWarning)
	assert.LessOrEqual(t, docs.calls.Load(), int32(4)) // one request and at most three redirects
}

// Regression: a canceled Send still made a discovery request.
func TestCanceledRequestMakesNoDiscoveryRequest(t *testing.T) {
	withTempModelsCache(t)
	server := newCatalogServer(t, modelWithReasoning("m", optionalReasoning))
	client := metadataClient(t, server.URL, "key")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	opts := &domain.ChatOptions{Model: "m", Thinking: domain.ThinkingOff}

	_, err := client.Send(ctx, regressionMessages(), opts)
	require.ErrorIs(t, err, context.Canceled)
	updates := make(chan domain.StreamUpdate, 10)
	require.ErrorIs(t, client.SendStream(ctx, regressionMessages(), opts, updates), context.Canceled)
	for range updates {
		// SendStream must close the channel.
	}
	assert.Zero(t, server.calls.Load())
}

func TestCanceledRequestMakesNoDocsRequest(t *testing.T) {
	docs := withOpenAIDocs(t)
	client := openAIClient()
	require.NoError(t, client.configure())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := client.Send(ctx, regressionMessages(), &domain.ChatOptions{Model: "gpt-5.6-terra", Thinking: domain.ThinkingOff})
	require.ErrorIs(t, err, context.Canceled)
	assert.Zero(t, docs.calls.Load())
}

// Regression: a discovery that the caller canceled was not cached as a failure.
func TestCanceledDiscoveryIsNotCached(t *testing.T) {
	withTempModelsCache(t)
	started := make(chan struct{}, 1)
	release := make(chan struct{})
	var hang atomic.Bool
	hang.Store(true)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if hang.Load() {
			select {
			case started <- struct{}{}:
			default:
			}
			select {
			case <-r.Context().Done():
				return
			case <-release:
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, modelWithReasoning("m", optionalReasoning))
	}))
	t.Cleanup(server.Close)

	client := metadataClient(t, server.URL, "key")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		<-started
		cancel()
	}()
	_, err := client.Send(ctx, regressionMessages(), &domain.ChatOptions{Model: "m", Thinking: domain.ThinkingOff})
	require.Error(t, err)

	// The discovery keeps running after the caller left. Let it finish before the test ends,
	// so that its cache write does not overlap the next test.
	hang.Store(false)
	close(release)
	waitReasoningIdle(t, client)
	assertEffortNone(t, metadataClient(t, server.URL, "key"), "m")
}

// Regression: a client that cached "none" kept it after a second client refreshed the disk to "mandatory".
func TestDiskRefreshVisibleToLongRunningClient(t *testing.T) {
	withTempModelsCache(t)
	server := newCatalogServer(t, modelWithReasoning("m", optionalReasoning))
	a := metadataClient(t, server.URL, "key")
	assertEffortNone(t, a, "m")

	server.body.Store(modelWithReasoning("m", mandatoryReasoning))
	b := metadataClient(t, server.URL, "key")
	_, err := b.ListModels(context.Background())
	require.NoError(t, err)

	assertOmitted(t, a, "m", mandatoryWarning)
	assert.EqualValues(t, 2, server.calls.Load(), "A must read the disk, not fetch again")
}

// Regression: one slow discovery held the client lock, so lookups for other models waited for it.
func TestSlowDiscoveryDoesNotBlockOtherModels(t *testing.T) {
	docs := withOpenAIDocs(t)
	release := make(chan struct{})
	var once sync.Once
	closeRelease := func() { once.Do(func() { close(release) }) }
	t.Cleanup(closeRelease)
	docs.gates["gpt-slow"] = release

	client := openAIClient()
	require.NoError(t, client.configure())
	slowDone := make(chan struct{})
	go func() {
		defer close(slowDone)
		_, _ = buildOff(context.Background(), client, "gpt-slow")
	}()
	select {
	case <-docs.reached:
	case <-time.After(5 * time.Second):
		t.Fatalf("the slow lookup made no page request; calls=%d", docs.calls.Load())
	}

	fastEffort := make(chan string, 1)
	go func() {
		effort, _ := buildOff(context.Background(), client, "gpt-5.6-terra")
		fastEffort <- effort
	}()
	select {
	case effort := <-fastEffort:
		assert.Equal(t, "none", effort)
	case <-time.After(5 * time.Second):
		t.Fatal("a lookup for another model waited for a slow discovery")
	}
	closeRelease()
	<-slowDone
}

// Authenticated model-list requests keep the SDK redirect policy. The key never goes to a redirect target.
func TestModelListRedirectDoesNotGetKey(t *testing.T) {
	withTempModelsCache(t)
	var keyed atomic.Int32
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			keyed.Add(1)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, modelWithReasoning("m", optionalReasoning))
	}))
	t.Cleanup(other.Close)
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, other.URL+"/models", http.StatusFound)
	}))
	t.Cleanup(origin.Close)

	client := metadataClient(t, origin.URL, "secret-key")
	_, _ = client.ListModels(context.Background())
	assert.Zero(t, keyed.Load())
}

// Eight lookups on an empty cache share one discovery for their key.
func TestConcurrentLookupsOneKeyShareOneDiscovery(t *testing.T) {
	withTempModelsCache(t)
	server := newCatalogServer(t, modelWithReasoning("m", optionalReasoning))
	server.delay = 150 * time.Millisecond
	client := metadataClient(t, server.URL, "key")

	var wg sync.WaitGroup
	errs := make(chan error, 8)
	for range 8 {
		wg.Go(func() {
			errs <- client.prepareReasoning(context.Background(), &domain.ChatOptions{Model: "m", Thinking: domain.ThinkingOff})
		})
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		require.NoError(t, err)
	}
	assert.EqualValues(t, 1, server.calls.Load(), "eight lookups for one key must make one request")
	assertEffortNone(t, client, "m")
}

// Lookups for different keys run at the same time. The gate holds both requests until both arrive.
func TestDifferentKeysDiscoverConcurrently(t *testing.T) {
	withTempModelsCache(t)
	server := newCatalogServer(t, modelWithReasoning("m", optionalReasoning))
	server.arrived = make(chan struct{}, 4)
	server.gate = make(chan struct{})
	t.Cleanup(func() { closeOnce(server.gate) })
	a := metadataClient(t, server.URL, "key-a")
	b := metadataClient(t, server.URL, "key-b")

	done := make(chan error, 2)
	for _, client := range []*Client{a, b} {
		go func() {
			done <- client.prepareReasoning(context.Background(), &domain.ChatOptions{Model: "m", Thinking: domain.ThinkingOff})
		}()
	}
	waitArrivals(t, server, 2)
	closeOnce(server.gate)
	require.NoError(t, <-done)
	require.NoError(t, <-done)
	assert.EqualValues(t, 2, server.calls.Load())
}

// A waiter whose context ends returns at once. The discovery it waits for keeps running.
func TestCanceledWaiterReturnsPromptly(t *testing.T) {
	withTempModelsCache(t)
	server := newCatalogServer(t, modelWithReasoning("m", optionalReasoning))
	server.arrived = make(chan struct{}, 4)
	server.gate = make(chan struct{})
	t.Cleanup(func() { closeOnce(server.gate) })
	client := metadataClient(t, server.URL, "key")

	leader := make(chan error, 1)
	go func() {
		leader <- client.prepareReasoning(context.Background(), &domain.ChatOptions{Model: "m", Thinking: domain.ThinkingOff})
	}()
	waitArrivals(t, server, 1)

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	start := time.Now()
	waiterErr := client.prepareReasoning(ctx, &domain.ChatOptions{Model: "m", Thinking: domain.ThinkingOff})
	require.ErrorIs(t, waiterErr, context.DeadlineExceeded)
	assert.Less(t, time.Since(start), 2*time.Second, "the waiter must not wait for the discovery")

	closeOnce(server.gate)
	require.NoError(t, <-leader)
	assert.EqualValues(t, 1, server.calls.Load())
}

// A leader that is canceled does not fail the discovery for the other callers.
func TestCanceledLeaderDoesNotPoisonWaiters(t *testing.T) {
	withTempModelsCache(t)
	server := newCatalogServer(t, modelWithReasoning("m", optionalReasoning))
	server.arrived = make(chan struct{}, 4)
	server.gate = make(chan struct{})
	t.Cleanup(func() { closeOnce(server.gate) })
	client := metadataClient(t, server.URL, "key")

	leaderCtx, cancelLeader := context.WithCancel(context.Background())
	defer cancelLeader()
	leader := make(chan error, 1)
	go func() {
		leader <- client.prepareReasoning(leaderCtx, &domain.ChatOptions{Model: "m", Thinking: domain.ThinkingOff})
	}()
	waitArrivals(t, server, 1)

	waiter := make(chan error, 1)
	go func() {
		waiter <- client.prepareReasoning(context.Background(), &domain.ChatOptions{Model: "m", Thinking: domain.ThinkingOff})
	}()
	time.Sleep(50 * time.Millisecond) // give the waiter time to join the discovery

	cancelLeader()
	require.ErrorIs(t, <-leader, context.Canceled)
	closeOnce(server.gate)
	require.NoError(t, <-waiter)
	assertEffortNone(t, client, "m")
	assert.EqualValues(t, 1, server.calls.Load(), "the other caller must not start a second request")
}

// closeOnce closes a channel that a test may close twice, once by the test and once by Cleanup.
func closeOnce(ch chan struct{}) {
	select {
	case <-ch:
	default:
		close(ch)
	}
}

func waitArrivals(t *testing.T, server *catalogServer, n int) {
	t.Helper()
	for range n {
		select {
		case <-server.arrived:
		case <-time.After(5 * time.Second):
			t.Fatalf("only %d of %d requests arrived; the lookups did not run together", server.calls.Load(), n)
		}
	}
}

// waitReasoningIdle waits until no discovery is in progress for the client.
func waitReasoningIdle(t *testing.T, client *Client) {
	t.Helper()
	require.Eventually(t, func() bool {
		client.reasoningMu.Lock()
		defer client.reasoningMu.Unlock()
		return len(client.reasoningFlights) == 0
	}, 5*time.Second, time.Millisecond)
}
