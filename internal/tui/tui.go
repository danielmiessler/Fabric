// Package tui is a small terminal UI for Fabric, started with `fabric --tui`.
//
// The screen has four panes: patterns, models, input and output. The user
// picks a pattern and a model, types or pastes the input, and runs the
// pattern. The output pane shows the reply while the model streams it.
//
// The package does not import the rest of Fabric. The caller gives the
// pattern names, the models and a Send function in Config. This keeps the
// model and update logic easy to test.
package tui

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"
)

// Pane identifies one of the four panes.
type Pane int

const (
	PanePatterns Pane = iota
	PaneModels
	PaneInput
	PaneOutput
	paneCount
)

func (p Pane) String() string {
	switch p {
	case PanePatterns:
		return "Patterns"
	case PaneModels:
		return "Models"
	case PaneInput:
		return "Input"
	case PaneOutput:
		return "Output"
	}
	return ""
}

// ModelOption is one model that a vendor offers.
type ModelOption struct {
	Vendor string
	Model  string
}

func (m ModelOption) String() string {
	if m.Vendor == "" {
		return m.Model
	}
	return m.Vendor + "|" + m.Model
}

// Request is one run of a pattern.
type Request struct {
	Pattern string
	Vendor  string
	Model   string
	Input   string
}

// SendFunc runs a request. It calls onChunk for each part of the reply as
// the model streams it. It must stop when ctx is canceled.
type SendFunc func(ctx context.Context, req Request, onChunk func(string)) error

// Config holds what the TUI needs from Fabric.
type Config struct {
	Patterns []string
	Models   []ModelOption
	// Pattern, Model and Input are the start values, for example from the
	// command-line flags or from stdin. All are optional.
	Pattern string
	Model   ModelOption
	Input   string
	Send    SendFunc
}

// list is a filterable list of items with a cursor.
type list struct {
	items   []string
	filter  string
	visible []int // indexes into items that match filter
	cursor  int   // index into visible
}

func newList(items []string) list {
	l := list{items: items}
	l.apply()
	return l
}

// apply computes visible from filter and keeps the cursor in range.
func (l *list) apply() {
	l.visible = filterItems(l.items, l.filter)
	if l.cursor >= len(l.visible) {
		l.cursor = len(l.visible) - 1
	}
	if l.cursor < 0 {
		l.cursor = 0
	}
}

func (l *list) setFilter(f string) {
	l.filter = f
	l.cursor = 0
	l.apply()
}

func (l *list) move(delta int) {
	if len(l.visible) == 0 {
		return
	}
	l.cursor = clamp(l.cursor+delta, 0, len(l.visible)-1)
}

// selected returns the index of the item under the cursor, or -1.
func (l *list) selected() int {
	if len(l.visible) == 0 {
		return -1
	}
	return l.visible[l.cursor]
}

// selectItem moves the cursor to item i, when the filter shows it.
func (l *list) selectItem(i int) {
	for v, idx := range l.visible {
		if idx == i {
			l.cursor = v
			return
		}
	}
}

// filterItems returns the indexes of the items that match query, in order.
// Each space-separated word of the query must match. A word matches when its
// letters occur in the item in the same order (a fuzzy match). The match
// ignores case.
func filterItems(items []string, query string) []int {
	words := strings.Fields(strings.ToLower(query))
	ret := make([]int, 0, len(items))
	for i, item := range items {
		lower := strings.ToLower(item)
		ok := true
		for _, w := range words {
			if !subsequence(lower, w) {
				ok = false
				break
			}
		}
		if ok {
			ret = append(ret, i)
		}
	}
	return ret
}

func subsequence(s, sub string) bool {
	for _, r := range sub {
		i := strings.IndexRune(s, r)
		if i < 0 {
			return false
		}
		s = s[i+utf8.RuneLen(r):]
	}
	return true
}

// streamMsg is one event of a running request: a part of the reply, or the
// end of the run.
type streamMsg struct {
	chunk string
	done  bool
	err   error
}

// Model is the Bubble Tea model of the TUI.
type Model struct {
	cfg Config

	focus    Pane
	patterns list
	models   list

	pattern string
	model   ModelOption
	input   []rune

	output   strings.Builder
	scroll   int  // first output line on the screen
	follow   bool // keep the last output line on the screen
	running  bool
	cancel   context.CancelFunc
	events   chan streamMsg
	status   string
	width    int
	height   int
	quitting bool
}

// New returns the start state of the TUI.
func New(cfg Config) Model {
	labels := make([]string, len(cfg.Models))
	for i, m := range cfg.Models {
		labels[i] = m.Vendor + "  " + m.Model
	}
	m := Model{
		cfg:      cfg,
		patterns: newList(cfg.Patterns),
		models:   newList(labels),
		pattern:  cfg.Pattern,
		model:    cfg.Model,
		input:    []rune(cfg.Input),
		follow:   true,
		width:    80,
		height:   24,
	}
	for i, p := range cfg.Patterns {
		if p == cfg.Pattern {
			m.patterns.selectItem(i)
		}
	}
	for i, opt := range cfg.Models {
		if opt == cfg.Model {
			m.models.selectItem(i)
		}
	}
	return m
}

// Run starts the TUI and blocks until the user quits.
func Run(cfg Config) error {
	_, err := tea.NewProgram(New(cfg), tea.WithAltScreen()).Run()
	return err
}

func (m Model) Init() tea.Cmd { return nil }

// Update handles one message and returns the new state.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.clampScroll()
		return m, nil
	case streamMsg:
		return m.handleStream(msg)
	case tea.KeyMsg:
		return m.handleKey(msg)
	}
	return m, nil
}

func (m Model) handleStream(msg streamMsg) (tea.Model, tea.Cmd) {
	if !msg.done {
		m.output.WriteString(msg.chunk)
		m.clampScroll()
		return m, waitForStream(m.events)
	}
	m.running = false
	if m.cancel != nil {
		m.cancel()
		m.cancel = nil
	}
	m.events = nil
	switch {
	case msg.err == nil:
		m.status = "Done."
	case errors.Is(msg.err, context.Canceled):
		m.status = "Canceled."
	default:
		m.status = "Error: " + msg.err.Error()
	}
	return m, nil
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyCtrlC:
		if m.running {
			m.cancelRun()
			return m, nil
		}
		m.quitting = true
		return m, tea.Quit
	case tea.KeyEsc:
		if m.running {
			m.cancelRun()
		}
		return m, nil
	case tea.KeyTab:
		m.focus = (m.focus + 1) % paneCount
		return m, nil
	case tea.KeyShiftTab:
		m.focus = (m.focus + paneCount - 1) % paneCount
		return m, nil
	case tea.KeyCtrlS:
		return m.startRun()
	}

	switch m.focus {
	case PanePatterns:
		if m.updateList(&m.patterns, msg) {
			if i := m.patterns.selected(); i >= 0 {
				m.pattern = m.cfg.Patterns[i]
				m.focus = PaneModels
			}
		}
	case PaneModels:
		if m.updateList(&m.models, msg) {
			if i := m.models.selected(); i >= 0 {
				m.model = m.cfg.Models[i]
				m.focus = PaneInput
			}
		}
	case PaneInput:
		m.updateInput(msg)
	case PaneOutput:
		m.updateOutput(msg)
	}
	return m, nil
}

// updateList handles a key in a list pane. It returns true when the user
// pressed Enter to choose the item under the cursor.
func (m *Model) updateList(l *list, msg tea.KeyMsg) bool {
	switch msg.Type {
	case tea.KeyUp, tea.KeyCtrlP:
		l.move(-1)
	case tea.KeyDown, tea.KeyCtrlN:
		l.move(1)
	case tea.KeyPgUp:
		l.move(-m.listHeight())
	case tea.KeyPgDown:
		l.move(m.listHeight())
	case tea.KeyEnter:
		return true
	case tea.KeyBackspace:
		if f := []rune(l.filter); len(f) > 0 {
			l.setFilter(string(f[:len(f)-1]))
		}
	case tea.KeyCtrlU:
		l.setFilter("")
	case tea.KeySpace:
		l.setFilter(l.filter + " ")
	case tea.KeyRunes:
		l.setFilter(l.filter + string(msg.Runes))
	}
	return false
}

func (m *Model) updateInput(msg tea.KeyMsg) {
	switch msg.Type {
	case tea.KeyEnter:
		m.input = append(m.input, '\n')
	case tea.KeyBackspace:
		if len(m.input) > 0 {
			m.input = m.input[:len(m.input)-1]
		}
	case tea.KeyCtrlU:
		m.input = nil
	case tea.KeySpace:
		m.input = append(m.input, ' ')
	case tea.KeyRunes:
		m.input = append(m.input, msg.Runes...)
	}
}

func (m *Model) updateOutput(msg tea.KeyMsg) {
	page := max(m.bodyHeight()-1, 1)
	switch msg.Type {
	case tea.KeyUp:
		m.scrollBy(-1)
	case tea.KeyDown:
		m.scrollBy(1)
	case tea.KeyPgUp:
		m.scrollBy(-page)
	case tea.KeyPgDown:
		m.scrollBy(page)
	case tea.KeyHome:
		m.scrollBy(-m.scroll)
	case tea.KeyEnd:
		m.follow = true
		m.clampScroll()
	}
}

// startRun sends the request. It does nothing while a request runs.
func (m Model) startRun() (tea.Model, tea.Cmd) {
	if m.running {
		return m, nil
	}
	if m.cfg.Send == nil {
		m.status = "Error: no send function"
		return m, nil
	}
	input := strings.TrimSpace(string(m.input))
	if m.pattern == "" && input == "" {
		m.status = "Choose a pattern or type an input first."
		return m, nil
	}

	ctx, cancel := context.WithCancel(context.Background())
	events := make(chan streamMsg, 64)
	req := Request{Pattern: m.pattern, Vendor: m.model.Vendor, Model: m.model.Model, Input: input}
	send := m.cfg.Send
	go func() {
		err := send(ctx, req, func(chunk string) {
			select {
			case events <- streamMsg{chunk: chunk}:
			case <-ctx.Done():
			}
		})
		if err == nil && ctx.Err() != nil {
			err = ctx.Err()
		}
		events <- streamMsg{done: true, err: err}
	}()

	m.output.Reset()
	m.scroll = 0
	m.follow = true
	m.running = true
	m.cancel = cancel
	m.events = events
	m.status = "Running " + m.runLabel() + " ..."
	m.focus = PaneOutput
	return m, waitForStream(events)
}

func (m *Model) cancelRun() {
	if m.cancel != nil {
		m.cancel()
	}
	m.status = "Canceling ..."
}

// waitForStream returns a command that reads the next event of a run.
func waitForStream(events chan streamMsg) tea.Cmd {
	return func() tea.Msg { return <-events }
}

func (m Model) runLabel() string {
	pattern := m.pattern
	if pattern == "" {
		pattern = "(no pattern)"
	}
	model := m.model.String()
	if model == "" {
		model = "(default model)"
	}
	return pattern + " with " + model
}

// Output returns the text of the output pane.
func (m Model) Output() string { return m.output.String() }

// Focus returns the focused pane.
func (m Model) Focus() Pane { return m.focus }

// Selection returns the chosen pattern and model.
func (m Model) Selection() (string, ModelOption) { return m.pattern, m.model }

// Input returns the text of the input pane.
func (m Model) Input() string { return string(m.input) }

// Running reports whether a request runs.
func (m Model) Running() bool { return m.running }

// Status returns the status line.
func (m Model) Status() string { return m.status }

// Layout: one header line, one tab line, the body, one status line and one
// help line.
const chromeLines = 4

func (m Model) bodyHeight() int { return max(m.height-chromeLines, 1) }

// listHeight is the body height without the filter line.
func (m Model) listHeight() int { return max(m.bodyHeight()-1, 1) }

func (m Model) outputLines() []string {
	return wrap(m.output.String(), max(m.width, 1))
}

func (m *Model) scrollBy(delta int) {
	m.follow = false
	m.scroll += delta
	m.clampScroll()
	if m.scroll >= m.maxScroll() {
		m.follow = true
	}
}

func (m Model) maxScroll() int {
	return max(len(m.outputLines())-m.bodyHeight(), 0)
}

func (m *Model) clampScroll() {
	if m.follow {
		m.scroll = m.maxScroll()
		return
	}
	m.scroll = clamp(m.scroll, 0, m.maxScroll())
}

// View draws the screen.
func (m Model) View() string {
	if m.quitting {
		return ""
	}
	var b strings.Builder
	pattern := m.pattern
	if pattern == "" {
		pattern = "-"
	}
	model := m.model.String()
	if model == "" {
		model = "default"
	}
	b.WriteString(truncate(fmt.Sprintf("Fabric  pattern: %s  model: %s", pattern, model), m.width))
	b.WriteString("\n")

	tabs := make([]string, 0, paneCount)
	for p := Pane(0); p < paneCount; p++ {
		if p == m.focus {
			tabs = append(tabs, "["+p.String()+"]")
		} else {
			tabs = append(tabs, " "+p.String()+" ")
		}
	}
	b.WriteString(truncate(strings.Join(tabs, " "), m.width))
	b.WriteString("\n")

	var body []string
	switch m.focus {
	case PanePatterns:
		body = m.listView(&m.patterns, "No patterns match. Run `fabric -U` to get patterns.")
	case PaneModels:
		body = m.listView(&m.models, "No models match. Run `fabric --setup` to set up a vendor.")
	case PaneInput:
		body = m.inputView()
	case PaneOutput:
		body = m.outputView()
	}
	for i := range m.bodyHeight() {
		if i < len(body) {
			b.WriteString(truncate(body[i], m.width))
		}
		b.WriteString("\n")
	}

	b.WriteString(truncate(m.status, m.width))
	b.WriteString("\n")
	b.WriteString(truncate(m.help(), m.width))
	return b.String()
}

func (m Model) help() string {
	run := "ctrl+s run"
	quit := "ctrl+c quit"
	if m.running {
		run = "esc cancel"
		quit = "ctrl+c cancel"
	}
	switch m.focus {
	case PanePatterns, PaneModels:
		return "type to filter  up/down move  enter choose  tab next pane  " + run + "  " + quit
	case PaneInput:
		return "type or paste the input  tab next pane  " + run + "  " + quit
	default:
		return "up/down/pgup/pgdn scroll  tab next pane  " + run + "  " + quit
	}
}

func (m Model) listView(l *list, empty string) []string {
	lines := []string{"Filter: " + l.filter}
	if len(l.visible) == 0 {
		return append(lines, empty)
	}
	h := m.listHeight()
	start := 0
	if l.cursor >= h {
		start = l.cursor - h + 1
	}
	end := min(start+h, len(l.visible))
	for v := start; v < end; v++ {
		prefix := "  "
		if v == l.cursor {
			prefix = "> "
		}
		lines = append(lines, prefix+l.items[l.visible[v]])
	}
	return lines
}

func (m Model) inputView() []string {
	lines := wrap(string(m.input)+"_", max(m.width, 1))
	// Show the end of the input, where the cursor is.
	if h := m.bodyHeight(); len(lines) > h {
		lines = lines[len(lines)-h:]
	}
	return lines
}

func (m Model) outputView() []string {
	lines := m.outputLines()
	start := clamp(m.scroll, 0, len(lines))
	end := min(start+m.bodyHeight(), len(lines))
	return lines[start:end]
}

// wrap splits s into lines of at most width runes.
func wrap(s string, width int) []string {
	var ret []string
	for line := range strings.SplitSeq(strings.ReplaceAll(s, "\t", "    "), "\n") {
		r := []rune(line)
		for len(r) > width {
			ret = append(ret, string(r[:width]))
			r = r[width:]
		}
		ret = append(ret, string(r))
	}
	return ret
}

func truncate(s string, width int) string {
	if r := []rune(s); len(r) > width && width > 0 {
		return string(r[:width])
	}
	return s
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
