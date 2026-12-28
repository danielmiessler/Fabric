package cli

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/danielmiessler/fabric/internal/chat"
	"github.com/danielmiessler/fabric/internal/core"
	"github.com/danielmiessler/fabric/internal/domain"
	debuglog "github.com/danielmiessler/fabric/internal/log"
	"github.com/danielmiessler/fabric/internal/plugins"
	"github.com/danielmiessler/fabric/internal/plugins/ai"
	"github.com/danielmiessler/fabric/internal/plugins/db/fsdb"
	"github.com/danielmiessler/fabric/internal/tools"
	langtool "github.com/danielmiessler/fabric/internal/tools/lang"
	"github.com/danielmiessler/fabric/internal/tui"
)

// tuiTestVendor streams a fixed reply and records the request.
type tuiTestVendor struct {
	name     string
	models   []string
	chunks   []string
	err      error // returned by SendStream when set
	listErr  error // returned by ListModels when set
	gotModel string
	gotTemp  float64
	gotMsgs  []*chat.ChatCompletionMessage
	calls    int
}

func (v *tuiTestVendor) GetName() string                              { return v.name }
func (v *tuiTestVendor) GetSetupDescription() string                  { return v.name }
func (v *tuiTestVendor) IsConfigured() bool                           { return true }
func (v *tuiTestVendor) Configure() error                             { return nil }
func (v *tuiTestVendor) Setup() error                                 { return nil }
func (v *tuiTestVendor) SetupFillEnvFileContent(*bytes.Buffer)        {}
func (v *tuiTestVendor) ListModels(context.Context) ([]string, error) { return v.models, v.listErr }
func (v *tuiTestVendor) NeedsRawMode(string) bool                     { return false }

func (v *tuiTestVendor) SendStream(_ context.Context, msgs []*chat.ChatCompletionMessage, opts *domain.ChatOptions, ch chan domain.StreamUpdate) error {
	defer close(ch)
	v.calls++
	v.gotModel = opts.Model
	v.gotTemp = opts.Temperature
	v.gotMsgs = msgs
	if v.err != nil {
		return v.err
	}
	for _, c := range v.chunks {
		ch <- domain.StreamUpdate{Type: domain.StreamTypeContent, Content: c}
	}
	ch <- domain.StreamUpdate{Type: domain.StreamTypeUsage, Usage: &domain.UsageMetadata{TotalTokens: 1}}
	return nil
}

func (v *tuiTestVendor) Send(_ context.Context, _ []*chat.ChatCompletionMessage, opts *domain.ChatOptions) (string, error) {
	v.calls++
	v.gotModel = opts.Model
	return strings.Join(v.chunks, ""), nil
}

// newTUITestRegistry returns a registry with the vendors. The first one is the default.
func newTUITestRegistry(t *testing.T, vendors ...*tuiTestVendor) *core.PluginRegistry {
	t.Helper()
	db := fsdb.NewDb(t.TempDir())
	must(t, os.WriteFile(db.EnvFilePath, nil, 0o644))
	must(t, db.Configure())
	for _, name := range []string{"summarize", "extract_wisdom"} {
		dir := filepath.Join(db.Patterns.Dir, name)
		must(t, os.MkdirAll(dir, 0o755))
		must(t, os.WriteFile(filepath.Join(dir, db.Patterns.SystemPatternFile), []byte("PATTERN "+name), 0o644))
	}

	vm := ai.NewVendorsManager()
	for _, v := range vendors {
		vm.AddVendors(v)
	}
	vendor := vendors[0]
	return &core.PluginRegistry{
		Db:            db,
		VendorManager: vm,
		Language:      langtool.NewLanguage(),
		Defaults: &tools.Defaults{
			PluginBase:         &plugins.PluginBase{},
			Vendor:             &plugins.Setting{Value: vendor.name},
			Model:              &plugins.SetupQuestion{Setting: &plugins.Setting{Value: vendor.models[0]}},
			ModelContextLength: &plugins.SetupQuestion{Setting: &plugins.Setting{Value: "0"}},
		},
	}
}

func TestHandleTUINotSet(t *testing.T) {
	handled, err := handleTUI(&Flags{}, nil, "")
	if handled || err != nil {
		t.Fatalf("got handled=%v err=%v, want false, nil", handled, err)
	}
}

func TestHandleTUI(t *testing.T) {
	vendor := &tuiTestVendor{
		name:   "TestVendor",
		models: []string{"model-a", "model-b"},
		// The second chunk ends in the middle of an escape sequence.
		chunks: []string{"Hello \x1b[3", "1mworld\x1b[0m\r\n", "\x1b]52;c;ZXZpbA==\x07done"},
	}
	registry := newTUITestRegistry(t, vendor)

	var cfg tui.Config
	oldRun := runTUI
	runTUI = func(c tui.Config) error {
		cfg = c
		return nil
	}
	t.Cleanup(func() { runTUI = oldRun })

	handled, err := handleTUI(&Flags{TUI: true, Pattern: "summarize", Message: "piped text"}, registry, "tool text")
	if !handled || err != nil {
		t.Fatalf("got handled=%v err=%v, want true, nil", handled, err)
	}

	if strings.Join(cfg.Patterns, ",") != "extract_wisdom,summarize" {
		t.Errorf("Patterns = %v", cfg.Patterns)
	}
	wantModels := []tui.ModelOption{{Vendor: "TestVendor", Model: "model-a"}, {Vendor: "TestVendor", Model: "model-b"}}
	if len(cfg.Models) != 2 || cfg.Models[0] != wantModels[0] || cfg.Models[1] != wantModels[1] {
		t.Errorf("Models = %v, want %v", cfg.Models, wantModels)
	}
	if cfg.Pattern != "summarize" || cfg.Input != "piped text\ntool text" {
		t.Errorf("Pattern = %q, Input = %q", cfg.Pattern, cfg.Input)
	}
	// With no -m flag, the TUI does not choose a model. Fabric does, and the
	// cursor starts on the default model.
	if cfg.Model != (tui.ModelOption{}) {
		t.Errorf("Model = %v, want empty", cfg.Model)
	}
	if cfg.Default != wantModels[0] {
		t.Errorf("Default = %v, want %v", cfg.Default, wantModels[0])
	}

	var out strings.Builder
	updates := make(chan domain.StreamUpdate)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for u := range updates {
			if u.Type == domain.StreamTypeContent {
				out.WriteString(u.Content)
			}
		}
	}()
	printed := captureStdout(t, func() {
		err = cfg.Send(context.Background(), tui.Request{
			Vendor: "TestVendor", Model: "model-b", Pattern: "extract_wisdom", Input: "the input",
		}, updates)
	})
	close(updates)
	<-done
	must(t, err)

	// The TUI removes control sequences. Here the stream is raw.
	if got, want := out.String(), strings.Join(vendor.chunks, ""); got != want {
		t.Errorf("streamed output = %q, want %q", got, want)
	}
	if len(printed) != 0 {
		t.Errorf("Send printed to stdout: %q", printed)
	}
	if vendor.gotModel != "model-b" {
		t.Errorf("vendor got model %q, want model-b", vendor.gotModel)
	}
	var sent strings.Builder
	for _, m := range vendor.gotMsgs {
		sent.WriteString(m.Content)
	}
	// The flag text (-m and the tool text) must not reach the TUI request, and the typed input is sent once.
	if len(vendor.gotMsgs) == 0 || strings.Contains(sent.String(), "piped text") || strings.Contains(sent.String(), "tool text") || strings.Count(sent.String(), "the input") != 1 {
		t.Errorf("sent messages = %q", sent.String())
	}
	if !strings.Contains(sent.String(), "PATTERN extract_wisdom") || !strings.Contains(sent.String(), "the input") {
		t.Errorf("vendor messages do not contain the pattern and the input: %q", sent.String())
	}
}

func TestHandleTUIWithModelFlag(t *testing.T) {
	registry := newTUITestRegistry(t, &tuiTestVendor{name: "TestVendor", models: []string{"model-a", "model-b"}})
	var cfg tui.Config
	oldRun := runTUI
	runTUI = func(c tui.Config) error { cfg = c; return nil }
	t.Cleanup(func() { runTUI = oldRun })

	_, err := handleTUI(&Flags{TUI: true, Vendor: "TestVendor", Model: "model-b"}, registry, "")
	must(t, err)
	if cfg.Model != (tui.ModelOption{Vendor: "TestVendor", Model: "model-b"}) {
		t.Errorf("Model = %v", cfg.Model)
	}
}

func TestValidateTUIFlags(t *testing.T) {
	if err := validateTUIFlags(&Flags{TUI: true, Pattern: "summarize", YouTube: "https://youtu.be/x"}); err != nil {
		t.Errorf("valid flags: %v", err)
	}
	// Each refused flag must be named in the error.
	for _, tc := range []struct {
		name string
		f    *Flags
	}{
		{"--output", &Flags{TUI: true, Output: "out.md"}},
		{"--copy", &Flags{TUI: true, Copy: true}},
		{"--notification", &Flags{TUI: true, Notification: true}},
		{"--workflow", &Flags{TUI: true, Workflow: "w"}},
		{"--print-prompt", &Flags{TUI: true, PrintPrompt: true}},
		{"--image-file", &Flags{TUI: true, ImageFile: "out.png"}},
		{"--suppress-think", &Flags{TUI: true, SuppressThink: true}},
		{"--extract", &Flags{TUI: true, Extract: true}},
		{"--extract-last", &Flags{TUI: true, ExtractLast: true}},
		{"--show-metadata", &Flags{TUI: true, ShowMetadata: true}},
		{"--output-session", &Flags{TUI: true, OutputSession: true}},
		{"--notification-command", &Flags{TUI: true, NotificationCommand: "notify"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := validateTUIFlags(tc.f)
			if err == nil || !strings.Contains(err.Error(), tc.name) {
				t.Errorf("err = %v, want an error that names %s", err, tc.name)
			}
		})
	}
}

// With --tui, the tool text goes to the TUI input. The tools do not print it
// and exit, even with no pattern.
func TestTUIIsChatRequest(t *testing.T) {
	if !(&Flags{TUI: true}).IsChatRequest() {
		t.Error("--tui is not a chat request")
	}
}

// sendOnce runs one request through send and drains the stream like the TUI does.
func sendOnce(t *testing.T, send tui.SendFunc, req tui.Request) error {
	t.Helper()
	updates := make(chan domain.StreamUpdate)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for range updates {
		}
	}()
	err := send(context.Background(), req, updates)
	close(updates)
	<-done
	return err
}

// captureTUI replaces runTUI and returns the config that handleTUI passes to it.
func captureTUI(t *testing.T) *tui.Config {
	t.Helper()
	cfg := &tui.Config{}
	oldRun := runTUI
	runTUI = func(c tui.Config) error { *cfg = c; return nil }
	t.Cleanup(func() { runTUI = oldRun })
	return cfg
}

// Without -m, a -V vendor gets the request, and the default vendor gets none.
func TestTUIVendorWithoutModelUsesVendor(t *testing.T) {
	a := &tuiTestVendor{name: "VendorA", models: []string{"model-a"}, chunks: []string{"a"}}
	b := &tuiTestVendor{name: "VendorB", models: []string{"model-b"}, chunks: []string{"b"}}
	registry := newTUITestRegistry(t, a, b)
	cfg := captureTUI(t)

	if _, err := handleTUI(&Flags{TUI: true, Vendor: "VendorB"}, registry, ""); err != nil {
		t.Fatal(err)
	}
	if err := sendOnce(t, cfg.Send, tui.Request{ModelOption: cfg.Model, Pattern: "summarize", Input: "x"}); err != nil {
		t.Fatal(err)
	}
	if b.calls != 1 || a.calls != 0 {
		t.Errorf("calls: VendorB = %d, VendorA = %d, want 1 and 0", b.calls, a.calls)
	}
}

// A model set for the pattern in FABRIC_MODEL_<PATTERN> is used when the TUI has no model.
func TestTUIPatternModelVariable(t *testing.T) {
	a := &tuiTestVendor{name: "VendorA", models: []string{"model-a"}, chunks: []string{"a"}}
	b := &tuiTestVendor{name: "VendorB", models: []string{"model-b"}, chunks: []string{"b"}}
	registry := newTUITestRegistry(t, a, b)
	t.Setenv("FABRIC_MODEL_SUMMARIZE", "VendorB|model-b")
	cfg := captureTUI(t)

	if _, err := handleTUI(&Flags{TUI: true}, registry, ""); err != nil {
		t.Fatal(err)
	}
	if err := sendOnce(t, cfg.Send, tui.Request{ModelOption: cfg.Model, Pattern: "summarize", Input: "x"}); err != nil {
		t.Fatal(err)
	}
	if b.calls != 1 || a.calls != 0 {
		t.Errorf("calls: VendorB = %d, VendorA = %d, want 1 and 0", b.calls, a.calls)
	}
}

// With -m and no -V, a model that two vendors offer is refused, and the error names them.
func TestTUIRefusesAmbiguousModel(t *testing.T) {
	a := &tuiTestVendor{name: "VendorA", models: []string{"same"}}
	b := &tuiTestVendor{name: "VendorB", models: []string{"same"}}
	registry := newTUITestRegistry(t, a, b)
	captureTUI(t)

	handled, err := handleTUI(&Flags{TUI: true, Model: "same"}, registry, "")
	if !handled || err == nil {
		t.Fatalf("handled=%v err=%v, want an error", handled, err)
	}
	if !strings.Contains(err.Error(), "VendorA") || !strings.Contains(err.Error(), "VendorB") {
		t.Errorf("error %q does not name both vendors", err)
	}
}

// A pattern folder whose name looks like a path is not listed as a pattern.
func TestTUIPatternListSkipsPathNames(t *testing.T) {
	registry := newTUITestRegistry(t, &tuiTestVendor{name: "TestVendor", models: []string{"model-a"}})
	dir := filepath.Join(registry.Db.Patterns.Dir, ".env")
	must(t, os.MkdirAll(dir, 0o755))
	must(t, os.WriteFile(filepath.Join(dir, registry.Db.Patterns.SystemPatternFile), []byte("secret"), 0o644))
	cfg := captureTUI(t)

	if _, err := handleTUI(&Flags{TUI: true}, registry, ""); err != nil {
		t.Fatal(err)
	}
	if strings.Join(cfg.Patterns, ",") != "extract_wisdom,summarize" {
		t.Errorf("Patterns = %v", cfg.Patterns)
	}
}

// create_coding_feature would write files, so the TUI refuses it before any model call.
func TestTUIRefusesPatternThatWritesFiles(t *testing.T) {
	vendor := &tuiTestVendor{name: "TestVendor", models: []string{"model-a"}}
	registry := newTUITestRegistry(t, vendor)
	req := tui.Request{Vendor: "TestVendor", Model: "model-a", Pattern: "create_coding_feature", Input: "x"}
	if err := sendOnce(t, func(ctx context.Context, r tui.Request, u chan<- domain.StreamUpdate) error {
		return sendTUIRequest(ctx, Flags{}, registry, r, u)
	}, req); err == nil {
		t.Fatal("no error for create_coding_feature")
	}
	if vendor.calls != 0 {
		t.Errorf("vendor calls = %d, want 0", vendor.calls)
	}
}

// A TTS model needs an audio output file, which the TUI does not write.
func TestTUIRefusesTTSModel(t *testing.T) {
	vendor := &tuiTestVendor{name: "TestVendor", models: []string{"gpt-4o-mini-tts"}}
	registry := newTUITestRegistry(t, vendor)
	req := tui.Request{Vendor: "TestVendor", Model: "gpt-4o-mini-tts", Pattern: "summarize", Input: "x"}
	if err := sendOnce(t, func(ctx context.Context, r tui.Request, u chan<- domain.StreamUpdate) error {
		return sendTUIRequest(ctx, Flags{}, registry, r, u)
	}, req); err == nil {
		t.Fatal("no error for a TTS model")
	}
	if vendor.calls != 0 {
		t.Errorf("vendor calls = %d, want 0", vendor.calls)
	}
}

// A vendor error reaches the caller, so the TUI can show it.
func TestTUIVendorErrorReachesUser(t *testing.T) {
	vendor := &tuiTestVendor{name: "TestVendor", models: []string{"model-a"}, err: errors.New("no API key")}
	registry := newTUITestRegistry(t, vendor)
	req := tui.Request{Vendor: "TestVendor", Model: "model-a", Pattern: "summarize", Input: "x"}
	err := sendOnce(t, func(ctx context.Context, r tui.Request, u chan<- domain.StreamUpdate) error {
		return sendTUIRequest(ctx, Flags{}, registry, r, u)
	}, req)
	if err == nil || !strings.Contains(err.Error(), "no API key") {
		t.Errorf("err = %v, want the vendor error", err)
	}
}

// A vendor that fails to list models becomes a TUI notice. The other vendors
// still fill the list. The readability error is a notice too.
func TestTUIVendorFailureIsNotice(t *testing.T) {
	a := &tuiTestVendor{name: "VendorA", models: []string{"model-a"}}
	b := &tuiTestVendor{name: "VendorB", listErr: errors.New("no network")}
	registry := newTUITestRegistry(t, a, b)
	cfg := captureTUI(t)

	if _, err := handleTUI(&Flags{TUI: true}, registry, "", "readability failed"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(cfg.Notice, "VendorB no network") {
		t.Errorf("notice = %q, want the VendorB failure", cfg.Notice)
	}
	if !strings.Contains(cfg.Notice, "readability failed") {
		t.Errorf("notice = %q, want the readability notice", cfg.Notice)
	}
	if len(cfg.Models) != 1 || cfg.Models[0].Model != "model-a" {
		t.Errorf("models = %v, want only VendorA's model", cfg.Models)
	}
}

// The TUI needs a terminal on stdin and stdout. A pipe is not one.
func TestCheckTUITerminalRefusesPipes(t *testing.T) {
	r, w, err := os.Pipe()
	must(t, err)
	defer r.Close()
	defer w.Close()
	if err := checkTUITerminal(r, w); err == nil {
		t.Error("checkTUITerminal accepted pipes")
	}
}

// An unknown -p value is a notice. The TUI still starts.
func TestTUIUnknownPatternIsNotice(t *testing.T) {
	registry := newTUITestRegistry(t, &tuiTestVendor{name: "TestVendor", models: []string{"model-a"}})
	cfg := captureTUI(t)

	if _, err := handleTUI(&Flags{TUI: true, Pattern: "no_such_pattern"}, registry, ""); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(cfg.Notice, "no_such_pattern") {
		t.Errorf("notice = %q, want the unknown pattern", cfg.Notice)
	}
}

// The model list uses the same case-insensitive order as the CLI listing.
func TestTUIModelOptionsSortsCaseInsensitive(t *testing.T) {
	models := ai.NewVendorsModels()
	models.AddGroupItems("beta", "a-model")
	models.AddGroupItems("Alpha", "Zeta", "alpha-model")
	got := tuiModelOptions(models)
	want := []tui.ModelOption{
		{Vendor: "Alpha", Model: "alpha-model"},
		{Vendor: "Alpha", Model: "Zeta"},
		{Vendor: "beta", Model: "a-model"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("order = %v, want %v", got, want)
	}
}

// While the TUI runs, debug lines go to a private file, not to stderr.
func TestRedirectDebugLogWritesPrivateFile(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	debuglog.SetLevel(debuglog.Basic)
	t.Cleanup(func() { debuglog.SetLevel(debuglog.Off) })

	restore, path, err := redirectDebugLog()
	must(t, err)
	debuglog.Debug(debuglog.Basic, "marker line\n")
	restore()

	data, err := os.ReadFile(path)
	must(t, err)
	if !strings.Contains(string(data), "marker line") {
		t.Errorf("debug file = %q, want the marker", data)
	}
	info, err := os.Stat(path)
	must(t, err)
	if info.Mode().Perm() != 0o600 {
		t.Errorf("debug file mode = %v, want 0600", info.Mode().Perm())
	}
}

// With debug off there is no file, and restore does nothing.
func TestRedirectDebugLogOffWritesNothing(t *testing.T) {
	debuglog.SetLevel(debuglog.Off)
	restore, path, err := redirectDebugLog()
	must(t, err)
	restore()
	if path != "" {
		t.Errorf("path = %q, want none", path)
	}
}

// TG16: --temperature reaches the vendor through the TUI.
func TestTUIPassesTemperatureToVendor(t *testing.T) {
	vendor := &tuiTestVendor{name: "TestVendor", models: []string{"model-a"}, chunks: []string{"ok"}}
	registry := newTUITestRegistry(t, vendor)
	cfg := captureTUI(t)

	if _, err := handleTUI(&Flags{TUI: true, Temperature: 0.3}, registry, ""); err != nil {
		t.Fatal(err)
	}
	if err := sendOnce(t, cfg.Send, tui.Request{ModelOption: cfg.Model, Pattern: "summarize", Input: "x"}); err != nil {
		t.Fatal(err)
	}
	if vendor.gotTemp != 0.3 {
		t.Errorf("vendor temperature = %v, want 0.3", vendor.gotTemp)
	}
}

// M4: a canceled TUI run ends its URL attachment request, and the vendor is not called.
func TestTUIAttachmentFollowsCancel(t *testing.T) {
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		<-release
	}))
	defer server.Close()
	defer close(release)

	vendor := &tuiTestVendor{name: "TestVendor", models: []string{"model-a"}}
	registry := newTUITestRegistry(t, vendor)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	time.AfterFunc(100*time.Millisecond, cancel)

	req := tui.Request{Vendor: "TestVendor", Model: "model-a", Pattern: "summarize", Input: "x"}
	done := make(chan error, 1)
	go func() {
		done <- sendTUIRequest(ctx, Flags{Attachments: []string{server.URL + "/file.png"}}, registry, req, make(chan domain.StreamUpdate, 64))
	}()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Errorf("err = %v, want context.Canceled", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("canceled TUI run kept the attachment request")
	}
	if vendor.calls != 0 {
		t.Errorf("vendor calls = %d, want 0", vendor.calls)
	}
}

// If the TUI panics, the debug output goes back to stderr, so later debug lines
// do not go to the TUI log file.
func TestHandleTUIRestoresDebugLogOnPanic(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("TMPDIR", dir)
	debuglog.SetLevel(debuglog.Basic)
	t.Cleanup(func() { debuglog.SetLevel(debuglog.Off) })
	registry := newTUITestRegistry(t, &tuiTestVendor{name: "TestVendor", models: []string{"model-a"}})

	oldRun := runTUI
	t.Cleanup(func() { runTUI = oldRun })
	runTUI = func(tui.Config) error { panic("tui failed") }
	func() {
		defer func() { _ = recover() }()
		_, _ = handleTUI(&Flags{TUI: true}, registry, "")
	}()

	logs, err := filepath.Glob(filepath.Join(dir, "fabric-tui-debug-*.log"))
	must(t, err)
	if len(logs) != 1 {
		t.Fatalf("debug files = %v, want one", logs)
	}
	debuglog.Debug(debuglog.Basic, "after panic marker\n")
	data, err := os.ReadFile(logs[0])
	must(t, err)
	if strings.Contains(string(data), "after panic marker") {
		t.Error("debug output still goes to the TUI log file after a panic")
	}
}
