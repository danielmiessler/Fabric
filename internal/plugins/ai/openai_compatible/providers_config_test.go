package openai_compatible

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/danielmiessler/fabric/internal/i18n"
	"github.com/danielmiessler/fabric/internal/plugins/ai/openai"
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
			name:     "Existing provider - BullModel",
			provider: "BullModel",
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
			name:     "Existing provider - BeatAPI",
			provider: "BeatAPI",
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
			name:     "Existing provider - Guts Verse",
			provider: "Guts Verse",
			exists:   true,
		},
		{
			name:     "Existing provider - Sidehop",
			provider: "Sidehop",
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

// Two keys at the same URL can see different models. A key-scoped provider
// must not read or write the shared model cache, which uses only the URL.
func TestKeyScopedModelsSkipSharedCache(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.Header.Get("Authorization") {
		case "Bearer key-a":
			fmt.Fprint(w, `{"object":"list","data":[{"id":"model-a"}]}`)
		case "Bearer key-b":
			fmt.Fprint(w, `{"object":"list","data":[]}`)
		default:
			w.WriteHeader(http.StatusUnauthorized)
			fmt.Fprint(w, `{"error":{"message":"invalid key"}}`)
		}
	}))
	defer server.Close()

	cfg := ProviderConfig{Name: "KeyScoped", BaseURL: server.URL + "/v1", KeyScopedModels: true}
	_, err := NewClient(cfg).ListModels(context.Background())
	assert.Error(t, err, "client without Configure")

	list := func(key string) ([]string, error) {
		t.Setenv("KEYSCOPED_API_KEY", key)
		client := NewClient(cfg)
		if err := client.Configure(); err != nil {
			t.Fatal(err)
		}
		return client.ListModels(context.Background())
	}
	models, err := list("key-a")
	assert.NoError(t, err)
	assert.Equal(t, []string{"model-a"}, models)
	cached, _ := os.ReadDir(filepath.Join(home, ".config", "fabric", "cache", "models"))
	assert.Empty(t, cached, "key-scoped list written to the shared cache")

	// Put the key-a list in the shared cache, as a provider without the flag does.
	_, err = openai.FetchModelsDirectly(context.Background(), cfg.BaseURL, "key-a", cfg.Name, nil)
	assert.NoError(t, err)

	models, err = list("key-b")
	assert.NoError(t, err)
	assert.Empty(t, models, "empty list must not fall back to the cache")
	models, err = list("bad-key")
	assert.Error(t, err)
	assert.Empty(t, models, "error must not fall back to the cache")
}

// Xindu runs Sub2API, where each key group sees its own models. A stale list
// for another key must not reach Xindu through the shared cache.
func TestXinduModelsAreKeyScoped(t *testing.T) {
	cfg, ok := GetProviderByName("Xindu")
	if !ok {
		t.Fatal("missing Xindu provider")
	}
	assert.True(t, cfg.KeyScopedModels)

	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.Header.Get("Authorization") {
		case "Bearer group-a-key":
			fmt.Fprint(w, `{"object":"list","data":[{"id":"group-a/model"}]}`)
		case "Bearer group-b-key":
			fmt.Fprint(w, `{"object":"list","data":[]}`)
		default:
			w.WriteHeader(http.StatusUnauthorized)
			fmt.Fprint(w, `{"code":"API_KEY_REQUIRED","message":"API key is required"}`)
		}
	}))
	defer server.Close()
	cfg.BaseURL = server.URL + "/v1"

	// Store a stale list under the same URL, as an unflagged client would.
	_, err := openai.FetchModelsDirectly(context.Background(), cfg.BaseURL, "group-a-key", cfg.Name, nil)
	assert.NoError(t, err)
	stale := filepath.Join(home, ".config", "fabric", "cache", "models")
	entries, _ := os.ReadDir(stale)
	assert.NotEmpty(t, entries, "setup: shared cache should hold the group-a list")

	list := func(key string) ([]string, error) {
		t.Setenv("XINDU_API_KEY", key)
		client := NewClient(cfg)
		if err := client.Configure(); err != nil {
			t.Fatal(err)
		}
		return client.ListModels(context.Background())
	}
	models, err := list("group-a-key")
	assert.NoError(t, err)
	assert.Equal(t, []string{"group-a/model"}, models)

	models, err = list("group-b-key")
	assert.NoError(t, err)
	assert.Empty(t, models, "group-b must not receive the cached group-a list")

	models, err = list("revoked-key")
	assert.Error(t, err)
	assert.Empty(t, models, "a 401 must not fall back to the cached list")
}

func TestKitoolUsesActiveKeyForModelDiscovery(t *testing.T) {
	cfg, ok := GetProviderByName("Kitool")
	if !ok {
		t.Fatal("missing Kitool provider")
	}
	assert.Equal(t, "https://kitool.ai/v1", cfg.BaseURL)
	assert.False(t, cfg.ImplementsResponses)
	assert.True(t, cfg.KeyScopedModels)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/v1/models", r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		switch r.Header.Get("Authorization") {
		case "Bearer key-a":
			fmt.Fprint(w, `{"object":"list","data":[{"id":"model-a"}]}`)
		case "Bearer key-b":
			fmt.Fprint(w, `{"object":"list","data":[{"id":"model-b"}]}`)
		default:
			w.WriteHeader(http.StatusUnauthorized)
		}
	}))
	defer server.Close()
	t.Setenv("KITOOL_API_BASE_URL", server.URL+"/v1")
	for _, suffix := range []string{"a", "b"} {
		t.Setenv("KITOOL_API_KEY", "key-"+suffix)
		client := NewClient(cfg)
		if err := client.Configure(); err != nil {
			t.Fatal(err)
		}
		ids, err := client.ListModels(context.Background())
		assert.NoError(t, err)
		assert.Equal(t, []string{"model-" + suffix}, ids)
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
