package tui

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

func key(t tea.KeyType) tea.KeyMsg { return tea.KeyMsg{Type: t} }

func runes(s string) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)} }

// update sends msgs to m in order and returns the new state and the last command.
func update(t *testing.T, m Model, msgs ...tea.Msg) (Model, tea.Cmd) {
	t.Helper()
	var cmd tea.Cmd
	for _, msg := range msgs {
		var next tea.Model
		next, cmd = m.Update(msg)
		m = next.(Model)
	}
	return m, cmd
}

// drain runs the stream commands until the run ends.
func drain(t *testing.T, m Model, cmd tea.Cmd) Model {
	t.Helper()
	for m.Running() {
		if cmd == nil {
			t.Fatal("run did not return a command")
		}
		done := make(chan tea.Msg, 1)
		go func() { done <- cmd() }()
		select {
		case msg := <-done:
			m, cmd = update(t, m, msg)
		case <-time.After(5 * time.Second):
			t.Fatal("timeout while waiting for the stream")
		}
	}
	return m
}

func testConfig(send SendFunc) Config {
	return Config{
		Patterns: []string{"summarize", "extract_wisdom", "summarize_paper", "write_essay"},
		Models: []ModelOption{
			{Vendor: "OpenAI", Model: "gpt-4o"},
			{Vendor: "Anthropic", Model: "claude-sonnet"},
		},
		Send: send,
	}
}

func TestFilterItems(t *testing.T) {
	items := []string{"summarize", "extract_wisdom", "summarize_paper", "write_essay"}
	tests := []struct {
		query string
		want  []int
	}{
		{"", []int{0, 1, 2, 3}},
		{"sum", []int{0, 2}},
		{"SUM", []int{0, 2}},
		{"smpr", []int{2}},    // fuzzy: letters in order
		{"rps", []int{}},      // letters out of order
		{"sum pap", []int{2}}, // all words must match
		{"xyz", []int{}},
	}
	for _, tt := range tests {
		got := filterItems(items, tt.query)
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("filterItems(%q) = %v, want %v", tt.query, got, tt.want)
		}
	}
}

func TestNewSelectsStartValues(t *testing.T) {
	cfg := testConfig(nil)
	cfg.Pattern = "summarize_paper"
	cfg.Model = ModelOption{Vendor: "Anthropic", Model: "claude-sonnet"}
	cfg.Input = "hello"
	m := New(cfg)

	if got := m.patterns.selected(); got != 2 {
		t.Errorf("pattern cursor on %d, want 2", got)
	}
	if got := m.models.selected(); got != 1 {
		t.Errorf("model cursor on %d, want 1", got)
	}
	pattern, model := m.Selection()
	if pattern != "summarize_paper" || model != cfg.Model {
		t.Errorf("Selection() = %q, %v", pattern, model)
	}
	if m.Input() != "hello" {
		t.Errorf("Input() = %q", m.Input())
	}
}

func TestPatternFilterAndChoose(t *testing.T) {
	m := New(testConfig(nil))
	m, _ = update(t, m, runes("sum"), key(tea.KeyDown), key(tea.KeyEnter))

	pattern, _ := m.Selection()
	if pattern != "summarize_paper" {
		t.Errorf("pattern = %q, want summarize_paper", pattern)
	}
	if m.Focus() != PaneModels {
		t.Errorf("focus = %v, want Models", m.Focus())
	}
}

func TestPatternFilterBackspaceAndClamp(t *testing.T) {
	m := New(testConfig(nil))
	// The cursor cannot move past the last match.
	m, _ = update(t, m, runes("summ"), key(tea.KeyDown), key(tea.KeyDown), key(tea.KeyDown))
	if got := m.patterns.selected(); got != 2 {
		t.Fatalf("cursor on %d, want 2", got)
	}
	m, _ = update(t, m, key(tea.KeyBackspace), key(tea.KeyBackspace), key(tea.KeyBackspace), key(tea.KeyBackspace))
	if m.patterns.filter != "" || len(m.patterns.visible) != 4 {
		t.Errorf("filter %q shows %d items, want empty filter and 4 items", m.patterns.filter, len(m.patterns.visible))
	}
	// Enter on an empty list does not choose anything.
	m, _ = update(t, m, runes("zzz"), key(tea.KeyEnter))
	if pattern, _ := m.Selection(); pattern != "" {
		t.Errorf("pattern = %q, want none", pattern)
	}
	if m.Focus() != PanePatterns {
		t.Errorf("focus = %v, want Patterns", m.Focus())
	}
}

func TestModelChoose(t *testing.T) {
	m := New(testConfig(nil))
	m, _ = update(t, m, key(tea.KeyTab), runes("anth"), key(tea.KeyEnter))

	_, model := m.Selection()
	if model != (ModelOption{Vendor: "Anthropic", Model: "claude-sonnet"}) {
		t.Errorf("model = %v", model)
	}
	if m.Focus() != PaneInput {
		t.Errorf("focus = %v, want Input", m.Focus())
	}
}

func TestTabCyclesPanes(t *testing.T) {
	m := New(testConfig(nil))
	want := []Pane{PaneModels, PaneInput, PaneOutput, PanePatterns}
	for _, p := range want {
		m, _ = update(t, m, key(tea.KeyTab))
		if m.Focus() != p {
			t.Fatalf("focus = %v, want %v", m.Focus(), p)
		}
	}
	m, _ = update(t, m, key(tea.KeyShiftTab))
	if m.Focus() != PaneOutput {
		t.Errorf("shift+tab: focus = %v, want Output", m.Focus())
	}
}

func TestInputEditing(t *testing.T) {
	cfg := testConfig(nil)
	m := New(cfg)
	m, _ = update(t, m,
		key(tea.KeyTab), key(tea.KeyTab), // to Input
		runes("ab"), key(tea.KeySpace), runes("c"), key(tea.KeyEnter),
		tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("pasted\ntext"), Paste: true},
		key(tea.KeyBackspace),
	)
	if got, want := m.Input(), "ab c\npasted\ntex"; got != want {
		t.Errorf("Input() = %q, want %q", got, want)
	}
	m, _ = update(t, m, key(tea.KeyCtrlU))
	if m.Input() != "" {
		t.Errorf("ctrl+u: Input() = %q, want empty", m.Input())
	}
}

func TestRunNeedsPatternOrInput(t *testing.T) {
	called := false
	m := New(testConfig(func(context.Context, Request, func(string)) error {
		called = true
		return nil
	}))
	m, cmd := update(t, m, key(tea.KeyCtrlS))
	if m.Running() || cmd != nil || called {
		t.Fatal("run started without a pattern or an input")
	}
	if !strings.Contains(m.Status(), "Choose a pattern") {
		t.Errorf("status = %q", m.Status())
	}
}

func TestRunStreamsOutput(t *testing.T) {
	var got Request
	send := func(_ context.Context, req Request, onChunk func(string)) error {
		got = req
		for _, c := range []string{"Hello", ", ", "world\n", "line 2"} {
			onChunk(c)
		}
		return nil
	}
	cfg := testConfig(send)
	cfg.Pattern = "summarize"
	cfg.Model = ModelOption{Vendor: "OpenAI", Model: "gpt-4o"}
	cfg.Input = "  some text \n"
	m := New(cfg)

	m, cmd := update(t, m, key(tea.KeyCtrlS))
	if !m.Running() {
		t.Fatal("run did not start")
	}
	if m.Focus() != PaneOutput {
		t.Errorf("focus = %v, want Output", m.Focus())
	}
	// A second ctrl+s does not start a second run.
	if _, cmd2 := update(t, m, key(tea.KeyCtrlS)); cmd2 != nil {
		t.Error("second run started while the first runs")
	}

	m = drain(t, m, cmd)

	want := Request{Pattern: "summarize", Vendor: "OpenAI", Model: "gpt-4o", Input: "some text"}
	if got != want {
		t.Errorf("request = %+v, want %+v", got, want)
	}
	if m.Output() != "Hello, world\nline 2" {
		t.Errorf("Output() = %q", m.Output())
	}
	if m.Status() != "Done." {
		t.Errorf("status = %q, want Done.", m.Status())
	}
	if !strings.Contains(m.View(), "line 2") {
		t.Errorf("View() does not show the output:\n%s", m.View())
	}
}

func TestRunShowsError(t *testing.T) {
	m := New(testConfig(func(context.Context, Request, func(string)) error {
		return errors.New("no API key")
	}))
	m.input = []rune("text")
	m, cmd := update(t, m, key(tea.KeyCtrlS))
	m = drain(t, m, cmd)
	if m.Status() != "Error: no API key" {
		t.Errorf("status = %q", m.Status())
	}
}

func TestCancelRun(t *testing.T) {
	started := make(chan struct{})
	send := func(ctx context.Context, _ Request, onChunk func(string)) error {
		onChunk("partial")
		close(started)
		<-ctx.Done()
		return ctx.Err()
	}
	m := New(testConfig(send))
	m.input = []rune("text")
	m, cmd := update(t, m, key(tea.KeyCtrlS))
	<-started

	// ctrl+c cancels the run. It does not quit.
	m, quit := update(t, m, key(tea.KeyCtrlC))
	if quit != nil {
		t.Fatal("ctrl+c quit while a run was active")
	}
	m = drain(t, m, cmd)
	if m.Status() != "Canceled." {
		t.Errorf("status = %q, want Canceled.", m.Status())
	}
	if m.Output() != "partial" {
		t.Errorf("Output() = %q, want partial", m.Output())
	}

	// With no run, ctrl+c quits.
	_, quit = update(t, m, key(tea.KeyCtrlC))
	if quit == nil {
		t.Fatal("ctrl+c did not quit")
	}
	if _, ok := quit().(tea.QuitMsg); !ok {
		t.Error("ctrl+c did not return tea.Quit")
	}
}

func TestOutputScroll(t *testing.T) {
	m := New(testConfig(nil))
	m, _ = update(t, m, tea.WindowSizeMsg{Width: 20, Height: 10}) // body height 6
	for range 20 {
		m, _ = update(t, m, streamMsg{chunk: "line\n"})
	}
	m.focus = PaneOutput
	// 20 lines and an empty last line: 21 lines, 6 on the screen.
	if m.scroll != 15 {
		t.Fatalf("scroll = %d, want 15 (follow the end)", m.scroll)
	}
	m, _ = update(t, m, key(tea.KeyPgUp))
	if m.scroll != 10 || m.follow {
		t.Errorf("pgup: scroll = %d follow = %v, want 10 false", m.scroll, m.follow)
	}
	// New output does not move the screen while the user reads.
	m, _ = update(t, m, streamMsg{chunk: "more\n"})
	if m.scroll != 10 {
		t.Errorf("scroll moved to %d on new output", m.scroll)
	}
	m, _ = update(t, m, key(tea.KeyHome))
	if m.scroll != 0 {
		t.Errorf("home: scroll = %d", m.scroll)
	}
	m, _ = update(t, m, key(tea.KeyEnd))
	if m.scroll != 16 || !m.follow {
		t.Errorf("end: scroll = %d follow = %v, want 16 true", m.scroll, m.follow)
	}
}

func TestWrap(t *testing.T) {
	got := wrap("abcdef\n\tx", 4)
	want := []string{"abcd", "ef", "    ", "x"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("wrap = %q, want %q", got, want)
	}
}

func TestViewFitsWindow(t *testing.T) {
	m := New(testConfig(nil))
	m, _ = update(t, m, tea.WindowSizeMsg{Width: 30, Height: 8})
	for _, p := range []Pane{PanePatterns, PaneModels, PaneInput, PaneOutput} {
		m.focus = p
		lines := strings.Split(m.View(), "\n")
		if len(lines) != 8 {
			t.Errorf("%v: %d lines, want 8", p, len(lines))
		}
		for _, l := range lines {
			if n := len([]rune(l)); n > 30 {
				t.Errorf("%v: line %q is %d wide", p, l, n)
			}
		}
	}
}
