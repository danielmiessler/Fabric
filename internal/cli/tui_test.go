package cli

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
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

// tuiTestVendor streams a fixed reply and records the last request.
type tuiTestVendor struct {
	name    string
	models  []string
	chunks  []string
	err     error // returned by SendStream when set
	listErr error // returned by ListModels when set
	calls   int
	gotMsgs []*chat.ChatCompletionMessage
	gotTemp float64 // the temperature of the last stream request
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
	v.gotMsgs = msgs
	v.gotTemp = opts.Temperature
	if v.err != nil {
		return v.err
	}
	for _, c := range v.chunks {
		ch <- domain.StreamUpdate{Type: domain.StreamTypeContent, Content: c}
	}
	return nil
}

func (v *tuiTestVendor) Send(_ context.Context, msgs []*chat.ChatCompletionMessage, _ *domain.ChatOptions) (string, error) {
	v.calls++
	v.gotMsgs = msgs
	return strings.Join(v.chunks, ""), v.err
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

// captureTUI replaces runTUI and returns the config that handleTUI passes to it.
func captureTUI(t *testing.T) *tui.Config {
	t.Helper()
	cfg := &tui.Config{}
	oldRun := runTUI
	runTUI = func(c tui.Config) error { *cfg = c; return nil }
	t.Cleanup(func() { runTUI = oldRun })
	return cfg
}

// sendOnce runs one request through send and drains its stream, as the TUI does.
func sendOnce(t *testing.T, send tui.SendFunc, req tui.Request) error {
	t.Helper()
	updates := make(chan domain.StreamUpdate)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for range updates {
		}
	}()
	_, err := send(context.Background(), req, updates)
	close(updates)
	<-done
	return err
}

// tuiSend returns the send function of a TUI run with flags.
func tuiSend(registry *core.PluginRegistry, flags Flags) tui.SendFunc {
	return func(ctx context.Context, req tui.Request, updates chan<- domain.StreamUpdate) (tui.ModelOption, error) {
		return sendTUIRequest(ctx, flags, registry, req, updates)
	}
}

// stubTUI replaces the terminal check and the TUI runner, and returns the configs that the TUI received.
func stubTUI(t *testing.T) *[]tui.Config {
	t.Helper()
	setupHome(t)
	// The CLI discovers models before it calls runTUI.
	stubHTTPDefaultTransport(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/models" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"object":"list","data":[{"id":"gpt-4o","object":"model"}]}`))
	})
	oldCheck := tuiTerminalCheck
	tuiTerminalCheck = func() error { return nil }
	t.Cleanup(func() { tuiTerminalCheck = oldCheck })
	var got []tui.Config
	oldRun := runTUI
	runTUI = func(c tui.Config) error { got = append(got, c); return nil }
	t.Cleanup(func() { runTUI = oldRun })
	return &got
}

// The command line starts the TUI with its pattern and input.
func TestCliStartsTUI(t *testing.T) {
	got := stubTUI(t)
	must(t, runCli(t, "--tui", "-p", "summarize", "hello"))
	if len(*got) != 1 {
		t.Fatalf("the TUI started %d times, want 1", len(*got))
	}
	c := (*got)[0]
	if c.Pattern != "summarize" || strings.TrimSpace(c.Input) != "hello" {
		t.Errorf("pattern = %q, input = %q", c.Pattern, c.Input)
	}
	if !slices.Contains(c.Models, tui.ModelOption{Vendor: "OpenAI", Model: "gpt-4o"}) {
		t.Errorf("models = %v, want OpenAI gpt-4o", c.Models)
	}
}

// A run goes to the vendor of -V when -m is not set.
func TestTUIVendorFlagRoutesRun(t *testing.T) {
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

// The model from FABRIC_MODEL_<PATTERN> routes a run when the TUI has no model.
func TestTUIPatternModelRoutesRun(t *testing.T) {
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

// With -m and no -V, a model that two vendors offer is refused, and the error names both.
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

// The typed input and the text of the tools reach the request once each.
func TestTUIRequestSendsInputOnce(t *testing.T) {
	vendor := &tuiTestVendor{name: "TestVendor", models: []string{"model-a"}, chunks: []string{"ok"}}
	registry := newTUITestRegistry(t, vendor)
	cfg := captureTUI(t)

	if _, err := handleTUI(&Flags{TUI: true, Pattern: "summarize", Message: "piped text"}, registry, "tool text"); err != nil {
		t.Fatal(err)
	}
	if cfg.Input != "piped text\ntool text" {
		t.Fatalf("input = %q", cfg.Input)
	}
	if err := sendOnce(t, cfg.Send, tui.Request{ModelOption: cfg.Model, Pattern: "summarize", Input: cfg.Input}); err != nil {
		t.Fatal(err)
	}
	var sent strings.Builder
	for _, m := range vendor.gotMsgs {
		sent.WriteString(m.Content)
	}
	if n := strings.Count(sent.String(), cfg.Input); n != 1 || !strings.Contains(sent.String(), "PATTERN summarize") {
		t.Errorf("input sent %d times, want once, with the pattern: %q", n, sent.String())
	}
}

// Each run keeps the history of its session, so the next run sends it again.
func TestTUISessionKeepsHistory(t *testing.T) {
	vendor := &tuiTestVendor{name: "TestVendor", models: []string{"model-a"}, chunks: []string{"reply"}}
	registry := newTUITestRegistry(t, vendor)
	send := tuiSend(registry, Flags{Session: "s1"})
	req := tui.Request{Pattern: "summarize"}
	req.Vendor, req.Model = "TestVendor", "model-a"

	req.Input = "first"
	must(t, sendOnce(t, send, req))
	req.Input = "second"
	must(t, sendOnce(t, send, req))

	var sent strings.Builder
	for _, m := range vendor.gotMsgs {
		sent.WriteString(m.Content + "\n")
	}
	if !strings.Contains(sent.String(), "first") || !strings.Contains(sent.String(), "reply") {
		t.Errorf("second run lost the first exchange: %q", sent.String())
	}
}

// create_coding_feature would write files, and an audio model needs an output file.
// The TUI refuses both before any vendor call.
func TestTUIRefusesWritesAndAudio(t *testing.T) {
	for _, req := range []tui.Request{
		{Pattern: "create_coding_feature", Input: "x"},
		{Model: "gpt-4o-mini-tts", Pattern: "summarize", Input: "x"},
	} {
		vendor := &tuiTestVendor{name: "TestVendor", models: []string{"model-a"}}
		registry := newTUITestRegistry(t, vendor)
		req.Vendor = "TestVendor"
		if err := sendOnce(t, tuiSend(registry, Flags{}), req); err == nil {
			t.Errorf("request %+v: no error", req)
		}
		if vendor.calls != 0 {
			t.Errorf("request %+v: vendor called %d times", req, vendor.calls)
		}
	}
}

// Start-up notices reach the screen without a blank first line. An unknown
// pattern starts with none selected. A failing vendor leaves the others in the list.
func TestTUIStartupNotices(t *testing.T) {
	a := &tuiTestVendor{name: "VendorA", models: []string{"model-a"}}
	b := &tuiTestVendor{name: "VendorB", listErr: errors.New("no network")}
	registry := newTUITestRegistry(t, a, b)
	cfg := captureTUI(t)

	if _, err := handleTUI(&Flags{TUI: true, Pattern: "no_such_pattern"}, registry, "", ""); err != nil {
		t.Fatal(err)
	}
	if strings.HasPrefix(cfg.Notice, "\n") || !strings.Contains(cfg.Notice, "no_such_pattern") || !strings.Contains(cfg.Notice, "VendorB no network") {
		t.Errorf("notice = %q", cfg.Notice)
	}
	if cfg.Pattern != "" {
		t.Errorf("pattern = %q, want none", cfg.Pattern)
	}
	if len(cfg.Models) != 1 || cfg.Models[0].Model != "model-a" {
		t.Errorf("models = %v, want only VendorA's model", cfg.Models)
	}

	// A path is read as a file, so it is kept and not checked against the list.
	if _, err := handleTUI(&Flags{TUI: true, Pattern: "./my.md"}, registry, ""); err != nil {
		t.Fatal(err)
	}
	if cfg.Pattern != "./my.md" {
		t.Errorf("pattern = %q, want ./my.md", cfg.Pattern)
	}
}

// The TUI needs a terminal for its screen and keys. Piped stdin is allowed when
// a controlling terminal gives the keys. Redirected stdout never is.
func TestCheckTUITerminal(t *testing.T) {
	devNull := func() *os.File {
		f, err := os.Open(os.DevNull)
		must(t, err)
		t.Cleanup(func() { f.Close() })
		return f
	}
	pipe := func() *os.File {
		r, w, err := os.Pipe()
		must(t, err)
		t.Cleanup(func() { r.Close(); w.Close() })
		return r
	}
	noTTY := func() (*os.File, *os.File, error) { return nil, nil, errors.New("no controlling terminal") }
	withTTY := func() (*os.File, *os.File, error) { return devNull(), devNull(), nil }

	for _, tc := range []struct {
		name          string
		ttyIn, ttyOut bool
		openTTY       func() (*os.File, *os.File, error)
		wantErr       bool
	}{
		{"terminal on both", true, true, noTTY, false},
		{"redirected stdout", true, false, withTTY, true},
		{"piped stdin with a controlling terminal", false, true, withTTY, false},
		{"piped stdin without a controlling terminal", false, true, noTTY, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// The test process has no terminal, so the tty flags stand in for one.
			stdin, stdout := pipe(), pipe()
			if tc.ttyIn {
				stdin = devNull()
			}
			if tc.ttyOut {
				stdout = devNull()
			}
			oldIsTerminal, oldOpenTTY := isTerminal, openTTY
			isTerminal = func(f *os.File) bool { return (f == stdin && tc.ttyIn) || (f == stdout && tc.ttyOut) }
			openTTY = tc.openTTY
			t.Cleanup(func() { isTerminal, openTTY = oldIsTerminal, oldOpenTTY })
			if err := checkTUITerminal(stdin, stdout); (err != nil) != tc.wantErr {
				t.Errorf("err = %v, want error %v", err, tc.wantErr)
			}
		})
	}
}

// /dev/null is a character device, but it is not a terminal. The TUI would draw
// on it and read no keys.
func TestIsTerminalRejectsDevNull(t *testing.T) {
	f, err := os.Open(os.DevNull)
	must(t, err)
	defer f.Close()
	if isTerminal(f) {
		t.Error("/dev/null counts as a terminal")
	}
}

// Flags that write the reply elsewhere are refused, because the TUI keeps it on screen.
func TestTUIRefusesOutputFlags(t *testing.T) {
	for _, tc := range []struct {
		name string
		f    *Flags
	}{
		{"--output", &Flags{Output: "out.md"}},
		{"--copy", &Flags{Copy: true}},
		{"--notification-command", &Flags{NotificationCommand: "notify"}},
		{"--extract", &Flags{Extract: true}},
		{"--output-session", &Flags{OutputSession: true}},
	} {
		tc.f.TUI = true
		if err := validateTUIFlags(tc.f); err == nil || !strings.Contains(err.Error(), tc.name) {
			t.Errorf("%s: err = %v, want an error that names it", tc.name, err)
		}
	}
}

// A pattern folder whose name looks like a path is not a pattern, so its file is never read as one.
func TestTUIIgnoresPatternFolderNamedAsPath(t *testing.T) {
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

// --debug writes to a file that only the owner can read, and stderr is restored.
func TestRedirectDebugLogWritesPrivateFile(t *testing.T) {
	debuglog.SetLevel(debuglog.Basic)
	t.Cleanup(func() { debuglog.SetLevel(debuglog.Off) })

	restore, path, err := redirectDebugLog()
	must(t, err)
	t.Cleanup(func() { os.Remove(path) })
	debuglog.Debug(debuglog.Basic, "secret line\n")
	restore()

	data, err := os.ReadFile(path)
	must(t, err)
	if !strings.Contains(string(data), "secret line") {
		t.Errorf("debug file = %q", data)
	}
	if info, err := os.Stat(path); err == nil && runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Errorf("debug file mode = %v, want 0600", info.Mode().Perm())
	}
}

// The command line refuses a flag that the TUI cannot honor, and refuses to
// start without a terminal. The TUI does not start in either case.
func TestCliValidatesTUIBeforeStart(t *testing.T) {
	got := stubTUI(t)
	err := runCli(t, "--tui", "-o", filepath.Join(t.TempDir(), "out.md"), "hi")
	if err == nil || !strings.Contains(err.Error(), "--output") {
		t.Errorf("err = %v, want an error that names --output", err)
	}
	tuiTerminalCheck = func() error { return errors.New("no terminal") }
	if err := runCli(t, "--tui", "hi"); err == nil {
		t.Error("the TUI started without a terminal")
	}
	if len(*got) != 0 {
		t.Errorf("the TUI started %d times, want 0", len(*got))
	}
}

// A session, an attachment or a context on the command line starts the TUI
// without input. Without one of them, the TUI needs input from the user.
func TestTUIExtraStartsWithoutInput(t *testing.T) {
	got := stubTUI(t)
	must(t, runCli(t, "--tui", "--session", "s1"))
	must(t, runCli(t, "--tui"))
	if len(*got) != 2 || !(*got)[0].Extra || (*got)[1].Extra {
		t.Errorf("Extra = %v, want true for the session run and false for the bare run", *got)
	}
}

// A TUI run prints nothing. The vendor failure, the new-session notice and the
// reply stay off the screen, and they show in the TUI instead.
func TestTUIRunIsQuiet(t *testing.T) {
	failing := &tuiTestVendor{name: "VendorA", listErr: errors.New("no network")}
	healthy := &tuiTestVendor{name: "VendorB", models: []string{"model-b"}, chunks: []string{"reply"}}
	registry := newTUITestRegistry(t, healthy, failing)
	cfg := captureTUI(t)

	out := captureStdout(t, func() {
		if _, err := handleTUI(&Flags{TUI: true, Session: "s1"}, registry, ""); err != nil {
			t.Fatal(err)
		}
		req := tui.Request{Vendor: "VendorB", Model: "model-b", Pattern: "summarize", Input: "x"}
		if err := sendOnce(t, cfg.Send, req); err != nil {
			t.Fatal(err)
		}
	})
	if len(out) != 0 {
		t.Errorf("the TUI printed %q", out)
	}
}

// With no model chosen, the run reports the default model it used, not an empty choice.
func TestTUIReportsDefaultModelUsed(t *testing.T) {
	vendor := &tuiTestVendor{name: "TestVendor", models: []string{"model-a"}, chunks: []string{"ok"}}
	registry := newTUITestRegistry(t, vendor)
	updates := make(chan domain.StreamUpdate)
	go func() {
		for range updates {
		}
	}()
	used, err := tuiSend(registry, Flags{})(context.Background(), tui.Request{Pattern: "summarize", Input: "x"}, updates)
	close(updates)
	if err != nil {
		t.Fatal(err)
	}
	if used.Vendor != "TestVendor" || used.Model != "model-a" {
		t.Errorf("used = %+v, want TestVendor/model-a", used)
	}
}

// --temperature reaches the vendor of a TUI run.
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

// A canceled TUI run ends its URL attachment request. The TUI does not wait for the timeout.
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
		_, err := sendTUIRequest(ctx, Flags{Attachments: []string{server.URL + "/file.png"}}, registry, req, make(chan domain.StreamUpdate, 64))
		done <- err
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

// A TTS model that FABRIC_MODEL_<PATTERN> chooses is refused before any vendor call.
func TestTUIRefusesTTSFromPatternModel(t *testing.T) {
	// The vendor lists the TTS model, so only the TTS check can refuse the run.
	vendor := &tuiTestVendor{name: "TestVendor", models: []string{"model-a", "gpt-4o-mini-tts"}}
	registry := newTUITestRegistry(t, vendor)
	t.Setenv("FABRIC_MODEL_SUMMARIZE", "TestVendor|gpt-4o-mini-tts")

	if err := sendOnce(t, tuiSend(registry, Flags{}), tui.Request{Pattern: "summarize", Input: "x"}); err == nil {
		t.Error("the TTS model from FABRIC_MODEL_SUMMARIZE ran")
	}
	if vendor.calls != 0 {
		t.Errorf("vendor calls = %d, want 0", vendor.calls)
	}
}

// A model that one vendor lists twice is still one vendor, so -m does not ask for a vendor.
func TestTUIModelListedTwiceByOneVendorIsNotAmbiguous(t *testing.T) {
	vendor := &tuiTestVendor{name: "VendorA", models: []string{"same", "same"}}
	registry := newTUITestRegistry(t, vendor)
	captureTUI(t)

	if _, err := handleTUI(&Flags{TUI: true, Model: "same"}, registry, ""); err != nil {
		t.Errorf("err = %v, want none", err)
	}
}

// With debug output off, the log lines that the code always writes are dropped
// during a TUI run. They do not reach stderr, where they would draw over the screen.
func TestRedirectDebugLogDropsLinesWhenOff(t *testing.T) {
	debuglog.SetLevel(debuglog.Off)
	var buf bytes.Buffer
	debuglog.SetOutput(&buf)
	restore, path, err := redirectDebugLog()
	must(t, err)
	debuglog.Log("Codex token persist failed\n")
	restore()
	if buf.Len() != 0 || path != "" {
		t.Errorf("log %q, path %q, want nothing", buf.String(), path)
	}
}
