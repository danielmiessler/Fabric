package tui

import (
	"context"
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/danielmiessler/fabric/internal/domain"
)

var (
	keyTab   = tea.KeyPressMsg{Code: tea.KeyTab}
	keyEnter = tea.KeyPressMsg{Code: tea.KeyEnter}
	keyEsc   = tea.KeyPressMsg{Code: tea.KeyEscape}
	keyRun   = tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl}
	keyCtrlC = tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}
)

// press sends msgs to m in order. It returns the new state and the last command.
func press(m Model, msgs ...tea.Msg) (Model, tea.Cmd) {
	var cmd tea.Cmd
	for _, msg := range msgs {
		var next tea.Model
		next, cmd = m.Update(msg)
		m = next.(Model)
	}
	return m, cmd
}

// finish runs the commands of a run until it ends, as the Bubble Tea loop does.
func finish(m Model, cmd tea.Cmd) Model {
	for cmd != nil {
		var next tea.Model
		next, cmd = m.Update(cmd())
		m = next.(Model)
	}
	return m
}

// recorder returns a Send function that stores the request and streams chunks.
func recorder(got *Request, chunks ...string) SendFunc {
	return func(_ context.Context, req Request, updates chan<- domain.StreamUpdate) error {
		*got = req
		for _, c := range chunks {
			updates <- domain.StreamUpdate{Type: domain.StreamTypeContent, Content: c}
		}
		return nil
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

// Escape sequences split across updates leave no bytes on screen, and carriage returns are removed.
func TestRunStreamsCleanText(t *testing.T) {
	var got Request
	m, cmd := press(New(Config{Input: "x", Send: recorder(&got,
		"ok \x1b[3", "1mred\x1b[0m\r\n", "\x1b]52;c;ZXZpbA==\x07")}), keyRun)
	m = finish(m, cmd)
	if m.text != "ok red\n" {
		t.Errorf("output = %q, want %q", m.text, "ok red\n")
	}
}

// Esc cancels a blocked run. The run shows "canceled" even when the vendor
// returns nil, and a second ctrl+c quits.
func TestEscCancelsRunAndQuits(t *testing.T) {
	cfg := Config{Input: "x", Send: func(ctx context.Context, _ Request, updates chan<- domain.StreamUpdate) error {
		updates <- domain.StreamUpdate{Type: domain.StreamTypeContent, Content: "partial"}
		<-ctx.Done()
		return nil
	}}
	m, cmd := press(New(cfg), keyRun)
	m, next := press(m, cmd())
	m, _ = press(m, keyEsc)
	if _, quit := press(m, keyCtrlC); quit == nil {
		t.Fatal("ctrl+c during a canceling run returned no command")
	} else if _, ok := quit().(tea.QuitMsg); !ok {
		t.Errorf("ctrl+c during a canceling run did not quit")
	}
	m = finish(m, next)
	if m.running || !strings.Contains(m.status, "Canceled") {
		t.Errorf("status = %q, want canceled", m.status)
	}
}

// A provider error shows its first line and hides the password in its URL.
func TestRunErrorHidesURLPassword(t *testing.T) {
	cfg := Config{Input: "x", Send: func(context.Context, Request, chan<- domain.StreamUpdate) error {
		return errors.New("request to http://user:secret@example.com failed\nbody")
	}}
	m := finish(press(New(cfg), keyRun))
	if strings.Contains(m.status+m.text, "secret") || !strings.Contains(m.text, "***@example.com") {
		t.Errorf("status = %q, output = %q", m.status, m.text)
	}
}

// A vendor panic ends the run with an error, and the TUI stays usable.
func TestVendorPanicEndsRun(t *testing.T) {
	cfg := Config{Input: "x", Send: func(context.Context, Request, chan<- domain.StreamUpdate) error {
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
