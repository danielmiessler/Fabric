package tui

import (
	"context"
	"errors"
	"strings"
	"testing"

	"image/color"

	"charm.land/bubbles/v2/list"
	bubbletea "charm.land/bubbletea/v2"

	"github.com/danielmiessler/fabric/internal/domain"
)

var (
	keyTab   = bubbletea.KeyPressMsg{Code: bubbletea.KeyTab}
	keyEnter = bubbletea.KeyPressMsg{Code: bubbletea.KeyEnter}
	keyDown  = bubbletea.KeyPressMsg{Code: bubbletea.KeyDown}
	keyEsc   = bubbletea.KeyPressMsg{Code: bubbletea.KeyEscape}
	keyRun   = bubbletea.KeyPressMsg{Code: 's', Mod: bubbletea.ModCtrl}
	keyCtrlC = bubbletea.KeyPressMsg{Code: 'c', Mod: bubbletea.ModCtrl}
)

// typeText returns one key press for each rune of s.
func typeText(s string) []bubbletea.Msg {
	var msgs []bubbletea.Msg
	for _, r := range s {
		msgs = append(msgs, bubbletea.KeyPressMsg{Code: r, Text: string(r)})
	}
	return msgs
}

// press sends msgs to m in order. It returns the new state and the last command.
func press(m Model, msgs ...bubbletea.Msg) (Model, bubbletea.Cmd) {
	var cmd bubbletea.Cmd
	for _, msg := range msgs {
		var next bubbletea.Model
		next, cmd = m.Update(msg)
		m = next.(Model)
	}
	return m, cmd
}

// drain runs cmd and feeds each message back to m, as the Bubble Tea loop does.
// A batch runs each of its commands. It stops when no command is left, or after
// limit commands when limit is not zero.
func drain(m Model, cmd bubbletea.Cmd, limit int) Model {
	for n := 0; cmd != nil && (limit == 0 || n < limit); n++ {
		msg := cmd()
		if batch, ok := msg.(bubbletea.BatchMsg); ok {
			for _, c := range batch {
				m = drain(m, c, limit)
			}
			return m
		}
		var next bubbletea.Model
		next, cmd = m.Update(msg)
		m = next.(Model)
	}
	return m
}

// finish runs the commands of a run until it ends.
func finish(m Model, cmd bubbletea.Cmd) Model { return drain(m, cmd, 0) }

// settle runs the first few commands after a key press, so that a filter result
// arrives. The cursor blink is not waited for.
func settle(m Model, cmd bubbletea.Cmd) Model { return drain(m, cmd, 3) }

// recorder returns a Send function that stores the request and streams chunks.
func recorder(got *Request, chunks ...string) SendFunc {
	return func(_ context.Context, req Request, updates chan<- domain.StreamUpdate) (ModelOption, error) {
		*got = req
		for _, c := range chunks {
			updates <- domain.StreamUpdate{Type: domain.StreamTypeContent, Content: c}
		}
		return ModelOption{}, nil
	}
}

// Enter on the Patterns and Models tabs chooses the item under the cursor. The
// chosen pattern and model reach the request.
func TestEnterChoosesPatternAndModel(t *testing.T) {
	var got Request
	m := New(Config{
		Patterns: []string{"summarize", "extract_wisdom"},
		Models:   []ModelOption{{Vendor: "A", Model: "a-1"}, {Vendor: "B", Model: "b-1"}},
		Input:    "x",
		Send:     recorder(&got),
	})
	m, _ = press(m, keyDown, keyDown, keyEnter, keyDown, keyDown, keyEnter)
	finish(press(m, keyRun))
	if got.Pattern != "extract_wisdom" || got.Vendor != "B" || got.Model != "b-1" {
		t.Errorf("request = %+v, want extract_wisdom with B|b-1", got)
	}
}

// Typing "/" starts a filter, and Enter applies it and then chooses the one
// item that is left.
func TestFilterNarrowsAndChoosesPattern(t *testing.T) {
	var got Request
	m := New(Config{Patterns: []string{"summarize", "extract_wisdom"}, Input: "x", Send: recorder(&got)})
	m, cmd := press(m, typeText("/extract")...)
	m = settle(m, cmd)
	if n := len(m.patterns.VisibleItems()); n != 1 {
		t.Fatalf("filter shows %d patterns, want 1", n)
	}
	m, cmd = press(m, keyEnter)
	m = settle(m, cmd)
	m, cmd = press(m, keyEnter, keyRun)
	finish(m, cmd)
	if got.Pattern != "extract_wisdom" {
		t.Errorf("pattern = %q, want extract_wisdom", got.Pattern)
	}
}

// With -V B and no -m, choosing the default model in the Models tab still
// sends the run to vendor B.
func TestEnterKeepsVendorOfFlag(t *testing.T) {
	var got Request
	m, cmd := press(New(Config{
		Patterns: []string{"summarize"},
		Models:   []ModelOption{{Vendor: "A", Model: "a-1"}, {Vendor: "B", Model: "b-1"}},
		Model:    ModelOption{Vendor: "B"},
		Input:    "hi",
		Send:     recorder(&got),
	}), keyTab, keyEnter, keyRun)
	finish(m, cmd)
	if got.Vendor != "B" || got.Model != "" || got.Input != "hi" {
		t.Errorf("request = %+v, want vendor B, the default model and input hi", got)
	}
}

// The input is sent as typed: line ends become line feeds, and tabs stay.
func TestRunKeepsInputTabs(t *testing.T) {
	var got Request
	m, cmd := press(New(Config{Input: "all:\r\n\techo hi\n", Send: recorder(&got)}), keyRun)
	finish(m, cmd)
	if got.Input != "all:\n\techo hi" {
		t.Errorf("input = %q, want the tab kept", got.Input)
	}
}

// Tabs in pasted text and in an edited start input stay tabs, and spaces stay spaces.
func TestPastedAndEditedInputKeepTabs(t *testing.T) {
	var got Request
	m, cmd := press(New(Config{Send: recorder(&got)}), keyTab, keyTab,
		bubbletea.PasteMsg{Content: "a:\n\tb  c"}, keyRun)
	finish(m, cmd)
	if got.Input != "a:\n\tb  c" {
		t.Errorf("pasted input = %q, want the tab and both spaces kept", got.Input)
	}

	got = Request{}
	m, cmd = press(New(Config{Input: "all:\n\techo", Send: recorder(&got)}), keyTab, keyTab,
		bubbletea.KeyPressMsg{Code: 'X', Text: "X"}, keyRun)
	finish(m, cmd)
	if got.Input != "all:\n\techoX" {
		t.Errorf("edited input = %q, want the start input with its tab", got.Input)
	}
}

// A run with no pattern and no input is refused, unless the command line adds content.
func TestRunNeedsInputOrExtra(t *testing.T) {
	called := false
	send := func(context.Context, Request, chan<- domain.StreamUpdate) (ModelOption, error) {
		called = true
		return ModelOption{}, nil
	}
	m, _ := press(New(Config{Send: send}), keyRun)
	if called || m.running {
		t.Errorf("empty run started (called = %v)", called)
	}
	finish(press(New(Config{Extra: true, Send: send}), keyRun))
	if !called {
		t.Error("run with extra content (attachments, context or session) did not start")
	}
}

// The done status names the vendor and model that ran, not the default.
func TestDoneStatusNamesUsedModel(t *testing.T) {
	send := func(context.Context, Request, chan<- domain.StreamUpdate) (ModelOption, error) {
		return ModelOption{Vendor: "B", Model: "gpt-b"}, nil
	}
	m := finish(press(New(Config{Pattern: "summarize", Input: "x", Send: send}), keyRun))
	if !strings.Contains(m.status, "B|gpt-b") {
		t.Errorf("status = %q, want the model that ran", m.status)
	}
}

// The filter prompt uses the colors of the light background, like the lists.
func TestLightThemeFilterPrompt(t *testing.T) {
	m, _ := press(New(Config{Patterns: []string{"summarize"}}), bubbletea.BackgroundColorMsg{Color: color.White})
	want := list.DefaultStyles(false).Filter.Focused.Prompt.Render("F")
	if got := m.patterns.FilterInput.Styles().Focused.Prompt.Render("F"); got != want {
		t.Errorf("filter prompt on a light background = %q, want %q", got, want)
	}
}

// Escape sequences split across updates, or cut at the end of the reply, leave no bytes
// on screen, and carriage returns are removed.
func TestRunStreamsCleanText(t *testing.T) {
	var got Request
	m, cmd := press(New(Config{Input: "x", Send: recorder(&got,
		"ok \x1b[3", "1mred\x1b[0m\r\n", "\x1b]52;c;ZXZpbA==\x07", "tail\x1b[3")}), keyRun)
	m = finish(m, cmd)
	if m.text != "ok red\ntail" {
		t.Errorf("output = %q, want %q", m.text, "ok red\ntail")
	}
}

// Esc cancels a blocked run. The run shows "canceled" even when the vendor
// returns nil, and a second ctrl+c quits.
func TestEscCancelsRunAndQuits(t *testing.T) {
	cfg := Config{Input: "x", Send: func(ctx context.Context, _ Request, updates chan<- domain.StreamUpdate) (ModelOption, error) {
		updates <- domain.StreamUpdate{Type: domain.StreamTypeContent, Content: "partial"}
		<-ctx.Done()
		return ModelOption{}, nil
	}}
	m, cmd := press(New(cfg), keyRun)
	m, next := press(m, cmd())
	m, _ = press(m, keyEsc)
	if _, quit := press(m, keyCtrlC); quit == nil {
		t.Fatal("ctrl+c during a canceling run returned no command")
	} else if _, ok := quit().(bubbletea.QuitMsg); !ok {
		t.Errorf("ctrl+c during a canceling run did not quit")
	}
	m = finish(m, next)
	if m.running || !strings.Contains(m.status, "Canceled") {
		t.Errorf("status = %q, want canceled", m.status)
	}
}

// A provider error shows its first line and hides the password in its URL.
func TestRunErrorHidesURLPassword(t *testing.T) {
	cfg := Config{Input: "x", Send: func(context.Context, Request, chan<- domain.StreamUpdate) (ModelOption, error) {
		return ModelOption{}, errors.New("request to http://user:secret@example.com failed\nbody")
	}}
	m := finish(press(New(cfg), keyRun))
	if strings.Contains(m.status+m.text, "secret") || !strings.Contains(m.text, "***@example.com") {
		t.Errorf("status = %q, output = %q", m.status, m.text)
	}
}

// A vendor panic ends the run with an error, and the TUI stays usable.
func TestVendorPanicEndsRun(t *testing.T) {
	cfg := Config{Input: "x", Send: func(context.Context, Request, chan<- domain.StreamUpdate) (ModelOption, error) {
		panic("boom")
	}}
	m := finish(press(New(cfg), keyRun))
	if m.running || !strings.Contains(m.status, "boom") {
		t.Errorf("running = %v, status = %q", m.running, m.status)
	}
}

// Names with control sequences are cleaned before they reach the header.
func TestNamesHaveNoControlSequences(t *testing.T) {
	const bad = "\x1b]0;title\x07\x1b[2J"
	m := New(Config{Pattern: "p" + bad, Model: ModelOption{Vendor: "V", Model: "m" + bad}})
	if s := m.patternLabel() + m.modelLabel(); strings.ContainsAny(s, "\x1b\x07") {
		t.Errorf("labels = %q", s)
	}
}
