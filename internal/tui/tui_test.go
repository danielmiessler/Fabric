package tui

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/danielmiessler/fabric/internal/domain"
	"github.com/danielmiessler/fabric/internal/i18n"
)

var specialKeys = map[string]tea.KeyPressMsg{
	"enter":     {Code: tea.KeyEnter},
	"tab":       {Code: tea.KeyTab},
	"shift+tab": {Code: tea.KeyTab, Mod: tea.ModShift},
	"esc":       {Code: tea.KeyEscape},
	"up":        {Code: tea.KeyUp},
	"down":      {Code: tea.KeyDown},
	"left":      {Code: tea.KeyLeft},
	"pgup":      {Code: tea.KeyPgUp},
	"home":      {Code: tea.KeyHome},
	"end":       {Code: tea.KeyEnd},
	"backspace": {Code: tea.KeyBackspace},
	"ctrl+c":    {Code: 'c', Mod: tea.ModCtrl},
	"ctrl+s":    {Code: 's', Mod: tea.ModCtrl},
}

func key(name string) tea.KeyPressMsg {
	k, ok := specialKeys[name]
	if !ok {
		panic("unknown key " + name)
	}
	return k
}

// typed returns one key press for each rune of s.
func typed(s string) []tea.Msg {
	var msgs []tea.Msg
	for _, r := range s {
		msgs = append(msgs, tea.KeyPressMsg{Code: r, Text: string(r)})
	}
	return msgs
}

// keys builds a message list from key names and typed text.
func keys(parts ...any) []tea.Msg {
	var msgs []tea.Msg
	for _, p := range parts {
		switch p := p.(type) {
		case string:
			msgs = append(msgs, key(p))
		case []tea.Msg:
			msgs = append(msgs, p...)
		case tea.Msg:
			msgs = append(msgs, p)
		}
	}
	return msgs
}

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

// runCmd runs cmd and returns its messages. It drops commands that do not
// return soon, such as cursor blink timers.
func runCmd(cmd tea.Cmd) []tea.Msg {
	if cmd == nil {
		return nil
	}
	done := make(chan tea.Msg, 1)
	go func() { done <- cmd() }()
	select {
	case msg := <-done:
		if batch, ok := msg.(tea.BatchMsg); ok {
			var msgs []tea.Msg
			for _, c := range batch {
				msgs = append(msgs, runCmd(c)...)
			}
			return msgs
		}
		if msg == nil {
			return nil
		}
		return []tea.Msg{msg}
	// A quick command finishes well inside this limit, also on a loaded CI runner.
	// Blink timers never finish, so each one costs this wait.
	case <-time.After(500 * time.Millisecond):
		return nil
	}
}

// settle sends msgs to m like a Bubble Tea program: it also runs the
// commands that each message returns, for example the list filter.
func settle(t *testing.T, m Model, msgs ...tea.Msg) Model {
	t.Helper()
	for _, msg := range msgs {
		var cmd tea.Cmd
		m, cmd = update(t, m, msg)
		for _, next := range runCmd(cmd) {
			if _, ok := next.(listMsg); ok {
				m = settle(t, m, next)
			}
		}
	}
	return m
}

// drain runs the stream commands until the run ends.
func drain(t *testing.T, m Model, cmd tea.Cmd) Model {
	t.Helper()
	for m.running {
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

func content(s string) domain.StreamUpdate {
	return domain.StreamUpdate{Type: domain.StreamTypeContent, Content: s}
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

func TestNewSelectsStartValues(t *testing.T) {
	cfg := testConfig(nil)
	cfg.Pattern = "summarize_paper"
	cfg.Model = ModelOption{Vendor: "Anthropic", Model: "claude-sonnet"}
	cfg.Input = "hello"
	m := New(cfg)

	if got := m.patterns.Index(); got != 3 {
		t.Errorf("pattern cursor on %d, want 3", got)
	}
	if got := m.models.Index(); got != 2 {
		t.Errorf("model cursor on %d, want 2", got)
	}
	if m.pattern != "summarize_paper" || m.model != cfg.Model {
		t.Errorf("selection = %q, %v", m.pattern, m.model)
	}
	if m.input.Value() != "hello" {
		t.Errorf("input = %q", m.input.Value())
	}
}

func TestModelLabels(t *testing.T) {
	m := New(testConfig(nil))
	item := m.models.Items()[2].(modelItem)
	if item.Title() != "Anthropic|claude-sonnet" || item.FilterValue() != item.Title() {
		t.Errorf("label = %q, filter value = %q", item.Title(), item.FilterValue())
	}
}

func TestPatternFilterAndChoose(t *testing.T) {
	m := New(testConfig(nil))
	m = settle(t, m, keys(typed("/pap"), "enter")...)
	if m.patterns.FilterState() != list.FilterApplied || len(m.patterns.VisibleItems()) != 1 {
		t.Fatalf("filter state %v shows %d items, want 1", m.patterns.FilterState(), len(m.patterns.VisibleItems()))
	}
	m = settle(t, m, key("enter"))

	if m.pattern != "summarize_paper" {
		t.Errorf("pattern = %q, want summarize_paper", m.pattern)
	}
	if m.focus != TabModels {
		t.Errorf("focus = %v, want Models", m.focus)
	}
}

func TestEnterOnEmptyListDoesNothing(t *testing.T) {
	cfg := testConfig(nil)
	cfg.Patterns = nil
	m := New(cfg)
	m = settle(t, m, key("enter"))
	if m.pattern != "" || m.focus != TabPatterns {
		t.Errorf("pattern = %q, focus = %v", m.pattern, m.focus)
	}
	if !strings.Contains(m.View().Content, i18n.T("tui_no_patterns")) {
		t.Errorf("View() does not show the empty list message:\n%s", m.View().Content)
	}
}

func TestModelChoose(t *testing.T) {
	m := New(testConfig(nil))
	m = settle(t, m, keys("tab", typed("/anth"), "enter", "enter")...)

	if m.model != (ModelOption{Vendor: "Anthropic", Model: "claude-sonnet"}) {
		t.Errorf("model = %v", m.model)
	}
	if m.focus != TabInput || !m.input.Focused() {
		t.Errorf("focus = %v, input focused = %v, want Input", m.focus, m.input.Focused())
	}
}

func TestTabCyclesTabs(t *testing.T) {
	m := New(testConfig(nil))
	for _, want := range []Tab{TabModels, TabInput, TabOutput, TabPatterns} {
		m, _ = update(t, m, key("tab"))
		if m.focus != want {
			t.Fatalf("focus = %v, want %v", m.focus, want)
		}
	}
	m, _ = update(t, m, key("shift+tab"))
	if m.focus != TabOutput {
		t.Errorf("shift+tab: focus = %v, want Output", m.focus)
	}
}

func TestInputEditing(t *testing.T) {
	m := New(testConfig(nil))
	m, _ = update(t, m, keys("tab", "tab", typed("ab c"), "enter",
		tea.PasteMsg{Content: "pasted\ntext"}, "backspace")...)
	if got, want := m.input.Value(), "ab c\npasted\ntex"; got != want {
		t.Errorf("input = %q, want %q", got, want)
	}
	// The cursor moves, so the user can edit in the middle of the text.
	m, _ = update(t, m, keys("left", "left", typed("X"))...)
	if got, want := m.input.Value(), "ab c\npasted\ntXex"; got != want {
		t.Errorf("input = %q, want %q", got, want)
	}
}

func TestRunNeedsPatternOrInput(t *testing.T) {
	called := false
	m := New(testConfig(func(context.Context, Request, chan<- domain.StreamUpdate) error {
		called = true
		return nil
	}))
	m, cmd := update(t, m, key("ctrl+s"))
	if m.running || cmd != nil || called {
		t.Fatal("run started without a pattern or an input")
	}
	if m.status != i18n.T("tui_status_need_input") {
		t.Errorf("status = %q", m.status)
	}
}

func TestRunStreamsOutput(t *testing.T) {
	var got Request
	send := func(_ context.Context, req Request, updates chan<- domain.StreamUpdate) error {
		got = req
		// The second part ends in the middle of an escape sequence.
		for _, c := range []string{"Hello \x1b[3", "1mworld\x1b[0m\r\n", "\x1b]52;c;ZXZpbA==\x07line\t2"} {
			updates <- content(c)
		}
		updates <- domain.StreamUpdate{Type: domain.StreamTypeUsage, Usage: &domain.UsageMetadata{TotalTokens: 1}}
		updates <- domain.StreamUpdate{Type: domain.StreamTypeError, Content: "not reply text"}
		return nil
	}
	cfg := testConfig(send)
	cfg.Pattern = "summarize"
	cfg.Model = ModelOption{Vendor: "OpenAI", Model: "gpt-4o"}
	cfg.Input = "  some text \n"
	m := New(cfg)

	m, cmd := update(t, m, key("ctrl+s"))
	if !m.running {
		t.Fatal("run did not start")
	}
	if m.focus != TabOutput {
		t.Errorf("focus = %v, want Output", m.focus)
	}
	if want := fmt.Sprintf(i18n.T("tui_status_running"), "summarize", "OpenAI|gpt-4o"); m.status != want {
		t.Errorf("status = %q, want %q", m.status, want)
	}
	// A second ctrl+s does not start a second run.
	if _, cmd2 := update(t, m, key("ctrl+s")); cmd2 != nil {
		t.Error("second run started while the first runs")
	}

	m = drain(t, m, cmd)

	want := Request{ModelOption: cfg.Model, Pattern: "summarize", Input: "some text"}
	if got != want {
		t.Errorf("request = %#v, want %#v", got, want)
	}
	if m.text != "Hello world\nline    2" {
		t.Errorf("output = %q", m.text)
	}
	if want := fmt.Sprintf(i18n.T("tui_status_done_run"), "summarize", "OpenAI|gpt-4o"); m.status != want {
		t.Errorf("status = %q, want %q", m.status, want)
	}
	if !strings.Contains(m.View().Content, "line    2") {
		t.Errorf("View() does not show the output:\n%s", m.View().Content)
	}
}

func TestRunShowsError(t *testing.T) {
	m := New(testConfig(func(context.Context, Request, chan<- domain.StreamUpdate) error {
		return errors.New("no API key")
	}))
	m.input.SetValue("text")
	m, cmd := update(t, m, key("ctrl+s"))
	m = drain(t, m, cmd)
	if want := fmt.Sprintf(i18n.T("tui_status_error"), "no API key"); m.status != want {
		t.Errorf("status = %q, want %q", m.status, want)
	}
}

func TestCancelRun(t *testing.T) {
	started := make(chan struct{})
	send := func(ctx context.Context, _ Request, updates chan<- domain.StreamUpdate) error {
		updates <- content("partial")
		close(started)
		<-ctx.Done()
		return ctx.Err()
	}
	m := New(testConfig(send))
	m.input.SetValue("text")
	m, cmd := update(t, m, key("ctrl+s"))
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("the run did not start")
	}

	// ctrl+c cancels the run. It does not quit.
	m, quit := update(t, m, key("ctrl+c"))
	if quit != nil {
		t.Fatal("ctrl+c quit while a run was active")
	}
	m = drain(t, m, cmd)
	if m.status != i18n.T("tui_status_canceled") {
		t.Errorf("status = %q, want canceled", m.status)
	}
	if m.text != "partial" {
		t.Errorf("output = %q, want partial", m.text)
	}

	// With no run, ctrl+c quits.
	_, quit = update(t, m, key("ctrl+c"))
	if quit == nil {
		t.Fatal("ctrl+c did not quit")
	}
	if _, ok := quit().(tea.QuitMsg); !ok {
		t.Error("ctrl+c did not return tea.Quit")
	}
}

func TestEscCancelsRun(t *testing.T) {
	// The chatter wraps a context error in a ProviderError. The status must still read canceled.
	send := func(ctx context.Context, _ Request, _ chan<- domain.StreamUpdate) error {
		<-ctx.Done()
		return &domain.ProviderError{Err: ctx.Err()}
	}
	m := New(testConfig(send))
	m.input.SetValue("text")
	m, cmd := update(t, m, key("ctrl+s"))
	m, _ = update(t, m, key("esc"))
	m = drain(t, m, cmd)
	if m.status != i18n.T("tui_status_canceled") {
		t.Errorf("status = %q, want canceled", m.status)
	}
}

// TG17: a run that the user canceled shows canceled, also when the vendor returns nil.
func TestCancelWithNilReturnShowsCanceled(t *testing.T) {
	send := func(ctx context.Context, _ Request, _ chan<- domain.StreamUpdate) error {
		<-ctx.Done()
		return nil
	}
	m := New(testConfig(send))
	m.input.SetValue("text")
	m, cmd := update(t, m, key("ctrl+s"))
	m, _ = update(t, m, key("esc"))
	m = drain(t, m, cmd)
	if m.status != i18n.T("tui_status_canceled") {
		t.Errorf("status = %q, want canceled", m.status)
	}
}

// TG17: a run that finishes without a cancel keeps the done status.
func TestSuccessfulRunStaysDone(t *testing.T) {
	send := func(_ context.Context, _ Request, updates chan<- domain.StreamUpdate) error {
		updates <- content("reply")
		return nil
	}
	cfg := testConfig(send)
	cfg.Pattern = "summarize"
	cfg.Model = ModelOption{Vendor: "OpenAI", Model: "gpt-4o"}
	m := New(cfg)
	m.input.SetValue("text")
	m, cmd := update(t, m, key("ctrl+s"))
	m = drain(t, m, cmd)
	want := fmt.Sprintf(i18n.T("tui_status_done_run"), "summarize", "OpenAI|gpt-4o")
	if m.status != want {
		t.Errorf("status = %q, want %q", m.status, want)
	}
}

func TestOutputFollowsAndScrolls(t *testing.T) {
	m := New(testConfig(nil))
	m, _ = update(t, m, tea.WindowSizeMsg{Width: 20, Height: 10}) // body height 6
	m.focus = TabOutput
	for range 20 {
		m, _ = update(t, m, content("line\n"))
	}
	if !m.output.AtBottom() {
		t.Fatal("output does not follow the end")
	}
	m, _ = update(t, m, key("pgup"))
	offset := m.output.YOffset()
	if m.output.AtBottom() {
		t.Fatal("pgup did not scroll up")
	}
	// New output does not move the screen while the user reads.
	m, _ = update(t, m, content("more\n"))
	if m.output.YOffset() != offset {
		t.Errorf("offset moved from %d to %d on new output", offset, m.output.YOffset())
	}
	m, _ = update(t, m, key("home"))
	if !m.output.AtTop() {
		t.Error("home did not go to the top")
	}
	m, _ = update(t, m, key("end"))
	if !m.output.AtBottom() {
		t.Error("end did not go to the bottom")
	}
}

func TestViewShowsState(t *testing.T) {
	cfg := testConfig(nil)
	cfg.Pattern, cfg.Input = "write_essay", "my input"
	cfg.Model = ModelOption{Vendor: "Anthropic", Model: "claude-sonnet"}
	m := New(cfg)
	m, _ = update(t, m, content("my reply"))
	m.status = "my status"
	header := fmt.Sprintf(i18n.T("tui_header"), "write_essay", "Anthropic|claude-sonnet")
	for p, body := range []string{"extract_wisdom", "OpenAI|gpt-4o", "my input", "my reply"} {
		m.focus = Tab(p)
		lines := strings.Split(m.View().Content, "\n")
		n := len(lines)
		if lines[0] != header {
			t.Errorf("%v: header = %q, want %q", m.focus, lines[0], header)
		}
		if !strings.Contains(lines[1], activeTabStyle.Render(m.focus.String())) {
			t.Errorf("%v: tab line = %q", m.focus, lines[1])
		}
		if !strings.Contains(strings.Join(lines[2:n-2], "\n"), body) {
			t.Errorf("%v: body does not show %q", m.focus, body)
		}
		if lines[n-2] != "my status" || lines[n-1] != m.help() {
			t.Errorf("%v: last lines = %q", m.focus, lines[n-2:])
		}
	}
}

func TestViewFitsWindow(t *testing.T) {
	cfg := testConfig(nil)
	cfg.Input = strings.Repeat("入力テキスト ", 10)
	m := New(cfg)
	m, _ = update(t, m, tea.WindowSizeMsg{Width: 30, Height: 8})
	// Wide characters and emoji use two cells each.
	m, _ = update(t, m, content(strings.Repeat("日本語の出力と絵文字 🎉 ", 10)))
	for p := range tabCount {
		m.focus = p
		lines := strings.Split(m.View().Content, "\n")
		if len(lines) != 8 {
			t.Errorf("%v: %d lines, want 8", p, len(lines))
		}
		for _, l := range lines {
			if w := lipgloss.Width(l); w > 30 {
				t.Errorf("%v: line %q is %d cells wide", p, l, w)
			}
		}
	}
}

func TestNewSelectsDefaultAndIgnoresCase(t *testing.T) {
	cfg := testConfig(nil)
	cfg.Default = ModelOption{Vendor: "Anthropic", Model: "claude-sonnet"}
	if got := New(cfg).models.Index(); got != 2 {
		t.Errorf("empty model: cursor on %d, want the default at 2", got)
	}

	cfg = testConfig(nil)
	cfg.Model = ModelOption{Model: "CLAUDE-SONNET"}
	if got := New(cfg).models.Index(); got != 2 {
		t.Errorf("model without vendor: cursor on %d, want 2", got)
	}
}

func TestModelOptionString(t *testing.T) {
	for _, tc := range []struct {
		opt  ModelOption
		want string
	}{
		{ModelOption{}, ""},
		{ModelOption{Vendor: "B"}, "B"},
		{ModelOption{Model: "m"}, "m"},
		{ModelOption{Vendor: "B", Model: "m"}, "B|m"},
	} {
		if got := tc.opt.String(); got != tc.want {
			t.Errorf("%+v.String() = %q, want %q", tc.opt, got, tc.want)
		}
	}
}

func TestSecondCtrlCQuitsStuckRun(t *testing.T) {
	block := make(chan struct{})
	t.Cleanup(func() { close(block) })
	// The send ignores ctx, so the run does not stop when canceled.
	send := func(context.Context, Request, chan<- domain.StreamUpdate) error {
		<-block
		return nil
	}
	m := New(testConfig(send))
	m.input.SetValue("text")
	m, _ = update(t, m, key("ctrl+s"))

	m, cancelCmd := update(t, m, key("ctrl+c"))
	if cancelCmd != nil || !m.canceling || m.status != i18n.T("tui_status_canceling") {
		t.Fatalf("first ctrl+c: cmd=%v canceling=%v status=%q", cancelCmd, m.canceling, m.status)
	}
	_, quit := update(t, m, key("ctrl+c"))
	if quit == nil {
		t.Fatal("second ctrl+c did not quit")
	}
	if _, ok := quit().(tea.QuitMsg); !ok {
		t.Error("second ctrl+c did not return tea.Quit")
	}
}

func TestRunErrorShowsFirstLineAndFullOutput(t *testing.T) {
	m := New(testConfig(func(context.Context, Request, chan<- domain.StreamUpdate) error {
		return errors.New("first line\n\x1b]52;c;ZXZpbA==\x07second line")
	}))
	m.input.SetValue("text")
	m, cmd := update(t, m, key("ctrl+s"))
	m = drain(t, m, cmd)

	if want := fmt.Sprintf(i18n.T("tui_status_error"), "first line"); m.status != want {
		t.Errorf("status = %q, want %q", m.status, want)
	}
	if !strings.Contains(m.text, "second line") || strings.Contains(m.text, "\x1b") {
		t.Errorf("output = %q, want the second line without escape sequences", m.text)
	}
}

func TestRunPanicBecomesError(t *testing.T) {
	m := New(testConfig(func(context.Context, Request, chan<- domain.StreamUpdate) error {
		panic("boom")
	}))
	m.input.SetValue("text")
	m, cmd := update(t, m, key("ctrl+s"))
	m = drain(t, m, cmd)
	if m.running || !strings.Contains(m.status, "boom") {
		t.Errorf("running=%v status=%q, want the run ended with the panic", m.running, m.status)
	}
}

func TestEscapesInNamesAreNotShown(t *testing.T) {
	bad := "pat\x1b]52;c;ZXZpbA==\x07tern"
	if title := patternItem(bad).Title(); strings.Contains(title, "\x1b") {
		t.Errorf("pattern title = %q", title)
	}
	m := New(testConfig(nil))
	m.pattern = bad
	if strings.Contains(m.patternLabel(), "\x1b") {
		t.Errorf("pattern label = %q", m.patternLabel())
	}
}

func TestLongInputShowsLimit(t *testing.T) {
	cfg := testConfig(nil)
	cfg.Input = strings.Repeat("\n", tuiMaxInputLines)
	if m := New(cfg); m.status != i18n.T("tui_status_input_limit") {
		t.Errorf("status = %q, want the input limit message", m.status)
	}
}

func TestCRLFInputBecomesLF(t *testing.T) {
	cfg := testConfig(nil)
	cfg.Input = "a\r\nb"
	if got := New(cfg).input.Value(); got != "a\nb" {
		t.Errorf("input = %q, want a\\nb", got)
	}
}

func TestRunWithOnlyExtraContent(t *testing.T) {
	started := false
	cfg := testConfig(func(context.Context, Request, chan<- domain.StreamUpdate) error {
		started = true
		return nil
	})
	cfg.Extra = true
	m, cmd := update(t, New(cfg), key("ctrl+s"))
	m = drain(t, m, cmd)
	if !started {
		t.Errorf("run with only extra content did not start, status = %q", m.status)
	}
}

func TestNoticeShowsAtStart(t *testing.T) {
	cfg := testConfig(nil)
	cfg.Notice = "models failed"
	if m := New(cfg); m.status != "models failed" {
		t.Errorf("status = %q, want the notice", m.status)
	}
}

func TestStreamedChunksAreJoined(t *testing.T) {
	var want strings.Builder
	send := func(_ context.Context, _ Request, updates chan<- domain.StreamUpdate) error {
		for i := range 500 {
			c := fmt.Sprintf("%d,", i)
			want.WriteString(c)
			updates <- content(c)
		}
		return nil
	}
	m := New(testConfig(send))
	m.input.SetValue("text")
	m, cmd := update(t, m, key("ctrl+s"))
	m = drain(t, m, cmd)
	if m.text != want.String() {
		t.Errorf("output has %d bytes, want %d", len(m.text), want.Len())
	}
}

func TestMultiLineNoticeKeepsStatusOneLine(t *testing.T) {
	cfg := testConfig(nil)
	cfg.Notice = "models failed\nsecond line"
	m := New(cfg)
	if m.status != "models failed" || !strings.Contains(m.text, "second line") {
		t.Errorf("status = %q, output = %q", m.status, m.text)
	}
}

// TG13: esc and q do nothing when no run is active. q does not quit.
func TestEscAndQWithoutRun(t *testing.T) {
	m := New(testConfig(nil))
	status := m.status
	m, cmd := update(t, m, key("esc"))
	if cmd != nil || m.running || m.status != status {
		t.Errorf("esc: cmd=%v running=%v status=%q", cmd, m.running, m.status)
	}
	_, cmd = update(t, m, tea.KeyPressMsg{Code: 'q', Text: "q"})
	if cmd != nil {
		t.Errorf("q returned a command %T", cmd())
	}
}

// TG13: while a run is active, the help line shows the run keys.
func TestHelpShowsRunKeys(t *testing.T) {
	release := make(chan struct{})
	defer close(release)
	m := New(testConfig(func(ctx context.Context, _ Request, _ chan<- domain.StreamUpdate) error {
		<-release
		return ctx.Err()
	}))
	m.input.SetValue("text")
	m, _ = update(t, m, key("ctrl+s"))
	if !strings.Contains(m.help(), i18n.T("tui_help_running")) {
		t.Errorf("help during a run = %q, want the run keys", m.help())
	}
}

// TG13: a resize keeps the output at its end when it was there.
func TestResizeKeepsOutputAtEnd(t *testing.T) {
	m := New(testConfig(nil))
	m, _ = update(t, m, tea.WindowSizeMsg{Width: 40, Height: 12})
	m.appendOutput(strings.Repeat("line\n", 50))
	m, _ = update(t, m, key("end"))
	for _, h := range []int{8, 16} {
		m, _ = update(t, m, tea.WindowSizeMsg{Width: 40, Height: h})
		if !m.output.AtBottom() {
			t.Errorf("height %d: output is not at its end", h)
		}
	}
}

// TG13: a start model that is not in the list is kept, and the cursor stays on the first item.
func TestStartModelNotInList(t *testing.T) {
	cfg := testConfig(nil)
	cfg.Model = ModelOption{Vendor: "Nope", Model: "unknown"}
	m := New(cfg)
	if m.model != cfg.Model {
		t.Errorf("model = %v, want the start model", m.model)
	}
	if got := m.models.Index(); got != 0 {
		t.Errorf("cursor on %d, want 0", got)
	}
}

// TG13: an escape sequence cut off at the end of a reply keeps its ESC out of the screen.
func TestIncompleteEscapeAtEnd(t *testing.T) {
	for _, tc := range []struct {
		name   string
		chunks []string
		want   string
	}{
		{"CSI cut off", []string{"first\x1b[3"}, "first"},
		{"lone ESC at end", []string{"keep\x1b"}, "keep"},
		{"OSC without end", []string{"a\x1b]0;title"}, "a"},
		{"CSI completed by the next chunk", []string{"first\x1b[", "31mred"}, "firstred"},
		{"complete SGR is removed", []string{"Hello \x1b[31mred\x1b[0m"}, "Hello red"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := testConfig(func(_ context.Context, _ Request, updates chan<- domain.StreamUpdate) error {
				for _, c := range tc.chunks {
					updates <- content(c)
				}
				return nil
			})
			m := New(cfg)
			m.input.SetValue("text")
			m, cmd := update(t, m, key("ctrl+s"))
			m = drain(t, m, cmd)
			if m.text != tc.want {
				t.Errorf("output = %q, want %q", m.text, tc.want)
			}
		})
	}
}

// TG17: a second run replaces the output of the first.
func TestSecondRunReplacesOutput(t *testing.T) {
	replies := []string{"first reply", "second reply"}
	runs := 0
	m := New(testConfig(func(_ context.Context, _ Request, updates chan<- domain.StreamUpdate) error {
		updates <- content(replies[runs])
		runs++
		return nil
	}))
	m.input.SetValue("text")
	m, cmd := update(t, m, key("ctrl+s"))
	m = drain(t, m, cmd)
	m, cmd = update(t, m, key("ctrl+s"))
	m = drain(t, m, cmd)
	if m.text != "second reply" {
		t.Errorf("output = %q, want only the second reply", m.text)
	}
}

// TG17: a run with a pattern and no input starts.
func TestRunWithPatternOnly(t *testing.T) {
	started := false
	cfg := testConfig(func(context.Context, Request, chan<- domain.StreamUpdate) error {
		started = true
		return nil
	})
	cfg.Pattern = "summarize"
	m, cmd := update(t, New(cfg), key("ctrl+s"))
	drain(t, m, cmd)
	if !started {
		t.Error("run with a pattern and no input did not start")
	}
}

// TG19: down and enter choose the item under the cursor.
func TestDownEnterChoosesSecondPattern(t *testing.T) {
	m := New(testConfig(nil))
	m = settle(t, m, keys("down", "down", "enter")...)
	if m.pattern != "extract_wisdom" {
		t.Errorf("pattern = %q, want extract_wisdom", m.pattern)
	}
}

// TG19: a filter stays applied when the user switches tabs and comes back.
func TestFilterSurvivesTabSwitch(t *testing.T) {
	m := New(testConfig(nil))
	m = settle(t, m, keys(typed("/pap"), "enter", "tab", "shift+tab")...)
	if n := len(m.patterns.VisibleItems()); n != 1 {
		t.Errorf("visible patterns after tab switch = %d, want 1", n)
	}
}
