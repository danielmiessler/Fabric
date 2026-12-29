package codex

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/danielmiessler/fabric/internal/chat"
	"github.com/danielmiessler/fabric/internal/domain"
	"github.com/danielmiessler/fabric/internal/i18n"
	openaiapi "github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	"github.com/openai/openai-go/v3/shared/constant"
)

func TestMain(m *testing.M) {
	if _, err := i18n.Init("en"); err != nil {
		fmt.Fprintf(os.Stderr, "failed to init i18n: %v\n", err)
		os.Exit(1)
	}
	os.Exit(m.Run())
}

func TestBuildAuthorizeURLIncludesPKCE(t *testing.T) {
	pkce := pkceCodes{
		CodeVerifier:  "verifier",
		CodeChallenge: "challenge",
	}
	redirectURL := fmt.Sprintf("http://localhost:%d/auth/callback", defaultCallbackPort)

	authURL, err := buildAuthorizeURL(defaultAuthBaseURL, redirectURL, pkce, "state-123")
	if err != nil {
		t.Fatalf("buildAuthorizeURL() error = %v", err)
	}

	parsed, err := url.Parse(authURL)
	if err != nil {
		t.Fatalf("url.Parse() error = %v", err)
	}

	if got := parsed.Query().Get("client_id"); got != oauthClientID {
		t.Fatalf("client_id = %q, want %q", got, oauthClientID)
	}
	if got := parsed.Query().Get("code_challenge"); got != pkce.CodeChallenge {
		t.Fatalf("code_challenge = %q, want %q", got, pkce.CodeChallenge)
	}
	if got := parsed.Query().Get("state"); got != "state-123" {
		t.Fatalf("state = %q, want %q", got, "state-123")
	}
	if got := parsed.Query().Get("redirect_uri"); got != redirectURL {
		t.Fatalf("redirect_uri = %q, want %q", got, redirectURL)
	}
	if got := parsed.Query().Get("originator"); got != defaultOriginator {
		t.Fatalf("originator = %q, want %q", got, defaultOriginator)
	}
}

func TestRunOAuthFlowCompletesWithCallback(t *testing.T) {
	authServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/oauth/token" {
			http.NotFound(w, r)
			return
		}
		if err := r.ParseForm(); err != nil {
			t.Errorf("ParseForm() error = %v", err)
			return
		}
		if got := r.Form.Get("grant_type"); got != "authorization_code" {
			t.Errorf("grant_type = %q, want authorization_code", got)
			return
		}

		_ = json.NewEncoder(w).Encode(oauthTokens{
			IDToken:      testJWT("acct_oauth", time.Now().Add(time.Hour)),
			AccessToken:  testJWT("acct_oauth", time.Now().Add(time.Hour)),
			RefreshToken: "refresh-oauth",
		})
	}))
	defer authServer.Close()

	client := NewClient()
	client.AuthBaseURL.Value = authServer.URL

	openBrowserFn := func(authURL string) error {
		parsed, err := url.Parse(authURL)
		if err != nil {
			return err
		}
		callbackURL := parsed.Query().Get("redirect_uri")
		callbackParsed, err := url.Parse(callbackURL)
		if err != nil {
			t.Fatalf("url.Parse(callbackURL) error = %v", err)
		}
		if callbackParsed.Path != oauthCallbackPath {
			t.Fatalf("callback path = %q, want %q", callbackParsed.Path, oauthCallbackPath)
		}
		host, port, err := net.SplitHostPort(callbackParsed.Host)
		if err != nil {
			t.Fatalf("SplitHostPort(%q) error = %v", callbackParsed.Host, err)
		}
		if host != "localhost" {
			t.Fatalf("callback host = %q, want %q", host, "localhost")
		}
		if port != fmt.Sprintf("%d", defaultCallbackPort) {
			t.Fatalf("callback port = %q, want %d", port, defaultCallbackPort)
		}
		state := parsed.Query().Get("state")

		go func() {
			_, _ = http.Get(callbackURL + "?code=auth-code&state=" + url.QueryEscape(state))
		}()

		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	tokens, err := client.runOAuthFlow(ctx, openBrowserFn)
	if err != nil {
		t.Fatalf("runOAuthFlow() error = %v", err)
	}

	if tokens.RefreshToken != "refresh-oauth" {
		t.Fatalf("RefreshToken = %q, want %q", tokens.RefreshToken, "refresh-oauth")
	}
	accountID, err := client.extractAccountID(tokens.IDToken, tokens.AccessToken)
	if err != nil {
		t.Fatalf("extractAccountID() error = %v", err)
	}
	if accountID != "acct_oauth" {
		t.Fatalf("accountID = %q, want %q", accountID, "acct_oauth")
	}
}

func TestBuildCodexResponseParamsMovesSystemPromptToInstructions(t *testing.T) {
	client := NewClient()

	req := client.buildCodexResponseParams([]*chat.ChatCompletionMessage{
		{Role: chat.ChatMessageRoleSystem, Content: "System guidance"},
		{Role: chat.ChatMessageRoleDeveloper, Content: "Developer guidance"},
		{Role: chat.ChatMessageRoleUser, Content: "Hello"},
	}, &domain.ChatOptions{
		Model:       "gpt-5.4",
		Temperature: 0.7,
	})

	if got := req.Instructions.Value; got != "System guidance\n\nDeveloper guidance" {
		t.Fatalf("instructions = %q, want concatenated system/developer guidance", got)
	}
	if len(req.Input.OfInputItemList) != 1 {
		t.Fatalf("input length = %d, want 1 user message", len(req.Input.OfInputItemList))
	}
}

func TestBuildCodexResponseParamsUsesCodexWebSearchToolType(t *testing.T) {
	client := NewClient()

	req := client.buildCodexResponseParams([]*chat.ChatCompletionMessage{
		{Role: chat.ChatMessageRoleUser, Content: "What changed in the latest release?"},
	}, &domain.ChatOptions{
		Model:  "gpt-5.4",
		Search: true,
	})

	encoded, err := json.Marshal(req.Tools)
	if err != nil {
		t.Fatalf("json.Marshal(tools) error = %v", err)
	}
	if got, want := string(encoded), `[{"type":"web_search"}]`; got != want {
		t.Fatalf("tools = %s, want %s", got, want)
	}
}

func TestListModelsFiltersSupportedVisibleModels(t *testing.T) {
	modelsServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got == "" {
			t.Errorf("Authorization header missing")
			return
		}
		if got := r.Header.Get("ChatGPT-Account-ID"); got != "acct_models" {
			t.Errorf("ChatGPT-Account-ID = %q, want %q", got, "acct_models")
			return
		}
		if got := r.URL.Query().Get("client_version"); got == "" {
			t.Errorf("client_version query parameter missing")
			return
		}

		_ = json.NewEncoder(w).Encode(modelsResponse{
			Models: []modelInfo{
				{Slug: "gpt-5.4", SupportedInAPI: true, Visibility: "list"},
				{Slug: "gpt-5-hidden", SupportedInAPI: true, Visibility: "hide"},
				{Slug: "gpt-5-disabled", SupportedInAPI: false, Visibility: "list"},
			},
		})
	}))
	defer modelsServer.Close()

	client := newConfiguredTestClient(t, modelsServer.URL, "acct_models", testJWT("acct_models", time.Now().Add(time.Hour)))

	models, err := client.ListModels(context.Background())
	if err != nil {
		t.Fatalf("ListModels() error = %v", err)
	}
	if len(models) != 1 || models[0] != "gpt-5.4" {
		t.Fatalf("ListModels() = %#v, want []string{\"gpt-5.4\"}", models)
	}
}

func TestNormalizeSemverLikeVersion(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{name: "prefixed version", input: "v1.4.434", want: "1.4.434"},
		{name: "plain semver", input: "1.2.3", want: "1.2.3"},
		{name: "suffix trimmed", input: "1.2.3-dev", want: "1.2.3"},
		{name: "devel build ignored", input: "(devel)", want: ""},
		{name: "short version rejected", input: "v1.2", want: ""},
		{name: "invalid version rejected", input: "invalid", want: ""},
		{name: "whitespace trimmed", input: " v2.3.4 \n", want: "2.3.4"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := normalizeSemverLikeVersion(tc.input); got != tc.want {
				t.Fatalf("normalizeSemverLikeVersion(%q) = %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestMapRequestErrorPreservesCodexAPIErrorMessage(t *testing.T) {
	if _, err := i18n.Init("en"); err != nil {
		t.Fatalf("i18n.Init() error = %v", err)
	}

	client := NewClient()
	apiErr := &openaiapi.Error{StatusCode: http.StatusBadRequest}
	if err := apiErr.UnmarshalJSON([]byte(`{"message":"The requested model is not supported.","type":"invalid_request_error","param":"model","code":"invalid_value"}`)); err != nil {
		t.Fatalf("apiErr.UnmarshalJSON() error = %v", err)
	}

	err := client.mapRequestError(apiErr)
	if err == nil {
		t.Fatal("mapRequestError() returned nil")
	}
	want := fmt.Sprintf(i18n.T("codex_request_failed_status"), http.StatusBadRequest)
	if got := err.Error(); got != want {
		t.Fatalf("mapRequestError() = %q, want %q", got, want)
	}
	if unwrapped := errors.Unwrap(err); unwrapped == nil || !strings.Contains(unwrapped.Error(), "The requested model is not supported.") {
		t.Fatalf("wrapped error = %v, want provider detail", unwrapped)
	}
}

func TestMapRequestErrorPreservesCodex401ProviderMessage(t *testing.T) {
	if _, err := i18n.Init("en"); err != nil {
		t.Fatalf("i18n.Init() error = %v", err)
	}

	const provider = "Incorrect API key provided for service account."
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/responses" {
			t.Errorf("request path = %q, want /responses", r.URL.Path)
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		fmt.Fprintf(w, `{"error":{"message":%q,"type":"invalid_request_error","code":"invalid_api_key"}}`, provider)
	}))
	defer server.Close()

	apiClient := openaiapi.NewClient(option.WithBaseURL(server.URL), option.WithAPIKey("test-key"))
	client := NewClient()
	_, requestErr := apiClient.Responses.New(context.Background(), client.buildCodexResponseParams(
		[]*chat.ChatCompletionMessage{{Role: chat.ChatMessageRoleUser, Content: "Hello"}},
		&domain.ChatOptions{Model: "gpt-5.4"},
	))
	if requestErr == nil {
		t.Fatal("Responses.New() error = nil, want 401")
	}

	err := client.mapRequestError(requestErr)
	if err == nil {
		t.Fatal("mapRequestError() returned nil")
	}
	got := err.Error()
	if !strings.HasPrefix(got, i18n.T("codex_login_invalid")) || !strings.Contains(got, provider) {
		t.Fatalf("mapRequestError() = %q, want login sentence followed by provider detail", got)
	}
	if unwrapped := errors.Unwrap(err); unwrapped == nil || !strings.Contains(unwrapped.Error(), provider) {
		t.Fatalf("wrapped error = %v, want provider detail", unwrapped)
	}
}

func TestMapRequestErrorReadsAPIErrorResponseBodyWhenRawJSONMissing(t *testing.T) {
	if _, err := i18n.Init("en"); err != nil {
		t.Fatalf("i18n.Init() error = %v", err)
	}

	client := NewClient()
	apiErr := &openaiapi.Error{
		StatusCode: http.StatusBadRequest,
		Response: &http.Response{
			Body: io.NopCloser(strings.NewReader(`{"detail":"The requested model is not supported for Codex."}`)),
		},
	}

	err := client.mapRequestError(apiErr)
	if err == nil {
		t.Fatal("mapRequestError() returned nil")
	}
	want := fmt.Sprintf(i18n.T("codex_request_failed_status"), http.StatusBadRequest)
	if got := err.Error(); got != want {
		t.Fatalf("mapRequestError() = %q, want %q", got, want)
	}
	if unwrapped := errors.Unwrap(err); unwrapped == nil || !strings.Contains(unwrapped.Error(), "The requested model is not supported for Codex.") {
		t.Fatalf("wrapped error = %v, want provider detail", unwrapped)
	}
}

func TestSendRefreshesAfterUnauthorized(t *testing.T) {
	var responseCalls atomic.Int32
	var captureMu sync.Mutex
	var seenAuthHeaders []string
	var requestBodies []string

	authServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/oauth/token" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(refreshResponse{
			IDToken:      testJWT("acct_refresh", time.Now().Add(2*time.Hour)),
			AccessToken:  testJWT("acct_refresh", time.Now().Add(2*time.Hour)),
			RefreshToken: "refresh-new",
		})
	}))
	defer authServer.Close()

	apiServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/responses" {
			http.NotFound(w, r)
			return
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("ReadAll(r.Body) error = %v", err)
			return
		}
		captureMu.Lock()
		seenAuthHeaders = append(seenAuthHeaders, r.Header.Get("Authorization"))
		requestBodies = append(requestBodies, string(body))
		captureMu.Unlock()
		call := responseCalls.Add(1)
		if call == 1 {
			http.Error(w, `{"error":{"message":"expired","code":"invalid_token"}}`, http.StatusUnauthorized)
			return
		}

		w.Header().Set("Content-Type", "text/event-stream")
		if _, ok := w.(http.Flusher); !ok {
			t.Errorf("response writer does not implement http.Flusher")
			return
		}
		writeSSE(w, "data: "+marshalJSON(t, map[string]any{
			"type":  string(constant.ResponseOutputTextDelta("").Default()),
			"delta": "hello from codex",
		}))
		writeSSE(w, "data: "+marshalJSON(t, map[string]any{
			"type": "response.completed",
			"response": map[string]any{
				"output": []any{
					map[string]any{
						"type": "message",
						"content": []any{
							map[string]any{
								"type":        "output_text",
								"text":        "hello from codex",
								"annotations": []any{},
							},
						},
					},
				},
			},
		}))
		writeSSE(w, "data: [DONE]")
	}))
	defer apiServer.Close()

	client := NewClient()
	client.ApiBaseURL.Value = apiServer.URL
	client.AuthBaseURL.Value = authServer.URL
	client.RefreshToken.Value = "refresh-old"
	client.AccessToken.Value = testJWT("acct_refresh", time.Now().Add(time.Hour))
	client.AccountID.Value = "acct_refresh"

	if err := client.configure(); err != nil {
		t.Fatalf("configure() error = %v", err)
	}

	message, err := client.Send(context.Background(), []*chat.ChatCompletionMessage{
		{Role: "user", Content: "Hello"},
	}, &domain.ChatOptions{
		Model:       "gpt-5.4",
		Temperature: 0.7,
	})
	if err != nil {
		t.Fatalf("Send() error = %v", err)
	}

	if message != "hello from codex" {
		t.Fatalf("Send() = %q, want %q", message, "hello from codex")
	}
	if responseCalls.Load() != 2 {
		t.Fatalf("response call count = %d, want 2", responseCalls.Load())
	}
	if len(seenAuthHeaders) != 2 {
		t.Fatalf("seenAuthHeaders length = %d, want 2", len(seenAuthHeaders))
	}
	if seenAuthHeaders[0] == seenAuthHeaders[1] {
		t.Fatalf("expected second request to use refreshed bearer token, got %#v", seenAuthHeaders)
	}
	if len(requestBodies) != 2 {
		t.Fatalf("requestBodies length = %d, want 2", len(requestBodies))
	}
	if !strings.Contains(requestBodies[1], `"instructions":"You are a helpful assistant."`) {
		t.Fatalf("request body missing fallback instructions: %s", requestBodies[1])
	}
	if !strings.Contains(requestBodies[1], `"stream":true`) {
		t.Fatalf("stream request body missing stream=true: %s", requestBodies[1])
	}
}

func TestSendIncludesSourcesFromAnnotatedResponse(t *testing.T) {
	apiServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/responses" {
			http.NotFound(w, r)
			return
		}

		w.Header().Set("Content-Type", "text/event-stream")
		if _, ok := w.(http.Flusher); !ok {
			t.Errorf("response writer does not implement http.Flusher")
			return
		}
		writeSSE(w, "data: "+marshalJSON(t, map[string]any{
			"type": "response.completed",
			"response": map[string]any{
				"output": []any{
					map[string]any{
						"type": "message",
						"content": []any{
							map[string]any{
								"type": "output_text",
								"text": "hello from codex",
								"annotations": []any{
									map[string]any{
										"type":  "url_citation",
										"title": "Example",
										"url":   "https://example.com",
									},
								},
							},
						},
					},
				},
			},
		}))
		writeSSE(w, "data: [DONE]")
	}))
	defer apiServer.Close()

	client := newConfiguredTestClient(t, apiServer.URL, "acct_sources", testJWT("acct_sources", time.Now().Add(time.Hour)))

	message, err := client.Send(context.Background(), []*chat.ChatCompletionMessage{
		{Role: chat.ChatMessageRoleUser, Content: "Hello"},
	}, &domain.ChatOptions{
		Model:       "gpt-5.4",
		Temperature: 0.7,
		Search:      true,
	})
	if err != nil {
		t.Fatalf("Send() error = %v", err)
	}

	if !strings.Contains(message, "hello from codex") {
		t.Fatalf("Send() missing response text: %q", message)
	}
	if !strings.Contains(message, "## Sources") {
		t.Fatalf("Send() missing sources section: %q", message)
	}
	if !strings.Contains(message, "[Example](https://example.com)") {
		t.Fatalf("Send() missing expected citation: %q", message)
	}
}

func TestSendFallsBackToDeltaWhenCompletedResponseHasNoText(t *testing.T) {
	apiServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/responses" {
			http.NotFound(w, r)
			return
		}

		w.Header().Set("Content-Type", "text/event-stream")
		if _, ok := w.(http.Flusher); !ok {
			t.Errorf("response writer does not implement http.Flusher")
			return
		}
		writeSSE(w, "data: "+marshalJSON(t, map[string]any{
			"type":  string(constant.ResponseOutputTextDelta("").Default()),
			"delta": "hello from delta",
		}))
		writeSSE(w, ": keep-alive")
		writeSSE(w, "event: ping")
		writeSSE(w, "data: "+marshalJSON(t, map[string]any{
			"type": "response.completed",
			"response": map[string]any{
				"output": []any{
					map[string]any{
						"type": "message",
						"content": []any{
							map[string]any{
								"type": "output_text",
								"text": "",
							},
						},
					},
				},
			},
		}))
		writeSSE(w, "data: [DONE]")
	}))
	defer apiServer.Close()

	client := newConfiguredTestClient(t, apiServer.URL, "acct_delta_fallback", testJWT("acct_delta_fallback", time.Now().Add(time.Hour)))

	message, err := client.Send(context.Background(), []*chat.ChatCompletionMessage{
		{Role: chat.ChatMessageRoleUser, Content: "Hello"},
	}, &domain.ChatOptions{
		Model:       "gpt-5.4",
		Temperature: 0.7,
	})
	if err != nil {
		t.Fatalf("Send() error = %v", err)
	}

	if message != "hello from delta" {
		t.Fatalf("Send() = %q, want %q", message, "hello from delta")
	}
}

func TestSendStreamReadsCodexSSE(t *testing.T) {
	apiServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/responses" {
			http.NotFound(w, r)
			return
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("ReadAll(r.Body) error = %v", err)
			return
		}
		if !strings.Contains(string(body), `"instructions":"Follow the system prompt"`) {
			t.Errorf("request body missing system instructions: %s", string(body))
			return
		}
		if strings.Contains(string(body), `"role":"system"`) {
			t.Errorf("request body should not keep system messages in input: %s", string(body))
			return
		}

		w.Header().Set("Content-Type", "text/event-stream")
		if _, ok := w.(http.Flusher); !ok {
			t.Errorf("response writer does not implement http.Flusher")
			return
		}

		writeSSE(w, "data: "+marshalJSON(t, map[string]any{
			"type":  string(constant.ResponseOutputTextDelta("").Default()),
			"delta": "hello",
		}))
		writeSSE(w, ": keep-alive")
		writeSSE(w, "data: "+marshalJSON(t, map[string]any{
			"type":  string(constant.ResponseOutputTextDelta("").Default()),
			"delta": " world",
		}))
		writeSSE(w, "event: ping")
		writeSSE(w, "data: "+marshalJSON(t, map[string]any{
			"type": string(constant.ResponseOutputTextDone("").Default()),
			"text": "hello world",
		}))
		writeSSE(w, "data: [DONE]")
	}))
	defer apiServer.Close()

	client := newConfiguredTestClient(t, apiServer.URL, "acct_stream", testJWT("acct_stream", time.Now().Add(time.Hour)))

	updates := make(chan domain.StreamUpdate)
	errCh := make(chan error, 1)
	go func() {
		errCh <- client.SendStream(context.Background(), []*chat.ChatCompletionMessage{
			{Role: chat.ChatMessageRoleSystem, Content: "Follow the system prompt"},
			{Role: "user", Content: "Hello"},
		}, &domain.ChatOptions{
			Model:       "gpt-5.4",
			Temperature: 0.7,
		}, updates)
	}()

	var builder strings.Builder
	for update := range updates {
		if update.Type == domain.StreamTypeContent {
			builder.WriteString(update.Content)
		}
	}
	if err := <-errCh; err != nil {
		t.Fatalf("SendStream() error = %v", err)
	}

	if builder.String() != "hello world\n" {
		t.Fatalf("streamed content = %q, want %q", builder.String(), "hello world\n")
	}
}

func TestSendStreamClosesChannelAndMapsHTTPError(t *testing.T) {
	apiServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/responses" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Retry-After-Ms", "1") // The SDK still retries, but with a short wait.
		http.Error(w, `{"error":{"message":"usage limit reached"}}`, http.StatusTooManyRequests)
	}))
	defer apiServer.Close()

	client := newConfiguredTestClient(t, apiServer.URL, "acct_stream_error", testJWT("acct_stream_error", time.Now().Add(time.Hour)))

	updates := make(chan domain.StreamUpdate, 1)
	err := client.SendStream(context.Background(), []*chat.ChatCompletionMessage{
		{Role: chat.ChatMessageRoleUser, Content: "Hello"},
	}, &domain.ChatOptions{
		Model: "gpt-5.4",
	}, updates)
	if err == nil {
		t.Fatal("SendStream() error = nil, want mapped HTTP error")
	}
	if got := err.Error(); got != i18n.T("codex_usage_limit_reached") {
		t.Fatalf("SendStream() error = %q, want %q", got, i18n.T("codex_usage_limit_reached"))
	}

	update, ok := <-updates
	if ok {
		t.Fatalf("expected closed channel after stream error, got update %#v", update)
	}
}

func TestEnsureAccessTokenPersistsRotatedRefreshToken(t *testing.T) {
	authServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/oauth/token" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(refreshResponse{
			IDToken:      testJWT("acct_persist", time.Now().Add(2*time.Hour)),
			AccessToken:  testJWT("acct_persist", time.Now().Add(2*time.Hour)),
			RefreshToken: "refresh-rotated",
		})
	}))
	defer authServer.Close()

	var persisted map[string]string
	client := NewClient()
	client.ApiBaseURL.Value = "https://example.invalid"
	client.AuthBaseURL.Value = authServer.URL
	client.RefreshToken.Value = "refresh-old"
	client.AccessToken.Value = testJWT("acct_persist", time.Now().Add(-time.Hour))
	client.AccountID.Value = "acct_persist"
	client.TokenPersist = func() error {
		persisted = map[string]string{
			"access":  client.AccessToken.Value,
			"refresh": client.RefreshToken.Value,
			"account": client.AccountID.Value,
		}
		return nil
	}

	access, account, err := client.ensureAccessToken(context.Background(), false)
	if err != nil {
		t.Fatalf("ensureAccessToken() error = %v", err)
	}
	if access == "" {
		t.Fatal("ensureAccessToken() returned empty access token")
	}
	if account != "acct_persist" {
		t.Fatalf("account = %q, want acct_persist", account)
	}
	if persisted["refresh"] != "refresh-rotated" {
		t.Fatalf("persisted refresh = %q, want refresh-rotated", persisted["refresh"])
	}
}

func TestEnsureAccessTokenPersistError(t *testing.T) {
	if _, err := i18n.Init("en"); err != nil {
		t.Fatalf("i18n.Init() error = %v", err)
	}

	authServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/oauth/token" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(refreshResponse{
			IDToken:      testJWT("acct_persist", time.Now().Add(2*time.Hour)),
			AccessToken:  testJWT("acct_persist", time.Now().Add(2*time.Hour)),
			RefreshToken: "refresh-rotated",
		})
	}))
	defer authServer.Close()

	persistErr := errors.New("disk full")
	client := NewClient()
	client.ApiBaseURL.Value = "https://example.invalid"
	client.AuthBaseURL.Value = authServer.URL
	client.RefreshToken.Value = "refresh-old"
	client.AccessToken.Value = testJWT("acct_persist", time.Now().Add(-time.Hour))
	client.AccountID.Value = "acct_persist"
	client.TokenPersist = func() error {
		return persistErr
	}

	_, _, err := client.ensureAccessToken(context.Background(), false)
	if err == nil {
		t.Fatal("ensureAccessToken() error = nil, want persist error")
	}
	if !errors.Is(err, persistErr) {
		t.Fatalf("ensureAccessToken() error = %v, want persist error %v", err, persistErr)
	}
}

func TestEnsureAccessTokenReloadsStoreBeforeRefresh(t *testing.T) {
	authHits := 0
	authServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHits++
		http.Error(w, "unexpected refresh", http.StatusInternalServerError)
	}))
	defer authServer.Close()

	fresh := testJWT("acct_reload", time.Now().Add(2*time.Hour))
	client := NewClient()
	client.ApiBaseURL.Value = "https://example.invalid"
	client.AuthBaseURL.Value = authServer.URL
	client.RefreshToken.Value = "refresh-old"
	client.AccessToken.Value = testJWT("acct_reload", time.Now().Add(-time.Hour))
	client.AccountID.Value = "acct_reload"
	client.WithStoreLock = func(fn func() error) error {
		client.AccessToken.Value = fresh
		client.AccountID.Value = "acct_reload"
		return fn()
	}

	access, account, err := client.ensureAccessToken(context.Background(), false)
	if err != nil {
		t.Fatalf("ensureAccessToken() error = %v", err)
	}
	if access != fresh {
		t.Fatal("ensureAccessToken() did not use reloaded access token")
	}
	if account != "acct_reload" {
		t.Fatalf("account = %q, want acct_reload", account)
	}
	if authHits != 0 {
		t.Fatalf("auth server hits = %d, want 0", authHits)
	}
}

// Regression: a valid in-memory token (e.g. just obtained via Setup's OAuth)
// must not be reloaded from the store, which still holds the stale token until
// SaveEnvFile runs. The fast path returns before WithStoreLock can clobber it.
func TestEnsureAccessTokenKeepsFreshTokenOverStore(t *testing.T) {
	fresh := testJWT("acct_fresh", time.Now().Add(2*time.Hour))
	client := NewClient()
	client.ApiBaseURL.Value = "https://example.invalid"
	client.AuthBaseURL.Value = "https://auth.invalid"
	client.RefreshToken.Value = "refresh-new"
	client.AccessToken.Value = fresh
	client.AccountID.Value = "acct_fresh"

	storeLocked := false
	client.WithStoreLock = func(fn func() error) error {
		storeLocked = true
		client.AccessToken.Value = "stale-from-disk"
		client.AccountID.Value = "acct_stale"
		return fn()
	}

	access, account, err := client.ensureAccessToken(context.Background(), false)
	if err != nil {
		t.Fatalf("ensureAccessToken() error = %v", err)
	}
	if storeLocked {
		t.Fatal("store lock ran and clobbered a valid in-memory token")
	}
	if access != fresh || account != "acct_fresh" {
		t.Fatalf("got access=%q account=%q, want fresh token for acct_fresh", access, account)
	}
}

func newConfiguredTestClient(t *testing.T, apiBaseURL string, accountID string, accessToken string) *Client {
	t.Helper()

	client := NewClient()
	client.ApiBaseURL.Value = apiBaseURL
	client.AuthBaseURL.Value = defaultAuthBaseURL
	client.RefreshToken.Value = "refresh-test"
	client.AccessToken.Value = accessToken
	client.AccountID.Value = accountID

	if err := client.configure(); err != nil {
		t.Fatalf("configure() error = %v", err)
	}

	return client
}

func testJWT(accountID string, expiry time.Time) string {
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"none","typ":"JWT"}`))
	payloadBytes, _ := json.Marshal(map[string]any{
		"exp": expiry.Unix(),
		"https://api.openai.com/auth": map[string]any{
			"chatgpt_account_id": accountID,
			"chatgpt_plan_type":  "plus",
		},
	})
	payload := base64.RawURLEncoding.EncodeToString(payloadBytes)
	signature := base64.RawURLEncoding.EncodeToString([]byte("sig"))
	return header + "." + payload + "." + signature
}

func marshalJSON(t *testing.T, value any) string {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Errorf("json.Marshal() error = %v", err)
		return "{}"
	}
	return string(encoded)
}

func writeSSE(w http.ResponseWriter, frame string) {
	fmt.Fprintf(w, "%s\n\n", frame)
	w.(http.Flusher).Flush()
}

func TestRunOAuthFlowIgnoresCallbackWithWrongState(t *testing.T) {
	authServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/oauth/token" {
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(oauthTokens{
			IDToken:      testJWT("acct_oauth", time.Now().Add(time.Hour)),
			AccessToken:  testJWT("acct_oauth", time.Now().Add(time.Hour)),
			RefreshToken: "refresh-oauth",
		})
	}))
	defer authServer.Close()

	client := NewClient()
	client.AuthBaseURL.Value = authServer.URL

	badStatus := make(chan int, 1)
	openBrowserFn := func(authURL string) error {
		parsed, err := url.Parse(authURL)
		if err != nil {
			return err
		}
		callbackURL := parsed.Query().Get("redirect_uri")
		state := parsed.Query().Get("state")

		go func() {
			// Another local process sends a callback with the wrong state first.
			resp, err := http.Get(callbackURL + "?code=forged&state=not-the-state")
			if err != nil {
				badStatus <- 0
				return
			}
			_ = resp.Body.Close()
			badStatus <- resp.StatusCode

			// The real browser callback arrives afterwards.
			_, _ = http.Get(callbackURL + "?code=auth-code&state=" + url.QueryEscape(state))
		}()
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	tokens, err := client.runOAuthFlow(ctx, openBrowserFn)
	if err != nil {
		t.Fatalf("runOAuthFlow() error = %v, want the valid callback to complete the login", err)
	}
	if tokens.RefreshToken != "refresh-oauth" {
		t.Fatalf("RefreshToken = %q, want %q", tokens.RefreshToken, "refresh-oauth")
	}
	if got := <-badStatus; got != http.StatusBadRequest {
		t.Fatalf("wrong-state callback status = %d, want %d", got, http.StatusBadRequest)
	}
}

// failedResponseFrame is the SSE frame of a response that fails on the server.
const failedResponseFrame = `data: {"type":"response.failed","response":{"error":{"code":"server_error","message":"The model failed to generate a response."}}}`

func TestSendStreamReturnsTheErrorOfAFailedResponse(t *testing.T) {
	apiServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		writeSSE(w, "data: "+marshalJSON(t, map[string]any{
			"type":  string(constant.ResponseOutputTextDelta("").Default()),
			"delta": "partial",
		}))
		writeSSE(w, failedResponseFrame)
		writeSSE(w, "data: [DONE]")
	}))
	defer apiServer.Close()

	client := newConfiguredTestClient(t, apiServer.URL, "acct_failed", testJWT("acct_failed", time.Now().Add(time.Hour)))

	updates := make(chan domain.StreamUpdate, 8)
	err := client.SendStream(context.Background(), []*chat.ChatCompletionMessage{
		{Role: chat.ChatMessageRoleUser, Content: "Hello"},
	}, &domain.ChatOptions{Model: "gpt-5.4"}, updates)
	if err == nil {
		t.Fatal("SendStream() error = nil, want the error of the failed response")
	}
	if !strings.Contains(err.Error(), "The model failed to generate a response.") {
		t.Fatalf("SendStream() error = %q, want the message of the failed response", err.Error())
	}
}

func TestSendReturnsTheErrorOfAFailedResponse(t *testing.T) {
	const delta = `data: {"type":"response.output_text.delta","delta":"partial"}`

	for name, frames := range map[string][]string{
		"after some text": {delta, failedResponseFrame, "data: [DONE]"},
		"before any text": {failedResponseFrame, "data: [DONE]"},
	} {
		t.Run(name, func(t *testing.T) {
			apiServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "text/event-stream")
				for _, frame := range frames {
					writeSSE(w, frame)
				}
			}))
			defer apiServer.Close()

			client := newConfiguredTestClient(t, apiServer.URL, "acct_failed", testJWT("acct_failed", time.Now().Add(time.Hour)))

			text, err := client.Send(context.Background(), []*chat.ChatCompletionMessage{
				{Role: chat.ChatMessageRoleUser, Content: "Hello"},
			}, &domain.ChatOptions{Model: "gpt-5.4"})
			if err == nil {
				t.Fatalf("Send() = %q with no error, want the error of the failed response", text)
			}
			if want := "The model failed to generate a response. (server_error)"; err.Error() != want {
				t.Fatalf("Send() error = %q, want %q", err.Error(), want)
			}
			if text != "" {
				t.Fatalf("Send() text = %q, want no text with the error", text)
			}
		})
	}
}

func TestSendStreamReportsUsage(t *testing.T) {
	for _, status := range []string{"completed", "incomplete", "failed"} {
		t.Run(status, func(t *testing.T) {
			testSendStreamUsage(t, status)
		})
	}
}

func testSendStreamUsage(t *testing.T, status string) {
	t.Helper()
	response := map[string]any{
		"status": status,
		"usage":  map[string]int{"input_tokens": 11, "output_tokens": 7, "total_tokens": 18},
	}
	switch status {
	case "incomplete":
		response["incomplete_details"] = map[string]string{"reason": "max_output_tokens"}
	case "failed":
		response["error"] = map[string]string{"code": "server_error", "message": "generation failed"}
	}
	terminal := marshalJSON(t, map[string]any{"type": "response." + status, "response": response})

	apiServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		writeSSE(w, "data: "+marshalJSON(t, map[string]any{
			"type":  string(constant.ResponseOutputTextDelta("").Default()),
			"delta": "hello",
		}))
		writeSSE(w, "data: "+terminal)
		writeSSE(w, "data: [DONE]")
	}))
	defer apiServer.Close()

	client := newConfiguredTestClient(t, apiServer.URL, "acct_usage", testJWT("acct_usage", time.Now().Add(time.Hour)))

	updates := make(chan domain.StreamUpdate, 8)
	err := client.SendStream(context.Background(), []*chat.ChatCompletionMessage{
		{Role: chat.ChatMessageRoleUser, Content: "Hello"},
	}, &domain.ChatOptions{Model: "gpt-5.4"}, updates)
	if status == "failed" {
		if err == nil || !strings.Contains(err.Error(), "generation failed") {
			t.Fatalf("SendStream() error = %v, want the provider error", err)
		}
	} else if err != nil {
		t.Fatalf("SendStream() error = %v", err)
	}

	var usage *domain.UsageMetadata
	for update := range updates {
		if update.Type == domain.StreamTypeUsage {
			if usage != nil {
				t.Fatal("SendStream() reported usage more than once")
			}
			usage = update.Usage
		}
	}
	if usage == nil {
		t.Fatal("SendStream() reported no usage")
	}
	if *usage != (domain.UsageMetadata{InputTokens: 11, OutputTokens: 7, TotalTokens: 18}) {
		t.Fatalf("usage = %+v, want 11 input, 7 output, 18 total", *usage)
	}
}

func TestConfigureRejectsPlaintextRemoteOrigins(t *testing.T) {
	// The auth server fails the test if a token request gets to it.
	authServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("unexpected auth request to %s", r.URL.Path)
	}))
	defer authServer.Close()

	for _, tc := range []struct{ name, api, auth, origin string }{
		{"auth origin", defaultBaseURL, "http://auth.example.com", "http://auth.example.com"},
		{"api origin", "http://api.example.com/codex", authServer.URL, "http://api.example.com"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := NewClient()
			client.ApiBaseURL.Value = tc.api
			client.AuthBaseURL.Value = tc.auth
			client.RefreshToken.Value = "synthetic-refresh-token"

			// The check runs before any token request, so nothing is sent.
			err := client.configure()
			if err == nil || !strings.Contains(err.Error(), tc.origin) {
				t.Fatalf("configure() error = %v, want a refusal of %s", err, tc.origin)
			}
			if strings.Contains(err.Error(), "synthetic-refresh-token") {
				t.Fatalf("error leaks the refresh token: %v", err)
			}
		})
	}
}

func TestSetupRejectsPlaintextRemoteAuthOrigin(t *testing.T) {
	// Empty answers keep the current values.
	stdin, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	_ = w.Close()
	oldStdin := os.Stdin
	os.Stdin = stdin
	t.Cleanup(func() { os.Stdin = oldStdin; _ = stdin.Close() })

	client := NewClient()
	client.AuthBaseURL.Value = "http://auth.example.com"
	t.Setenv(client.AuthBaseURL.EnvVariable, "")
	t.Setenv(client.ApiBaseURL.EnvVariable, "")

	// The check runs before the OAuth flow opens a browser.
	if err := client.Setup(); err == nil || !strings.Contains(err.Error(), "http://auth.example.com") {
		t.Fatalf("Setup() error = %v, want a refusal of http://auth.example.com", err)
	}
}

// errorEventFrame is the flat SSE error event defined by the Responses API.
const errorEventFrame = "event: error\ndata: {\"type\":\"error\",\"code\":\"server_error\",\"message\":\"Stream aborted.\",\"param\":null,\"sequence_number\":2}"

func TestSendStreamReturnsErrorEvent(t *testing.T) {
	apiServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		writeSSE(w, "data: "+marshalJSON(t, map[string]any{
			"type":  string(constant.ResponseOutputTextDelta("").Default()),
			"delta": "partial",
		}))
		writeSSE(w, errorEventFrame)
		writeSSE(w, "data: "+marshalJSON(t, map[string]any{
			"type":  string(constant.ResponseOutputTextDelta("").Default()),
			"delta": "LATE",
		}))
	}))
	defer apiServer.Close()

	client := newConfiguredTestClient(t, apiServer.URL, "acct_err", testJWT("acct_err", time.Now().Add(time.Hour)))

	updates := make(chan domain.StreamUpdate, 8)
	err := client.SendStream(context.Background(), []*chat.ChatCompletionMessage{
		{Role: chat.ChatMessageRoleUser, Content: "Hello"},
	}, &domain.ChatOptions{Model: "gpt-5.4"}, updates)
	if want := "Stream aborted. (server_error)"; err == nil || err.Error() != want {
		t.Fatalf("SendStream() error = %v, want %q", err, want)
	}
	var content string
	for u := range updates {
		if u.Type == domain.StreamTypeContent {
			content += u.Content
		}
	}
	if content != "partial" {
		t.Fatalf("SendStream() content = %q, want %q", content, "partial")
	}
}

func TestSendReturnsErrorEvent(t *testing.T) {
	apiServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		writeSSE(w, `data: {"type":"response.output_text.delta","delta":"partial"}`)
		writeSSE(w, errorEventFrame)
		writeSSE(w, `data: {"type":"response.output_text.delta","delta":"LATE"}`)
	}))
	defer apiServer.Close()

	client := newConfiguredTestClient(t, apiServer.URL, "acct_err", testJWT("acct_err", time.Now().Add(time.Hour)))

	text, err := client.Send(context.Background(), []*chat.ChatCompletionMessage{
		{Role: chat.ChatMessageRoleUser, Content: "Hello"},
	}, &domain.ChatOptions{Model: "gpt-5.4"})
	if want := "Stream aborted. (server_error)"; err == nil || err.Error() != want {
		t.Fatalf("Send() error = %v, want %q", err, want)
	}
	if text != "" {
		t.Fatalf("Send() text = %q, want empty", text)
	}
}

// A cancel during the refresh must not drop the rotated refresh token.
func TestEnsureAccessTokenRefreshSurvivesCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	authServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/oauth/token" {
			http.NotFound(w, r)
			return
		}
		// The run is canceled while the server handles the refresh.
		cancel()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(refreshResponse{
			IDToken:      testJWT("acct_cancel", time.Now().Add(2*time.Hour)),
			AccessToken:  testJWT("acct_cancel", time.Now().Add(2*time.Hour)),
			RefreshToken: "refresh-after-cancel",
		})
	}))
	defer authServer.Close()

	client := NewClient()
	client.ApiBaseURL.Value = "https://example.invalid"
	client.AuthBaseURL.Value = authServer.URL
	client.RefreshToken.Value = "refresh-old"
	client.AccessToken.Value = testJWT("acct_cancel", time.Now().Add(-time.Hour))
	client.AccountID.Value = "acct_cancel"

	if _, _, err := client.ensureAccessToken(ctx, false); err != nil {
		t.Fatalf("ensureAccessToken() error = %v", err)
	}
	if client.RefreshToken.Value != "refresh-after-cancel" {
		t.Fatalf("refresh token = %q, want refresh-after-cancel", client.RefreshToken.Value)
	}
}
