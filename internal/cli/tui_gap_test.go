package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/danielmiessler/fabric/internal/chat"
	"github.com/danielmiessler/fabric/internal/core"
	"github.com/danielmiessler/fabric/internal/domain"
	"github.com/danielmiessler/fabric/internal/i18n"
	"github.com/danielmiessler/fabric/internal/tui"
)

// gapVendor is a test vendor that can block mid-reply until the run is canceled.
type gapVendor struct {
	tuiTestVendor
	block   bool
	started chan struct{}
}

func (v *gapVendor) SendStream(ctx context.Context, m []*chat.ChatCompletionMessage, o *domain.ChatOptions, ch chan domain.StreamUpdate) error {
	if !v.block {
		return v.tuiTestVendor.SendStream(ctx, m, o, ch)
	}
	defer close(ch)
	v.calls++
	ch <- domain.StreamUpdate{Type: domain.StreamTypeContent, Content: "partial"}
	close(v.started)
	<-ctx.Done()
	return ctx.Err()
}

func gv(name string, models ...string) *gapVendor {
	return &gapVendor{name: name, models: models, chunks: []string{"reply-" + name}, started: make(chan struct{})}
}

// gapReg builds a registry with the given vendors. The first one is the default.
func gapReg(t *testing.T, vs ...*gapVendor) *core.PluginRegistry {
	t.Helper()
	r := newTUITestRegistry(t, &vs[0].tuiTestVendor)
	r.VendorManager.Clear()
	for _, v := range vs {
		r.VendorManager.AddVendors(v)
	}
	return r
}

// gapCfg runs handleTUI with a fake runTUI and returns the config it got.
func gapCfg(t *testing.T, f *Flags, r *core.PluginRegistry) (cfg tui.Config, err error) {
	t.Helper()
	old := runTUI
	runTUI = func(c tui.Config) error { cfg = c; return nil }
	defer func() { runTUI = old }()
	f.TUI = true
	_, err = handleTUI(f, r, "")
	return
}

var ctrlS = tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl}

// run starts one run with ctrl+s, calls during (if set) while the run is
// active, and then runs the commands until they finish or stall.
func run(m tea.Model, during func(tea.Model) tea.Model) tea.Model {
	m, _ = m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m, cmd := m.Update(ctrlS)
	if during != nil {
		m = during(m)
	}
	return runCmds(m, cmd)
}

// runCmds runs cmd and the commands that its messages return. A command that
// does not end soon, such as a cursor blink, is dropped.
func runCmds(m tea.Model, cmd tea.Cmd) tea.Model {
	if cmd == nil {
		return m
	}
	done := make(chan tea.Msg, 1)
	go func() { done <- cmd() }()
	select {
	case msg := <-done:
		if batch, ok := msg.(tea.BatchMsg); ok {
			for _, c := range batch {
				m = runCmds(m, c)
			}
			return m
		}
		var next tea.Cmd
		m, next = m.Update(msg)
		return runCmds(m, next)
	case <-time.After(500 * time.Millisecond):
		return m
	}
}

func screen(m tea.Model) string { return m.View().Content }

func want(t *testing.T, s, sub string) {
	t.Helper()
	if !strings.Contains(s, sub) {
		t.Errorf("no %q in:\n%s", sub, s)
	}
}

// stubCli prepares a home folder and a fake runTUI. It returns the configs
// that the TUI received.
func stubCli(t *testing.T) *[]tui.Config {
	t.Helper()
	setupHome(t)
	oldCheck := tuiTerminalCheck
	tuiTerminalCheck = func() error { return nil }
	t.Cleanup(func() { tuiTerminalCheck = oldCheck })
	var got []tui.Config
	old := runTUI
	runTUI = func(c tui.Config) error { got = append(got, c); return nil }
	t.Cleanup(func() { runTUI = old })
	return &got
}

func TestCliStartsTUI(t *testing.T) {
	got := stubCli(t)
	must(t, runCli(t, "--tui", "-p", "summarize", "hello"))
	if len(*got) != 1 {
		t.Fatalf("the TUI started %d times, want 1", len(*got))
	}
	if c := (*got)[0]; c.Pattern != "summarize" || strings.TrimSpace(c.Input) != "hello" {
		t.Errorf("pattern = %q, input = %q", c.Pattern, c.Input)
	}
}

func TestCliRefusesTUIFlag(t *testing.T) {
	got := stubCli(t)
	err := runCli(t, "--tui", "-o", filepath.Join(t.TempDir(), "x.md"), "hello")
	if err == nil || !strings.Contains(err.Error(), "--output") {
		t.Errorf("err = %v, want an error that names --output", err)
	}
	if len(*got) != 0 {
		t.Error("the TUI started")
	}
}

func TestCliRefusesPipedTUI(t *testing.T) {
	stubCli(t)
	tuiTerminalCheck = func() error { return errors.New("no terminal") }
	if err := runCli(t, "--tui", "hello"); err == nil {
		t.Error("the TUI started without a terminal")
	}
}

// SEC1 and M1: the TUI obeys -V when -m is not set.
func TestSec1VendorWithoutModel(t *testing.T) {
	a, b := gv("A", "same"), gv("B", "same")
	c, err := gapCfg(t, &Flags{Vendor: "B", Message: "private"}, gapReg(t, a, b))
	must(t, err)
	run(tui.New(c), nil)
	if a.calls != 0 || b.calls != 1 {
		t.Errorf("calls: A = %d, B = %d, want 0 and 1", a.calls, b.calls)
	}
}

// SEC1 and M1: the TUI obeys FABRIC_MODEL_<PATTERN>.
func TestSec1PatternModel(t *testing.T) {
	t.Setenv("FABRIC_MODEL_SUMMARIZE", "B|other")
	a, b := gv("A", "same"), gv("B", "other")
	c, err := gapCfg(t, &Flags{Pattern: "summarize", Message: "private"}, gapReg(t, a, b))
	must(t, err)
	run(tui.New(c), nil)
	if a.calls != 0 || b.calls != 1 {
		t.Errorf("calls: A = %d, B = %d, want 0 and 1", a.calls, b.calls)
	}
}

// SEC3: no DCS sequence and no C1 control reaches the screen.
func TestSec3ControlSequences(t *testing.T) {
	const bad = "\x1bPq\x1b\\\u009d52;c;eA==\u009c"
	check := func(where string, m tea.Model) {
		t.Helper()
		if s := screen(m); strings.Contains(s, "\x1bP") || strings.Contains(s, "\u009d") {
			t.Errorf("%s: control sequence on the screen", where)
		}
	}
	v := gv("V", "a")
	v.err = errors.New("boom " + bad)
	c, err := gapCfg(t, &Flags{Message: "x"}, gapReg(t, v))
	must(t, err)
	check("error", run(tui.New(c), nil))
	check("model name", tui.New(tui.Config{Model: tui.ModelOption{Vendor: "V", Model: "m" + bad}}))
	check("pattern name", tui.New(tui.Config{Pattern: "p" + bad}))
	check("pattern list", tui.New(tui.Config{Patterns: []string{"p" + bad}}))
}

// SEC4: an ambiguous model gives an error that names the vendors and --vendor.
func TestSec4AmbiguousVendor(t *testing.T) {
	_, err := gapCfg(t, &Flags{Model: "same", Message: "x"}, gapReg(t, gv("VendorOne", "same"), gv("VendorTwo", "same")))
	if err == nil {
		t.Fatal("no error for a model that two vendors have")
	}
	for _, s := range []string{"VendorOne", "VendorTwo", "--vendor"} {
		want(t, err.Error(), s)
	}
}

// SEC5: a folder whose name is a file path is not a pattern.
func TestSec5PatternPathName(t *testing.T) {
	r := gapReg(t, gv("V", "a"))
	must(t, os.MkdirAll(filepath.Join(r.Db.Patterns.Dir, ".env"), 0o755))
	c, err := gapCfg(t, &Flags{}, r)
	must(t, err)
	if slices.Contains(c.Patterns, ".env") {
		t.Errorf("patterns = %v", c.Patterns)
	}
	if !slices.Contains(c.Patterns, "summarize") {
		t.Error("summarize is missing")
	}
}

// A vendor error appears on the screen.
func TestGapVendorErr(t *testing.T) {
	v := gv("V", "a")
	v.err = errors.New("boom 401")
	c, err := gapCfg(t, &Flags{Pattern: "summarize", Message: "x"}, gapReg(t, v))
	must(t, err)
	want(t, screen(run(tui.New(c), nil)), "boom 401")
}

// With -V and -m, only the chosen vendor gets the request.
func TestGapTwoVendors(t *testing.T) {
	a, b := gv("A", "same"), gv("B", "same")
	c, err := gapCfg(t, &Flags{Vendor: "B", Model: "same", Message: "x"}, gapReg(t, a, b))
	must(t, err)
	want(t, screen(run(tui.New(c), nil)), "reply-B")
	if a.calls != 0 || b.calls != 1 {
		t.Errorf("calls: A = %d, B = %d, want 0 and 1", a.calls, b.calls)
	}
}

// Esc cancels a blocked run, and the screen shows the cancel.
func TestGapCancel(t *testing.T) {
	v := gv("V", "a")
	v.block = true
	c, err := gapCfg(t, &Flags{Message: "x"}, gapReg(t, v))
	must(t, err)
	done := make(chan string, 1)
	go func() {
		done <- screen(run(tui.New(c), func(m tea.Model) tea.Model {
			<-v.started
			m, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
			return m
		}))
	}()
	select {
	case s := <-done:
		want(t, s, i18n.T("tui_status_canceled"))
	case <-time.After(5 * time.Second):
		t.Fatal("cancel did not end the run")
	}
}

// Dry run uses the dry-run client, not the vendor.
func TestGapDryRun(t *testing.T) {
	v := gv("V", "a")
	c, err := gapCfg(t, &Flags{DryRun: true, Message: "x"}, gapReg(t, v))
	must(t, err)
	want(t, screen(run(tui.New(c), nil)), "Temperature:")
	if v.calls != 0 {
		t.Error("real vendor called")
	}
}

// An empty reply is an error on the screen.
func TestGapEmptyReply(t *testing.T) {
	v := gv("V", "a")
	v.chunks = nil
	c, err := gapCfg(t, &Flags{Message: "x"}, gapReg(t, v))
	must(t, err)
	want(t, screen(run(tui.New(c), nil)), i18n.T("chatter_error_empty_response"))
}

// With --session, the second run sends the first exchange too.
func TestGapSessionTwoRuns(t *testing.T) {
	v := gv("V", "a")
	c, err := gapCfg(t, &Flags{Session: "s1", Message: "first"}, gapReg(t, v))
	must(t, err)
	m := run(tui.New(c), nil)
	n := len(v.gotMsgs)
	run(m, nil)
	if len(v.gotMsgs) <= n {
		t.Errorf("second run has %d messages, first %d", len(v.gotMsgs), n)
	}
}

// Each setup error shows on the screen, and the vendor is not called.
func TestGapPrepareErrs(t *testing.T) {
	v := gv("V", "a")
	r := gapReg(t, v)
	for name, f := range map[string]*Flags{
		"BuildChatRequest": {Message: "x", Attachments: []string{filepath.Join(t.TempDir(), "none.png")}},
		"GetChatter":       {Message: "x", Vendor: "V", Model: "missing"},
	} {
		c, err := gapCfg(t, f, r)
		must(t, err)
		want(t, screen(run(tui.New(c), nil)), strings.TrimSpace(fmt.Sprintf(i18n.T("tui_status_error"), "")))
		if v.calls != 0 {
			t.Errorf("%s: vendor called", name)
		}
	}
}

// Errors before the TUI starts: a pattern folder that cannot be read.
// Model list errors are notices, not errors.
func TestGapHandleErrs(t *testing.T) {
	v := gv("V", "a")
	v.listErr = errors.New("x")
	c, err := gapCfg(t, &Flags{}, gapReg(t, v))
	if err != nil {
		t.Fatalf("model list error returned as error: %v", err)
	}
	want(t, c.Notice, "V x")

	r := gapReg(t, gv("V", "a"))
	must(t, os.RemoveAll(r.Db.Patterns.Dir))
	if _, err := gapCfg(t, &Flags{}, r); err == nil {
		t.Error("no GetNames error")
	}

	old := runTUI
	defer func() { runTUI = old }()
	runTUI = func(tui.Config) error { return errors.New("tty") }
	if _, err := handleTUI(&Flags{TUI: true}, gapReg(t, gv("V", "a")), ""); err == nil {
		t.Error("no runTUI error")
	}
}

// TG8: text from a tool (-u, a scraped page) reaches the TUI start input. The
// scrape request goes to an offline stub, so the test needs no network.
func TestCliToolTextReachesTUI(t *testing.T) {
	var requests atomic.Int32
	stubHTTPDefaultTransport(t, func(w http.ResponseWriter, r *http.Request) {
		// Other clients, such as the model list, also use this transport. Only the scrape counts.
		if !strings.Contains(r.URL.Path, "example.com/article") {
			http.NotFound(w, r)
			return
		}
		requests.Add(1)
		_, _ = io.WriteString(w, "SCRAPED PAGE TEXT")
	})
	got := stubCli(t)

	must(t, runCli(t, "--tui", "-u", "https://example.com/article", "-p", "summarize"))
	if n := requests.Load(); n != 1 {
		t.Fatalf("scrape requests = %d, want 1", n)
	}
	if len(*got) != 1 {
		t.Fatalf("the TUI started %d times, want 1", len(*got))
	}
	if input := (*got)[0].Input; strings.Count(input, "SCRAPED PAGE TEXT") != 1 {
		t.Errorf("input = %q, want the scraped text once", input)
	}
}
