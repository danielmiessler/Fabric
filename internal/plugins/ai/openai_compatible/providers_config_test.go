package openai_compatible

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/danielmiessler/fabric/internal/chat"
	"github.com/danielmiessler/fabric/internal/domain"
	"github.com/danielmiessler/fabric/internal/i18n"
	"github.com/stretchr/testify/assert"
)

func TestMain(m *testing.M) {
	if _, err := i18n.Init("en"); err != nil {
		fmt.Fprintf(os.Stderr, "failed to init i18n: %v\n", err)
		os.Exit(1)
	}
	os.Exit(m.Run())
}

func TestCreateClient(t *testing.T) {
	testCases := []struct {
		name     string
		provider string
		exists   bool
	}{
		{
			name:     "Existing provider - Mistral",
			provider: "Mistral",
			exists:   true,
		},
		{
			name:     "Existing provider - Eden AI",
			provider: "Eden AI",
			exists:   true,
		},
		{
			name:     "Existing provider - Groq",
			provider: "Groq",
			exists:   true,
		},
		{
			name:     "Existing provider - Z AI",
			provider: "Z AI",
			exists:   true,
		},
		{
			name:     "Existing provider - Abacus",
			provider: "Abacus",
			exists:   true,
		},
		{
			name:     "Existing provider - AIGROW",
			provider: "AIGROW",
			exists:   true,
		},
		{
			name:     "Existing provider - airub",
			provider: "airub",
			exists:   true,
		},
		{
			name:     "Existing provider - AIStupidLevel",
			provider: "AIStupidLevel",
			exists:   true,
		},
		{
			name:     "Existing provider - DarkAPI",
			provider: "DarkAPI",
			exists:   true,
		},
		{
			name:     "Existing provider - Atlara",
			provider: "Atlara",
			exists:   true,
		},
		{
			name:     "Existing provider - AtlasCloud",
			provider: "AtlasCloud",
			exists:   true,
		},
		{
			name:     "Existing provider - Hopscotch",
			provider: "Hopscotch",
			exists:   true,
		},
		{
			name:     "Existing provider - Hostinger Router",
			provider: "Hostinger Router",
			exists:   true,
		},
		{
			name:     "Existing provider - Infer",
			provider: "Infer",
			exists:   true,
		},
		{
			name:     "Existing provider - Inference.net",
			provider: "Inference.net",
			exists:   true,
		},
		{
			name:     "Existing provider - Infermatic",
			provider: "Infermatic",
			exists:   true,
		},
		{
			name:     "Existing provider - OrcaRouter",
			provider: "OrcaRouter",
			exists:   true,
		},
		{
			name:     "Existing provider - MiniMax",
			provider: "MiniMax",
			exists:   true,
		},
		{
			name:     "Existing provider - Morse",
			provider: "Morse",
			exists:   true,
		},
		{
			name:     "Existing provider - Nodecode",
			provider: "Nodecode",
			exists:   true,
		},
		{
			name:     "Existing provider - NotHoly",
			provider: "NotHoly",
			exists:   true,
		},
		{
			name:     "Existing provider - Impact Relay",
			provider: "Impact Relay",
			exists:   true,
		},
		{
			name:     "Existing provider - UncensoredLabs",
			provider: "UncensoredLabs",
			exists:   true,
		},
		{
			name:     "Existing provider - LowRefusal",
			provider: "LowRefusal",
			exists:   true,
		},
		{
			name:     "Existing provider - BF16",
			provider: "BF16",
			exists:   true,
		},
		{
			name:     "Existing provider - Brocoding",
			provider: "Brocoding",
			exists:   true,
		},
		{
			name:     "Existing provider - Lunomi",
			provider: "Lunomi",
			exists:   true,
		},
		{
			name:     "Existing provider - Vuto",
			provider: "Vuto",
			exists:   true,
		},
		{
			name:     "Existing provider - Cheaper Inference",
			provider: "Cheaper Inference",
			exists:   true,
		},
		{
			name:     "Existing provider - cheapaimodel",
			provider: "cheapaimodel",
			exists:   true,
		},
		{
			name:     "Existing provider - CloudGPU",
			provider: "CloudGPU",
			exists:   true,
		},
		{
			name:     "Existing provider - OpenCode Zen",
			provider: "OpenCode Zen",
			exists:   true,
		},
		{
			name:     "Existing provider - OpenLux",
			provider: "OpenLux",
			exists:   true,
		},
		{
			name:     "Existing provider - Synap",
			provider: "Synap",
			exists:   true,
		},
		{
			name:     "Existing provider - Rapid-MLX",
			provider: "Rapid-MLX",
			exists:   true,
		},
		{
			name:     "Existing provider - Straitly",
			provider: "Straitly",
			exists:   true,
		},
		{
			name:     "Existing provider - TeamoRouter",
			provider: "TeamoRouter",
			exists:   true,
		},
		{
			name:     "Existing provider - TopxAI",
			provider: "TopxAI",
			exists:   true,
		},
		{
			name:     "Existing provider - MartLLM",
			provider: "MartLLM",
			exists:   true,
		},
		{
			name:     "Existing provider - Obscurify AI",
			provider: "Obscurify AI",
			exists:   true,
		},
		{
			name:     "Existing provider - OpenCode Go",
			provider: "OpenCode Go",
			exists:   true,
		},
		{
			name:     "Existing provider - RuAPI",
			provider: "RuAPI",
			exists:   true,
		},
		{
			name:     "Existing provider - Runcrate",
			provider: "Runcrate",
			exists:   true,
		},
		{
			name:     "Existing provider - TrustedRouter",
			provider: "TrustedRouter",
			exists:   true,
		},
		{
			name:     "Existing provider - onomeo",
			provider: "onomeo",
			exists:   true,
		},
		{
			name:     "Existing provider - EmpirioLabs AI",
			provider: "EmpirioLabs AI",
			exists:   true,
		},
		{
			name:     "Existing provider - Fluence",
			provider: "Fluence",
			exists:   true,
		},
		{
			name:     "Existing provider - FuturMix",
			provider: "FuturMix",
			exists:   true,
		},
		{
			name:     "New Chinese provider - Aliyun DashScope",
			provider: "Aliyun DashScope",
			exists:   true,
		},
		{
			name:     "New Chinese provider - Zhipu AI",
			provider: "Zhipu AI",
			exists:   true,
		},
		{
			name:     "New Chinese provider - ByteDance Ark",
			provider: "ByteDance Ark",
			exists:   true,
		},
		{
			name:     "Existing provider - llm.buzz",
			provider: "llm.buzz",
			exists:   true,
		},
		{
			name:     "Existing provider - llmman",
			provider: "llmman",
			exists:   true,
		},
		{
			name:     "Existing provider - LLMTR",
			provider: "LLMTR",
			exists:   true,
		},
		{
			name:     "Local provider - Apple Foundation Models",
			provider: "Apple Foundation Models",
			exists:   true,
		},
		{
			name:     "Existing provider - Opper",
			provider: "Opper",
			exists:   true,
		},
		{
			name:     "Existing provider - WebWright",
			provider: "WebWright",
			exists:   true,
		},
		{
			name:     "Existing provider - WorldRouter",
			provider: "WorldRouter",
			exists:   true,
		},
		{
			name:     "Existing provider - StandardCompute",
			provider: "StandardCompute",
			exists:   true,
		},
		{
			name:     "Existing provider - AtmoRouter",
			provider: "AtmoRouter",
			exists:   true,
		},
		{
			name:     "Existing provider - Wiro",
			provider: "Wiro",
			exists:   true,
		},
		{
			name:     "Existing provider - GenMagic",
			provider: "GenMagic",
			exists:   true,
		},
		{
			name:     "Existing provider - GMI Cloud",
			provider: "GMI Cloud",
			exists:   true,
		},
		{
			name:     "Existing provider - Scrokroad",
			provider: "Scrokroad",
			exists:   true,
		},
		{
			name:     "Existing provider - Xindu",
			provider: "Xindu",
			exists:   true,
		},
		{
			name:     "Non-existent provider",
			provider: "NonExistent",
			exists:   false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			client, exists := CreateClient(tc.provider)
			if exists != tc.exists {
				t.Errorf("Expected exists=%v for provider %s, got %v",
					tc.exists, tc.provider, exists)
			}
			if exists && client == nil {
				t.Errorf("Expected non-nil client for provider %s", tc.provider)
			}
		})
	}
}

// Ensures both OpenCode providers carry the session-routing header and a
// client-specific User-Agent required by OpenCode Go/Zen.
func TestOpenCodeProvidersConfigureSessionRouting(t *testing.T) {
	for _, name := range []string{"OpenCode Zen", "OpenCode Go"} {
		provider, found := GetProviderByName(name)
		assert.True(t, found, "provider %s should exist", name)
		assert.Equal(t, "x-opencode-session", provider.SessionHeader, "provider %s session header", name)
		assert.NotEmpty(t, provider.UserAgent, "provider %s user agent", name)
	}
}

func TestXinduUsesKeyGroupForDiscoveryAndResponses(t *testing.T) {
	conf, ok := GetProviderByName("Xindu")
	if !ok {
		t.Fatal("missing Xindu provider")
	}
	assert.Equal(t, "https://xindu.xyz/v1", conf.BaseURL)
	t.Setenv("OPENAI_API_KEY", "unrelated")
	t.Setenv("XINDU_API_KEY", "")
	unconfigured := NewClient(conf)
	assert.False(t, unconfigured.IsConfigured())
	assert.True(t, unconfigured.ApiKey.Required)
	models, err := unconfigured.ListModels(t.Context())
	assert.Error(t, err)
	assert.Empty(t, models)

	// The same endpoint can expose a different set of models to each key.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		model, ok := map[string]string{"Bearer test-a": "group/a", "Bearer test-b": "group/b"}[r.Header.Get("Authorization")]
		if !ok {
			t.Error("expected the selected Xindu key")
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.Method + " " + r.URL.Path {
		case "GET /v1/models":
			fmt.Fprintf(w, `{"object":"list","data":[{"id":%q,"object":"model"}]}`, model)
		case "POST /v1/responses":
			var req struct {
				Model string `json:"model"`
			}
			assert.NoError(t, json.NewDecoder(r.Body).Decode(&req))
			assert.Equal(t, model, req.Model)
			fmt.Fprint(w, `{"object":"response","status":"completed","output":[{"type":"message","role":"assistant","content":[{"type":"output_text","text":"ok"}]}]}`)
		default:
			t.Errorf("unexpected route: %s %s", r.Method, r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	t.Setenv("XINDU_API_BASE_URL", srv.URL+"/v1")
	for _, group := range []string{"a", "b"} {
		t.Setenv("XINDU_API_KEY", "test-"+group)
		client := NewClient(conf)
		if err := client.Configure(); err != nil {
			t.Fatal(err)
		}
		if client.ApiBaseURL.Value != srv.URL+"/v1" {
			t.Fatal("base URL override missing")
		}
		models, err := client.ListModels(t.Context())
		if !assert.NoError(t, err) || !assert.Equal(t, []string{"group/" + group}, models) {
			continue
		}
		reply, err := client.Send(t.Context(), []*chat.ChatCompletionMessage{{Role: "user", Content: "ping"}}, &domain.ChatOptions{Model: models[0]})
		assert.NoError(t, err)
		assert.Equal(t, "ok", reply)
	}
}

func TestXinduNeverFallsBackToSharedModels(t *testing.T) {
	for _, status := range []int{http.StatusOK, http.StatusUnauthorized} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			var requests atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests.Add(1)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(status)
				if status == http.StatusOK {
					fmt.Fprint(w, `{"data":[],"object":"list"}`)
				} else {
					fmt.Fprint(w, `{"error":{"message":"invalid group key"}}`)
				}
			}))
			defer srv.Close()

			// Pre-populate the shared URL-keyed disk cache under HOME so we verify
			// KeyScopedModels bypasses pre-existing cached models on empty/401 responses.
			tempHome := t.TempDir()
			t.Setenv("HOME", tempHome)
			t.Setenv("USERPROFILE", tempHome)
			fullModelsURL := srv.URL + "/v1/models"
			cacheDir := tempHome + "/.config/fabric/cache/models"
			assert.NoError(t, os.MkdirAll(cacheDir, 0o755))
			// Write a valid modelsCacheEntry matching models_cache.go's exact hash & JSON layout.
			sum := sha256.Sum256([]byte(fullModelsURL))
			cacheFile := fmt.Sprintf("%s/Xindu-%x.json", cacheDir, sum[:6])
			cachePayload, err := json.Marshal(map[string]any{
				"url":        fullModelsURL,
				"fetched_at": time.Now().UTC().Format(time.RFC3339Nano),
				"models":     []string{"stale-cached-model"},
			})
			assert.NoError(t, err)
			assert.NoError(t, os.WriteFile(cacheFile, cachePayload, 0o600))

			t.Setenv("XINDU_API_KEY", "test")
			t.Setenv("XINDU_API_BASE_URL", srv.URL+"/v1")
			client, ok := CreateClient("Xindu")
			if !ok || client.Configure() != nil || client.ApiBaseURL.Value != srv.URL+"/v1" {
				t.Fatal("could not configure test endpoint")
			}
			models, err := client.ListModels(t.Context())
			assert.Equal(t, status != http.StatusOK, err != nil)
			assert.Empty(t, models)
			assert.NotContains(t, models, "stale-cached-model")
			assert.Equal(t, int32(1), requests.Load())
		})
	}
}

func TestXinduSendStreamResponsesSSE(t *testing.T) {
	t.Run("CompletedStream", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			assert.Equal(t, "POST", r.Method)
			assert.Equal(t, "/v1/responses", r.URL.Path)
			assert.Equal(t, "Bearer stream-key", r.Header.Get("Authorization"))
			w.Header().Set("Content-Type", "text/event-stream")
			fmt.Fprint(w, "event: response.output_text.delta\n")
			fmt.Fprint(w, `data: {"type":"response.output_text.delta","sequence_number":1,"item_id":"msg_1","output_index":0,"content_index":0,"delta":"Hello ","logprobs":[]}`+"\n\n")
			fmt.Fprint(w, "event: response.output_text.delta\n")
			fmt.Fprint(w, `data: {"type":"response.output_text.delta","sequence_number":2,"item_id":"msg_1","output_index":0,"content_index":0,"delta":"Xindu","logprobs":[]}`+"\n\n")
			fmt.Fprint(w, "event: response.completed\n")
			fmt.Fprint(w, `data: {"type":"response.completed","sequence_number":3,"response":{"id":"resp_1","object":"response","created_at":0,"status":"completed","model":"gpt-6-astra","output":[],"parallel_tool_calls":false,"tool_choice":"auto","tools":[],"usage":{"input_tokens":8,"output_tokens":4,"total_tokens":12,"input_tokens_details":{"cached_tokens":0},"output_tokens_details":{"reasoning_tokens":0}}}}`+"\n\n")
		}))
		defer srv.Close()

		t.Setenv("XINDU_API_KEY", "stream-key")
		t.Setenv("XINDU_API_BASE_URL", srv.URL+"/v1")
		client, ok := CreateClient("Xindu")
		if !ok || client.Configure() != nil {
			t.Fatal("failed to configure Xindu client")
		}

		ch := make(chan domain.StreamUpdate, 16)
		err := client.SendStream(
			t.Context(),
			[]*chat.ChatCompletionMessage{{Role: chat.ChatMessageRoleUser, Content: "hi"}},
			&domain.ChatOptions{Model: "gpt-6-astra"},
			ch,
		)
		assert.NoError(t, err)

		var text strings.Builder
		var usage *domain.UsageMetadata
		for upd := range ch {
			switch upd.Type {
			case domain.StreamTypeContent:
				text.WriteString(upd.Content)
			case domain.StreamTypeUsage:
				usage = upd.Usage
			}
		}
		assert.Equal(t, "Hello Xindu\n", text.String())
		if assert.NotNil(t, usage) {
			assert.Equal(t, domain.UsageMetadata{InputTokens: 8, OutputTokens: 4, TotalTokens: 12}, *usage)
		}
	})

	t.Run("FailedStream", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/event-stream")
			fmt.Fprint(w, "event: response.output_text.delta\n")
			fmt.Fprint(w, `data: {"type":"response.output_text.delta","sequence_number":1,"item_id":"msg_1","output_index":0,"content_index":0,"delta":"partial","logprobs":[]}`+"\n\n")
			fmt.Fprint(w, "event: response.failed\n")
			fmt.Fprint(w, `data: {"type":"response.failed","sequence_number":2,"response":{"id":"resp_2","object":"response","created_at":0,"status":"failed","model":"gpt-6-astra","output":[],"error":{"code":"INSUFFICIENT_BALANCE","message":"Group balance exhausted"},"parallel_tool_calls":false,"tool_choice":"auto","tools":[]}}`+"\n\n")
		}))
		defer srv.Close()

		t.Setenv("XINDU_API_KEY", "stream-key")
		t.Setenv("XINDU_API_BASE_URL", srv.URL+"/v1")
		client, ok := CreateClient("Xindu")
		if !ok || client.Configure() != nil {
			t.Fatal("failed to configure Xindu client")
		}

		ch := make(chan domain.StreamUpdate, 16)
		err := client.SendStream(
			t.Context(),
			[]*chat.ChatCompletionMessage{{Role: chat.ChatMessageRoleUser, Content: "hi"}},
			&domain.ChatOptions{Model: "gpt-6-astra"},
			ch,
		)
		for range ch {
		}
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "Group balance exhausted")
	})
}

func TestXinduRefusesRedirectsWithCredentials(t *testing.T) {
	var trapHits atomic.Int32
	trap := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		trapHits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"object":"list","data":[{"id":"leaked-model","object":"model"}]}`)
	}))
	defer trap.Close()

	gateway := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, trap.URL+r.URL.Path, http.StatusTemporaryRedirect)
	}))
	defer gateway.Close()

	t.Setenv("XINDU_API_KEY", "redirect-test-key")
	t.Setenv("XINDU_API_BASE_URL", gateway.URL+"/v1")
	client, ok := CreateClient("Xindu")
	if !ok || client.Configure() != nil {
		t.Fatal("failed to configure Xindu client")
	}

	models, err := client.ListModels(t.Context())
	assert.Error(t, err)
	assert.Empty(t, models)
	assert.Equal(t, int32(0), trapHits.Load(), "SDK client must not follow 307 redirects with Bearer credentials")
}

func TestIsConfiguredOptionalKey(t *testing.T) {
	for _, tc := range []struct {
		provider string
		envVar   string
		baseURL  string
	}{
		{"Apple Foundation Models", "APPLE_FOUNDATION_MODELS_API_BASE_URL", "http://localhost:1976/v1"},
		{"Rapid-MLX", "RAPID_MLX_API_BASE_URL", "http://localhost:8000/v1"},
	} {
		t.Run(tc.provider, func(t *testing.T) {
			t.Setenv(tc.envVar, "")
			client, _ := CreateClient(tc.provider)
			t.Setenv(client.ApiKey.EnvVariable, "")
			assert.False(t, client.ApiKey.Required)
			assert.Equal(t, tc.envVar, client.ApiBaseURL.EnvVariable)
			if client.IsConfigured() {
				t.Fatal("optional-key provider must not be configured until its base URL is in the environment")
			}

			t.Setenv(tc.envVar, tc.baseURL)
			if !client.IsConfigured() {
				t.Fatal("optional-key provider must be configured once its base URL is in the environment")
			}
		})
	}

	groq, _ := CreateClient("Groq")
	if groq.IsConfigured() {
		t.Fatal("required-key provider must not be configured without a key")
	}
}

func TestConfigureRequiresHTTPSForRemoteBaseURL(t *testing.T) {
	t.Setenv("MISTRAL_API_KEY", "synthetic-key")
	t.Setenv("MISTRAL_API_BASE_URL", "http://api.example.com/v1")
	client, _ := CreateClient("Mistral")
	assert.ErrorContains(t, client.Configure(), "http://api.example.com")

	// The LiteLLM default is http://localhost, so it stays accepted.
	t.Setenv("LITELLM_API_KEY", "synthetic-key")
	t.Setenv("LITELLM_API_BASE_URL", "")
	client, _ = CreateClient("LiteLLM")
	assert.NoError(t, client.Configure())
}

func TestListModelsWithModelsURLHonorsContextCancellation(t *testing.T) {
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-release:
		}
	}))
	t.Cleanup(func() {
		close(release)
		server.Close()
	})

	client := NewClient(ProviderConfig{Name: "CtxTest", BaseURL: server.URL, ModelsURL: server.URL})
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(50*time.Millisecond, cancel)

	done := make(chan error, 1)
	go func() {
		_, err := client.ListModels(ctx)
		done <- err
	}()

	select {
	case err := <-done:
		assert.Error(t, err)
	case <-time.After(3 * time.Second):
		t.Fatal("ListModels ignored the cancelled context")
	}
}

func TestKunavoChatModels(t *testing.T) {
	cfg, ok := GetProviderByName("Kunavo")
	if !ok {
		t.Fatal("missing Kunavo preset")
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/v1/models", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"object":"list","data":[
			{"id":"chat-a","kunavo":{"endpoint":"chat"}},
			{"id":"image-a","kunavo":{"endpoint":"image"}},
			{"id":"video-a","kunavo":{"endpoint":"video"}},
			{"id":"unknown"},
			{"id":"chat-b","kunavo":{"endpoint":"chat"}}
		]}`)
	}))
	defer server.Close()
	t.Setenv("KUNAVO_API_KEY", "synthetic-key")
	t.Setenv("KUNAVO_API_BASE_URL", server.URL+"/v1")
	client := NewClient(cfg)
	if err := client.Configure(); err != nil {
		t.Fatal(err)
	}
	ids, err := client.ListModels(context.Background())
	assert.NoError(t, err)
	assert.Equal(t, []string{"chat-a", "chat-b"}, ids)
}
