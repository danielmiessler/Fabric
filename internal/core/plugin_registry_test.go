package core

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/danielmiessler/fabric/internal/chat"
	"github.com/danielmiessler/fabric/internal/domain"
	"github.com/danielmiessler/fabric/internal/i18n"
	debuglog "github.com/danielmiessler/fabric/internal/log"
	"github.com/danielmiessler/fabric/internal/plugins"
	"github.com/danielmiessler/fabric/internal/plugins/ai"
	"github.com/danielmiessler/fabric/internal/plugins/ai/codex"
	"github.com/danielmiessler/fabric/internal/plugins/db/fsdb"
	"github.com/danielmiessler/fabric/internal/tools"
	"github.com/joho/godotenv"
	"github.com/stretchr/testify/require"
)

func TestSaveEnvFile(t *testing.T) {
	db := fsdb.NewDb(os.TempDir())
	registry, err := NewPluginRegistry(db)
	if err != nil {
		t.Fatalf("NewPluginRegistry() error = %v", err)
	}

	err = registry.SaveEnvFile()
	if err != nil {
		t.Fatalf("SaveEnvFile() error = %v", err)
	}
}

// testVendor implements ai.Vendor.
type testVendor struct {
	name         string
	models       []string
	configureErr error
	listErr      error
}

func (m *testVendor) GetName() string                              { return m.name }
func (m *testVendor) GetSetupDescription() string                  { return m.name }
func (m *testVendor) IsConfigured() bool                           { return true }
func (m *testVendor) Configure() error                             { return m.configureErr }
func (m *testVendor) Setup() error                                 { return nil }
func (m *testVendor) SetupFillEnvFileContent(*bytes.Buffer)        {}
func (m *testVendor) ListModels(context.Context) ([]string, error) { return m.models, m.listErr }
func (m *testVendor) SendStream(context.Context, []*chat.ChatCompletionMessage, *domain.ChatOptions, chan domain.StreamUpdate) error {
	return nil
}
func (m *testVendor) Send(context.Context, []*chat.ChatCompletionMessage, *domain.ChatOptions) (string, error) {
	return "", nil
}
func (m *testVendor) NeedsRawMode(string) bool { return false }

func TestGetChatter_WarnsOnAmbiguousModel(t *testing.T) {
	tempDir := t.TempDir()
	db := fsdb.NewDb(tempDir)

	vendorA := &testVendor{name: "VendorA", models: []string{"shared-model"}}
	vendorB := &testVendor{name: "VendorB", models: []string{"shared-model"}}

	vm := ai.NewVendorsManager()
	vm.AddVendors(vendorA, vendorB)

	defaults := &tools.Defaults{
		PluginBase:         &plugins.PluginBase{},
		Vendor:             &plugins.Setting{Value: "VendorA"},
		Model:              &plugins.SetupQuestion{Setting: &plugins.Setting{Value: "shared-model"}},
		ModelContextLength: &plugins.SetupQuestion{Setting: &plugins.Setting{Value: "0"}},
	}

	registry := &PluginRegistry{Db: db, VendorManager: vm, Defaults: defaults}

	r, w, _ := os.Pipe()
	oldStderr := os.Stderr
	os.Stderr = w
	// debuglog.Log writes to its own output, not to os.Stderr, so redirect it too.
	debuglog.SetOutput(w)
	defer func() {
		os.Stderr = oldStderr
		debuglog.SetOutput(oldStderr)
	}()

	chatter, err := registry.GetChatter("shared-model", 0, "", false, false)
	w.Close()
	warning, _ := io.ReadAll(r)

	if err != nil {
		t.Fatalf("GetChatter() error = %v", err)
	}
	// GetModels collects vendor results from goroutines, so either vendor can come first.
	vendorName := chatter.vendor.GetName()
	if vendorName != "VendorA" && vendorName != "VendorB" {
		t.Fatalf("expected vendor VendorA or VendorB, got %s", vendorName)
	}
	if !strings.Contains(string(warning), "multiple vendors provide model shared-model") {
		t.Fatalf("expected warning about multiple vendors, got %q", string(warning))
	}
}

func TestGetChatter_AllowsExplicitCodexManualModel(t *testing.T) {
	tempDir := t.TempDir()
	db := fsdb.NewDb(tempDir)

	codexVendor := &testVendor{name: "Codex", models: []string{"gpt-5.4"}}

	vm := ai.NewVendorsManager()
	vm.AddVendors(codexVendor)

	defaults := &tools.Defaults{
		PluginBase:         &plugins.PluginBase{},
		Vendor:             &plugins.Setting{Value: "Codex"},
		Model:              &plugins.SetupQuestion{Setting: &plugins.Setting{Value: "gpt-5.4"}},
		ModelContextLength: &plugins.SetupQuestion{Setting: &plugins.Setting{Value: "0"}},
	}

	registry := &PluginRegistry{Db: db, VendorManager: vm, Defaults: defaults}

	chatter, err := registry.GetChatter("gpt-5.1-codex", 0, "Codex", false, false)
	if err != nil {
		t.Fatalf("GetChatter() error = %v", err)
	}
	if chatter.vendor.GetName() != "Codex" {
		t.Fatalf("expected Codex vendor, got %s", chatter.vendor.GetName())
	}
	if chatter.model != "gpt-5.1-codex" {
		t.Fatalf("expected manual Codex model to pass through, got %s", chatter.model)
	}
}

func TestGetChatter_AllowsExplicitCodexModelWhenListingFails(t *testing.T) {
	codexVendor := &testVendor{name: "Codex", listErr: errors.New("models endpoint down")}

	vm := ai.NewVendorsManager()
	vm.AddVendors(codexVendor)

	defaults := &tools.Defaults{
		PluginBase:         &plugins.PluginBase{},
		Vendor:             &plugins.Setting{Value: "Codex"},
		Model:              &plugins.SetupQuestion{Setting: &plugins.Setting{Value: "gpt-5.4"}},
		ModelContextLength: &plugins.SetupQuestion{Setting: &plugins.Setting{Value: "0"}},
	}

	registry := &PluginRegistry{Db: fsdb.NewDb(t.TempDir()), VendorManager: vm, Defaults: defaults}

	chatter, err := registry.GetChatter("gpt-5.1-codex", 0, "Codex", false, false)
	if err != nil {
		t.Fatalf("GetChatter() error = %v", err)
	}
	if chatter.model != "gpt-5.1-codex" {
		t.Fatalf("expected manual Codex model to pass through, got %s", chatter.model)
	}
}

func TestGetChatter_RejectsExplicitCodexModelFromOtherVendor(t *testing.T) {
	tempDir := t.TempDir()
	db := fsdb.NewDb(tempDir)

	codexVendor := &testVendor{name: "Codex", models: []string{"gpt-5.4"}}
	anthropicVendor := &testVendor{name: "Anthropic", models: []string{"claude-3.7-sonnet"}}

	vm := ai.NewVendorsManager()
	vm.AddVendors(codexVendor, anthropicVendor)

	defaults := &tools.Defaults{
		PluginBase:         &plugins.PluginBase{},
		Vendor:             &plugins.Setting{Value: "Codex"},
		Model:              &plugins.SetupQuestion{Setting: &plugins.Setting{Value: "gpt-5.4"}},
		ModelContextLength: &plugins.SetupQuestion{Setting: &plugins.Setting{Value: "0"}},
	}

	registry := &PluginRegistry{Db: db, VendorManager: vm, Defaults: defaults}

	if _, err := registry.GetChatter("claude-3.7-sonnet", 0, "Codex", false, false); err == nil {
		t.Fatal("expected GetChatter() to reject models that only belong to another vendor")
	}
}

func TestGetChatter_ParsesVendorModelPrefix(t *testing.T) {
	tempDir := t.TempDir()
	db := fsdb.NewDb(tempDir)

	ollamaVendor := &testVendor{name: "Ollama", models: []string{"some-namespace/model-name"}}

	vm := ai.NewVendorsManager()
	vm.AddVendors(ollamaVendor)

	defaults := &tools.Defaults{
		PluginBase:         &plugins.PluginBase{},
		Vendor:             &plugins.Setting{Value: "Ollama"},
		Model:              &plugins.SetupQuestion{Setting: &plugins.Setting{Value: "some-namespace/model-name"}},
		ModelContextLength: &plugins.SetupQuestion{Setting: &plugins.Setting{Value: "0"}},
	}

	registry := &PluginRegistry{Db: db, VendorManager: vm, Defaults: defaults}

	chatter, err := registry.GetChatter("ollama/some-namespace/model-name", 0, "", false, false)
	if err != nil {
		t.Fatalf("GetChatter() error = %v", err)
	}
	if chatter.vendor.GetName() != "Ollama" {
		t.Fatalf("expected Ollama vendor, got %s", chatter.vendor.GetName())
	}
	if chatter.model != "some-namespace/model-name" {
		t.Fatalf("expected model 'some-namespace/model-name', got %s", chatter.model)
	}
}

func TestGetChatter_VendorPrefixIgnoredWhenNotAVendor(t *testing.T) {
	tempDir := t.TempDir()
	db := fsdb.NewDb(tempDir)

	vendorA := &testVendor{name: "VendorA", models: []string{"notavendor/model"}}

	vm := ai.NewVendorsManager()
	vm.AddVendors(vendorA)

	defaults := &tools.Defaults{
		PluginBase:         &plugins.PluginBase{},
		Vendor:             &plugins.Setting{Value: "VendorA"},
		Model:              &plugins.SetupQuestion{Setting: &plugins.Setting{Value: "notavendor/model"}},
		ModelContextLength: &plugins.SetupQuestion{Setting: &plugins.Setting{Value: "0"}},
	}

	registry := &PluginRegistry{Db: db, VendorManager: vm, Defaults: defaults}

	chatter, err := registry.GetChatter("notavendor/model", 0, "", false, false)
	if err != nil {
		t.Fatalf("GetChatter() error = %v", err)
	}
	if chatter.vendor.GetName() != "VendorA" {
		t.Fatalf("expected VendorA vendor, got %s", chatter.vendor.GetName())
	}
	if chatter.model != "notavendor/model" {
		t.Fatalf("expected model 'notavendor/model', got %s", chatter.model)
	}
}

func TestGetChatter_ReportsConfigureError(t *testing.T) {
	if _, err := i18n.Init("en"); err != nil {
		t.Fatalf("i18n.Init() error = %v", err)
	}
	for _, tt := range []struct {
		name, model, vendor string
	}{
		{"empty model", "", ""},
		{"model", "gpt-5.6-sol", ""},
		{"named vendor", "gpt-5.6-sol", "Codex"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			configureErr := errors.New(i18n.T("codex_login_refresh_failed"))
			registry := newInactiveVendorRegistry(t, "Codex", "gpt-5.6-sol", &testVendor{
				name: "Codex", models: []string{"gpt-5.6-sol"}, configureErr: configureErr,
			})
			_, err := registry.GetChatter(tt.model, 0, tt.vendor, false, false)
			if !errors.Is(err, configureErr) {
				t.Fatalf("GetChatter() error = %v, want %v", err, configureErr)
			}
		})
	}
}

func TestGetChatter_ActivatesInactiveVendor(t *testing.T) {
	for _, tt := range []struct {
		name, model, vendor string
	}{
		{"named", "gpt-5.6-sol", "Codex"},
		{"default for model", "gpt-5.6-sol", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			codexVendor := &testVendor{name: "Codex", models: []string{"gpt-5.6-sol"}}
			registry := newInactiveVendorRegistry(t, "Codex", "gpt-5.6-sol", codexVendor)
			chatter, err := registry.GetChatter(tt.model, 0, tt.vendor, false, false)
			if err != nil {
				t.Fatalf("GetChatter() error = %v", err)
			}
			if chatter.vendor.GetName() != "Codex" {
				t.Fatalf("vendor = %s, want Codex", chatter.vendor.GetName())
			}
			if chatter.model != "gpt-5.6-sol" {
				t.Fatalf("model = %s, want gpt-5.6-sol", chatter.model)
			}
		})
	}
}

func TestNewPluginRegistry_CodexTokenPersist(t *testing.T) {
	dir := t.TempDir()
	db := fsdb.NewDb(dir)
	if err := db.SaveEnv("KEEP=old\n"); err != nil {
		t.Fatalf("SaveEnv() error = %v", err)
	}

	registry, err := NewPluginRegistry(db)
	if err != nil {
		t.Fatalf("NewPluginRegistry() error = %v", err)
	}

	vendor := registry.VendorsAll.FindByName("Codex")
	client, ok := vendor.(*codex.Client)
	if !ok || client == nil {
		t.Fatal("expected Codex client in VendorsAll")
	}
	if client.TokenPersist == nil {
		t.Fatal("TokenPersist is nil")
	}

	client.AccessToken.Value = "access-live"
	client.RefreshToken.Value = "refresh-live"
	client.AccountID.Value = "acct-live"
	if err := client.TokenPersist(); err != nil {
		t.Fatalf("TokenPersist() error = %v", err)
	}

	parsed, err := godotenv.Read(db.EnvFilePath)
	if err != nil {
		t.Fatalf("godotenv.Read() error = %v", err)
	}
	if parsed["KEEP"] != "old" {
		t.Fatalf("KEEP = %q, want old", parsed["KEEP"])
	}
	if parsed[client.AccessToken.EnvVariable] != "access-live" {
		t.Fatalf("access = %q, want access-live", parsed[client.AccessToken.EnvVariable])
	}
	if parsed[client.RefreshToken.EnvVariable] != "refresh-live" {
		t.Fatalf("refresh = %q, want refresh-live", parsed[client.RefreshToken.EnvVariable])
	}
	if parsed[client.AccountID.EnvVariable] != "acct-live" {
		t.Fatalf("account = %q, want acct-live", parsed[client.AccountID.EnvVariable])
	}
}

func TestSetupStoresPerplexitySearchKeyApartFromVendorKey(t *testing.T) {
	const toolKey, vendorKey = "PERPLEXITY_SEARCH_API_KEY", "PERPLEXITY_API_KEY"
	for _, tc := range []struct {
		name, initial, toolAnswer, vendorAnswer, wantTool, wantVendor string
	}{
		{"tool key set", "", "tool-new", "", "tool-new", ""},
		{"tool key replaced", "tool-old", "tool-new", "", "tool-new", ""},
		{"tool key cleared", "tool-old", plugins.AnswerReset, "", "", ""},
		{"vendor key set with tool key", "", "tool-new", "vendor-new", "tool-new", "vendor-new"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir())
			t.Setenv(toolKey, tc.initial)
			t.Setenv(vendorKey, "")
			db := fsdb.NewDb(t.TempDir())
			registry, err := NewPluginRegistry(db)
			if err != nil {
				t.Fatalf("NewPluginRegistry() error = %v", err)
			}

			setups := []plugins.Plugin{registry.Perplexity}
			input := tc.toolAnswer + "\n"
			if tc.vendorAnswer != "" {
				setups = append(setups, registry.VendorsAll.FindByName("Perplexity"))
				input += tc.vendorAnswer + "\n\n" // Leave the next vendor setting unchanged.
			}
			setSetupInput(t, input)
			for _, plugin := range setups {
				if err = plugin.Setup(); err != nil {
					t.Fatalf("Setup() error = %v", err)
				}
				registry.registerVendor(plugin)
				if err = registry.SaveEnvFile(); err != nil {
					t.Fatalf("SaveEnvFile() error = %v", err)
				}
			}

			require.NoError(t, registry.SaveEnvFile())
			stored, err := db.ReadEnvFile()
			if err != nil {
				t.Fatalf("ReadEnvFile() error = %v", err)
			}
			if stored[toolKey] != tc.wantTool || stored[vendorKey] != tc.wantVendor {
				t.Fatalf("stored %s=%q %s=%q, want %q %q", toolKey, stored[toolKey], vendorKey, stored[vendorKey], tc.wantTool, tc.wantVendor)
			}

			_ = os.Unsetenv(toolKey)
			_ = os.Unsetenv(vendorKey)
			if err = db.LoadEnvFile(); err != nil {
				t.Fatalf("LoadEnvFile() error = %v", err)
			}
			reloaded, err := NewPluginRegistry(db)
			if err != nil {
				t.Fatalf("NewPluginRegistry() error = %v", err)
			}
			if got := reloaded.Perplexity.ApiKey.Value; got != tc.wantTool {
				t.Fatalf("reloaded tool key = %q, want %q", got, tc.wantTool)
			}
			if got := os.Getenv(vendorKey); got != tc.wantVendor {
				t.Fatalf("reloaded vendor key = %q, want %q", got, tc.wantVendor)
			}
		})
	}
}

func newInactiveVendorRegistry(t *testing.T, defaultVendor, defaultModel string, vendor *testVendor) *PluginRegistry {
	t.Helper()
	db := fsdb.NewDb(t.TempDir())
	all := ai.NewVendorsManager()
	all.AddVendors(vendor)
	defaults := &tools.Defaults{
		PluginBase:         &plugins.PluginBase{},
		Vendor:             &plugins.Setting{Value: defaultVendor},
		Model:              &plugins.SetupQuestion{Setting: &plugins.Setting{Value: defaultModel}},
		ModelContextLength: &plugins.SetupQuestion{Setting: &plugins.Setting{Value: "0"}},
	}
	return &PluginRegistry{
		Db:            db,
		VendorManager: ai.NewVendorsManager(),
		VendorsAll:    all,
		Defaults:      defaults,
	}
}

func TestConfigureReadsSearchAPIKey(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	for _, tc := range []struct {
		key    string
		plugin func(*PluginRegistry) plugins.Plugin
	}{
		{"TINYFISH_API_KEY", func(r *PluginRegistry) plugins.Plugin { return r.TinyFish }},
		{"PERPLEXITY_SEARCH_API_KEY", func(r *PluginRegistry) plugins.Plugin { return r.Perplexity }},
		{"SERPAPI_API_KEY", func(r *PluginRegistry) plugins.Plugin { return r.SerpApi }},
	} {
		t.Run(tc.key, func(t *testing.T) {
			t.Setenv(tc.key, "")
			registry, err := NewPluginRegistry(fsdb.NewDb(t.TempDir()))
			require.NoError(t, err)
			plugin := tc.plugin(registry)
			require.False(t, plugin.IsConfigured())
			t.Setenv(tc.key, "k")
			require.NoError(t, registry.Configure())
			require.True(t, plugin.IsConfigured())
		})
	}
}

func setSetupInput(t *testing.T, input string) {
	t.Helper()
	stdin := os.Stdin
	r, w, err := os.Pipe()
	require.NoError(t, err)
	t.Cleanup(func() {
		os.Stdin = stdin
		require.NoError(t, r.Close())
	})
	_, err = w.WriteString(input)
	closeErr := w.Close()
	require.NoError(t, err)
	require.NoError(t, closeErr)
	os.Stdin = r
}

func TestInteractivePerplexitySearchSetup(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("PERPLEXITY_SEARCH_API_KEY", "")
	t.Setenv("PERPLEXITY_API_KEY", "chat-key")
	db := fsdb.NewDb(t.TempDir())
	registry, err := NewPluginRegistry(db)
	require.NoError(t, err)

	setSetupInput(t, "\n")
	var setupErr error
	menu := captureStdout(t, func() { setupErr = registry.runInteractiveSetup() })
	require.NoError(t, setupErr)
	label := regexp.QuoteMeta(registry.Perplexity.GetSetupDescription())
	choice := regexp.MustCompile(`\[(\d+)\]\s+` + label).FindSubmatch(menu)
	require.Len(t, choice, 2)
	setSetupInput(t, string(choice[1])+"\nsearch-key\n\n")
	require.NoError(t, registry.runInteractiveSetup())
	require.NoError(t, os.Unsetenv("PERPLEXITY_SEARCH_API_KEY"))
	require.NoError(t, os.Unsetenv("PERPLEXITY_API_KEY"))
	require.NoError(t, db.LoadEnvFile())
	reloaded, err := NewPluginRegistry(db)
	require.NoError(t, err)
	require.Equal(t, "search-key", reloaded.Perplexity.ApiKey.Value)
	require.Equal(t, "chat-key", os.Getenv("PERPLEXITY_API_KEY"))
}

func TestInteractiveSerpApiSetup(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("SERPAPI_API_KEY", "")
	db := fsdb.NewDb(t.TempDir())
	registry, err := NewPluginRegistry(db)
	require.NoError(t, err)

	setSetupInput(t, "\n")
	var setupErr error
	menu := captureStdout(t, func() { setupErr = registry.runInteractiveSetup() })
	require.NoError(t, setupErr)
	label := regexp.QuoteMeta(registry.SerpApi.GetSetupDescription())
	choice := regexp.MustCompile(`\[(\d+)\]\s+` + label).FindSubmatch(menu)
	require.Len(t, choice, 2)
	setSetupInput(t, string(choice[1])+"\nserp-key\n\n")
	require.NoError(t, registry.runInteractiveSetup())
	require.NoError(t, os.Unsetenv("SERPAPI_API_KEY"))
	require.NoError(t, db.LoadEnvFile())
	reloaded, err := NewPluginRegistry(db)
	require.NoError(t, err)
	require.Equal(t, "serp-key", reloaded.SerpApi.ApiKey.Value)
}

func TestInteractiveSuprsonicSetup(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("PATH", t.TempDir()) // Without yt-dlp, only Suprsonic can answer.
	t.Setenv("TAPLINE_API_KEY", "")
	t.Setenv("TRANSCRIPTFETCH_API_KEY", "")
	t.Setenv("SUPRSONIC_API_KEY", "")
	db := fsdb.NewDb(t.TempDir())
	registry, err := NewPluginRegistry(db)
	require.NoError(t, err)

	setSetupInput(t, "\n")
	var setupErr error
	menu := captureStdout(t, func() { setupErr = registry.runInteractiveSetup() })
	require.NoError(t, setupErr)
	label := regexp.QuoteMeta(registry.Suprsonic.GetSetupDescription())
	choice := regexp.MustCompile(`\[(\d+)\]\s+` + label).FindSubmatch(menu)
	require.Len(t, choice, 2)
	setSetupInput(t, string(choice[1])+"\nsecret\n\n")
	require.NoError(t, registry.runInteractiveSetup())
	require.NoError(t, os.Unsetenv("SUPRSONIC_API_KEY"))
	require.NoError(t, db.LoadEnvFile())
	reloaded, err := NewPluginRegistry(db)
	require.NoError(t, err)
	require.NoError(t, reloaded.Configure())

	var authorization string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authorization = r.Header.Get("Authorization")
		_, _ = w.Write([]byte(`{"success":true,"data":{"captions":{"language":"en","lines":[{"start":1,"end":2,"text":"hello"}]}}}`))
	}))
	t.Cleanup(server.Close)
	reloaded.Suprsonic.BaseURL = server.URL
	got, err := reloaded.YouTube.GrabTranscript("dQw4w9WgXcQ", "en")
	require.NoError(t, err)
	require.Equal(t, "hello", got)
	require.Equal(t, "Bearer secret", authorization)
}

func TestInteractiveGetYouTubeTranscriptSetup(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("PATH", t.TempDir()) // Without yt-dlp, only GetYouTubeTranscript can answer.
	t.Setenv("TAPLINE_API_KEY", "")
	t.Setenv("TRANSCRIPTFETCH_API_KEY", "")
	t.Setenv("SUPRSONIC_API_KEY", "")
	t.Setenv("GETYOUTUBETRANSCRIPT_API_KEY", "")
	db := fsdb.NewDb(t.TempDir())
	registry, err := NewPluginRegistry(db)
	require.NoError(t, err)

	setSetupInput(t, "\n")
	var setupErr error
	menu := captureStdout(t, func() { setupErr = registry.runInteractiveSetup() })
	require.NoError(t, setupErr)
	label := regexp.QuoteMeta(registry.GetYouTubeTranscript.GetSetupDescription())
	choice := regexp.MustCompile(`\[(\d+)\]\s+` + label).FindSubmatch(menu)
	require.Len(t, choice, 2)
	setSetupInput(t, string(choice[1])+"\nsecret\n\n")
	require.NoError(t, registry.runInteractiveSetup())
	require.NoError(t, os.Unsetenv("GETYOUTUBETRANSCRIPT_API_KEY"))
	require.NoError(t, db.LoadEnvFile())
	reloaded, err := NewPluginRegistry(db)
	require.NoError(t, err)
	require.NoError(t, reloaded.Configure())

	var authorization string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authorization = r.Header.Get("Authorization")
		_, _ = w.Write([]byte(`{"success":true,"data":{"language_code":"en","segments":[{"start":1,"duration":1,"text":"hello"}]}}`))
	}))
	t.Cleanup(server.Close)
	reloaded.GetYouTubeTranscript.BaseURL = server.URL
	got, err := reloaded.YouTube.GrabTranscript("dQw4w9WgXcQ", "en")
	require.NoError(t, err)
	require.Equal(t, "hello", got)
	require.Equal(t, "Bearer secret", authorization)
}

func TestConfigureReadsExaAndOlostepAPIKeys(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("EXA_API_KEY", "")
	t.Setenv("OLOSTEP_API_KEY", "")
	registry, err := NewPluginRegistry(fsdb.NewDb(t.TempDir()))
	require.NoError(t, err)
	require.False(t, registry.Exa.IsConfigured())
	require.False(t, registry.Olostep.IsConfigured())

	t.Setenv("EXA_API_KEY", "k")
	t.Setenv("OLOSTEP_API_KEY", "k")
	require.NoError(t, registry.Configure())
	require.True(t, registry.Exa.IsConfigured())
	require.True(t, registry.Olostep.IsConfigured())
}
