// Package tui is a small terminal UI for Fabric, started with `fabric --tui`.
//
// The screen shows one tab at a time: patterns, models, input and output.
// The user picks a pattern and a model, types or pastes the input, and runs
// the pattern. The output tab shows the reply while the model streams it.
//
// The caller gives the pattern names, the models and a Send function in
// Config. This keeps the model and update logic easy to test.
package tui

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/danielmiessler/fabric/internal/domain"
	"github.com/danielmiessler/fabric/internal/i18n"
)

// Tab identifies one of the four tabs.
type Tab int

const (
	TabPatterns Tab = iota
	TabModels
	TabInput
	TabOutput
	tabCount
)

var tabKeys = [tabCount]string{"tui_tab_patterns", "tui_tab_models", "tui_tab_input", "tui_tab_output"}

func (t Tab) String() string { return i18n.T(tabKeys[t]) }

// ModelOption is one model that a vendor offers.
type ModelOption struct {
	Vendor string
	Model  string
}

// String returns the vendor|model text. An empty model shows the vendor only,
// and an empty vendor shows the model only.
func (m ModelOption) String() string {
	switch {
	case m.Model == "":
		return m.Vendor
	case m.Vendor == "":
		return m.Model
	}
	return m.Vendor + "|" + m.Model
}

// Request is one run of a pattern.
type Request struct {
	ModelOption
	Pattern string
	Input   string
}

// SendFunc runs a request. It sends the parts of the reply to updates while
// the model streams them. It must stop when ctx is canceled. It must return
// each error, because the status line shows it, and it must not write to
// updates after it returns. It must not close updates. An empty Request
// Model means the default model of Fabric, and an empty Pattern means that
// the input is the whole request. It returns the vendor and model that ran,
// so that the done status names the model that was used.
type SendFunc func(ctx context.Context, req Request, updates chan<- domain.StreamUpdate) (ModelOption, error)

// runResult is the end of a run: the model that ran and the error, if any.
type runResult struct {
	used ModelOption
	err  error
}

// tuiMaxInputLines is the most lines that the input widget keeps. The value
// matches maxLines in the textarea package, which does not export it.
const tuiMaxInputLines = 10000

// Config holds what the TUI needs from Fabric.
type Config struct {
	Patterns []string
	Models   []ModelOption
	// Pattern, Model and Input are the start values, for example from the
	// command-line flags or from stdin. All are optional.
	Pattern string
	Model   ModelOption
	Input   string
	// Default is the model that the cursor starts on when Model is empty.
	// A run with an empty Model uses the default of Fabric.
	Default ModelOption
	// Extra is true when the command line adds other content, such as
	// attachments, a context or a session. A run may then have no input.
	Extra bool
	// Notice is shown at the start, for example a model list that could not
	// be read. It is optional.
	Notice string
	// Send is required. It runs a request.
	Send SendFunc
}

type patternItem string

func (p patternItem) FilterValue() string { return p.Title() }
func (p patternItem) Title() string {
	if p == "" {
		return i18n.T("tui_none_pattern")
	}
	return cleanText(string(p))
}
func (p patternItem) Description() string { return "" }

type modelItem struct{ ModelOption }

func (m modelItem) FilterValue() string { return m.Title() }
func (m modelItem) Title() string {
	if m.ModelOption == (ModelOption{}) {
		return i18n.T("tui_default_model")
	}
	return cleanText(m.String())
}
func (m modelItem) Description() string { return "" }

// listMsg is a message for the list of one tab. The two lists send the same
// message types, so the tab tells Update which list gets the message.
type listMsg struct {
	tab Tab
	msg tea.Msg
}

// doneMsg ends a run.
type doneMsg struct{ res runResult }

// Model is the Bubble Tea model of the TUI.
type Model struct {
	cfg Config

	focus    Tab
	patterns list.Model
	models   list.Model
	input    textarea.Model
	output   viewport.Model

	pattern string
	model   ModelOption

	// inputText is the start input with its tabs. inputShown is the start
	// input as the widget shows it. An unedited input is sent as inputText.
	inputText  string
	inputShown string

	text      string // the sanitized reply
	held      string // an escape sequence that is not complete yet
	running   bool
	canceling bool   // a cancel was asked, and the run has not ended yet
	runName   string // the pattern label of the run, for the done status
	cancel    context.CancelFunc
	updates   chan domain.StreamUpdate
	errc      chan runResult
	status    string
	width     int
	height    int
}

// New returns the start state of the TUI.
func New(cfg Config) Model {
	// The first item of a non-empty list means "no pattern" or "default model".
	var patterns, models []list.Item
	if len(cfg.Patterns) > 0 {
		patterns = append(patterns, patternItem(""))
	}
	for _, p := range cfg.Patterns {
		patterns = append(patterns, patternItem(p))
	}
	if len(cfg.Models) > 0 {
		models = append(models, modelItem{})
	}
	for _, opt := range cfg.Models {
		models = append(models, modelItem{opt})
	}

	input := textarea.New()
	input.ShowLineNumbers = false
	input.Prompt = ""
	input.MaxHeight = 0
	input.MaxWidth = 0
	input.Placeholder = i18n.T("tui_input_placeholder")
	input.SetValue(markTabs(lineFeeds(cfg.Input)))
	lost := strings.Count(lineFeeds(cfg.Input), "\n")+1 > tuiMaxInputLines

	output := viewport.New()
	output.SoftWrap = true

	m := Model{
		cfg:        cfg,
		patterns:   newList(TabPatterns, patterns),
		models:     newList(TabModels, models),
		input:      input,
		output:     output,
		pattern:    cfg.Pattern,
		model:      cfg.Model,
		inputText:  lineFeeds(cfg.Input),
		inputShown: input.Value(),
		width:      80,
		height:     24,
	}
	if cfg.Notice != "" {
		// As for a run error: the status line shows the first line, and the output tab the rest.
		msg := displayText(cfg.Notice)
		first, _, _ := strings.Cut(msg, "\n")
		m.status = first
		m.appendOutput(msg + "\n")
	}
	for i, it := range m.patterns.Items() {
		if p, ok := it.(patternItem); ok && string(p) == cfg.Pattern {
			m.patterns.Select(i)
			break
		}
	}
	start := cfg.Model
	if start == (ModelOption{}) {
		start = cfg.Default
	}
	for i, it := range m.models.Items() {
		if opt, ok := it.(modelItem); ok && sameModel(opt.ModelOption, start) {
			m.models.Select(i)
			break
		}
	}
	if lost {
		// The widget kept only the first lines, so only those are sent.
		m.inputText = unmarkTabs(m.inputShown)
		m.status = i18n.T("tui_status_input_limit")
	}
	m.resize()
	return m
}

// sameModel reports whether opt is want. Names are not case sensitive. An
// empty want.Vendor matches any vendor.
func sameModel(opt, want ModelOption) bool {
	return strings.EqualFold(opt.Model, want.Model) &&
		(want.Vendor == "" || strings.EqualFold(opt.Vendor, want.Vendor))
}

// lineFeeds changes Windows line ends to line feeds. The input widget shows
// a carriage return as an empty line.
func lineFeeds(s string) string {
	return strings.ReplaceAll(s, "\r\n", "\n")
}

// tabMark stands in for a tab in the input widget, because the widget turns
// every tab into four spaces. It is shown as an arrow and read back as a tab.
// ponytail: a typed U+E000 is also read back as a tab. Drop it on input if that matters.
const tabMark = '\uE000'

func markTabs(s string) string { return strings.ReplaceAll(s, "\t", string(tabMark)) }

func unmarkTabs(s string) string { return strings.ReplaceAll(s, string(tabMark), "\t") }

// newDelegate returns the item delegate for a light or dark background.
func newDelegate(isDark bool) list.DefaultDelegate {
	d := list.NewDefaultDelegate()
	d.ShowDescription = false
	d.SetHeight(1)
	d.SetSpacing(0)
	d.Styles = list.NewDefaultItemStyles(isDark)
	return d
}

func newList(tab Tab, items []list.Item) list.Model {
	l := list.New(items, newDelegate(true), 0, 0)
	l.Title = tab.String()
	l.SetShowStatusBar(false)
	l.SetShowHelp(false)
	l.DisableQuitKeybindings()
	l.FilterInput.Prompt = i18n.T("tui_filter_prompt")
	return l
}

// Run starts the TUI and blocks until the user quits.
func Run(cfg Config) error {
	_, err := tea.NewProgram(New(cfg)).Run()
	return err
}

// Init asks the terminal for its background color, so that the colors fit a light or dark screen.
func (m Model) Init() tea.Cmd { return tea.RequestBackgroundColor }

// Update handles one message and returns the new state.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.resize()
		return m, nil
	case tea.BackgroundColorMsg:
		m.applyTheme(msg.IsDark())
		return m, nil
	case domain.StreamUpdate:
		return m.handleStream(msg)
	case doneMsg:
		return m.finishRun(msg.res)
	case tea.PasteMsg:
		if m.focus == TabInput {
			msg.Content = markTabs(msg.Content)
		}
		return m, m.updateFocused(msg)
	case listMsg:
		var cmd tea.Cmd
		switch msg.tab {
		case TabPatterns:
			m.patterns, cmd = m.patterns.Update(msg.msg)
		case TabModels:
			m.models, cmd = m.models.Update(msg.msg)
		}
		return m, forList(msg.tab, cmd)
	case tea.KeyPressMsg:
		return m.handleKey(msg)
	}
	return m, m.updateFocused(msg)
}

// handleStream shows one stream update. It removes terminal control
// sequences and keeps an escape sequence that is not complete until the next
// update.
func (m Model) handleStream(u domain.StreamUpdate) (tea.Model, tea.Cmd) {
	if u.Type == domain.StreamTypeContent {
		var done string
		done, m.held = domain.SplitOpenEscape(m.held + u.Content)
		m.appendOutput(cleanText(done))
	}
	return m, m.waitForStream()
}

func (m Model) finishRun(res runResult) (tea.Model, tea.Cmd) {
	// A sequence that the stream did not finish is not text. Its bytes (for
	// example "[3" after a cut ESC) would show on the screen if it were kept.
	m.held = ""
	m.running = false
	m.canceling = false
	m.cancel()
	m.cancel, m.updates, m.errc = nil, nil, nil
	err := res.err
	switch {
	case err == nil:
		m.status = fmt.Sprintf(i18n.T("tui_status_done_run"), m.runName, modelText(res.used))
	case errors.Is(err, context.Canceled):
		m.status = i18n.T("tui_status_canceled")
	default:
		// The status line shows the first line of the error. The output
		// tab shows all of it.
		msg := displayText(err.Error())
		first, _, _ := strings.Cut(msg, "\n")
		m.status = fmt.Sprintf(i18n.T("tui_status_error"), first)
		m.appendOutput("\n" + msg + "\n")
	}
	return m, nil
}

func (m Model) handleKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c":
		// A second ctrl+c quits, also when the run does not stop.
		if m.running && !m.canceling {
			m.cancelRun()
			return m, nil
		}
		return m, tea.Quit
	case "esc":
		if m.running && !m.canceling {
			m.cancelRun()
			return m, nil
		}
	case "tab":
		cmd := m.setFocus((m.focus + 1) % tabCount)
		return m, cmd
	case "shift+tab":
		cmd := m.setFocus((m.focus + tabCount - 1) % tabCount)
		return m, cmd
	case "ctrl+s":
		return m.startRun()
	case "enter":
		if next, cmd, ok := m.choose(); ok {
			return next, cmd
		}
	case "home":
		if m.focus == TabOutput {
			m.output.GotoTop()
			return m, nil
		}
	case "end":
		if m.focus == TabOutput {
			m.output.GotoBottom()
			return m, nil
		}
	}
	return m, m.updateFocused(msg)
}

// choose takes the item under the cursor on the pattern or model tab. The
// third result is false when enter is not a choice, for example while the
// user types a filter. The list then handles enter.
func (m Model) choose() (tea.Model, tea.Cmd, bool) {
	switch {
	case m.focus == TabPatterns && m.patterns.FilterState() != list.Filtering:
		if item, ok := m.patterns.SelectedItem().(patternItem); ok {
			m.pattern = string(item)
			cmd := m.setFocus(TabModels)
			return m, cmd, true
		}
		return m, nil, true
	case m.focus == TabModels && m.models.FilterState() != list.Filtering:
		if item, ok := m.models.SelectedItem().(modelItem); ok {
			m.model = item.ModelOption
			// The default item keeps the vendor of -V, so the run goes to that vendor.
			if m.model == (ModelOption{}) {
				m.model.Vendor = m.cfg.Model.Vendor
			}
			cmd := m.setFocus(TabInput)
			return m, cmd, true
		}
		return m, nil, true
	}
	return m, nil, false
}

// updateFocused sends msg to the widget of the focused tab.
func (m *Model) updateFocused(msg tea.Msg) (cmd tea.Cmd) {
	switch m.focus {
	case TabPatterns:
		m.patterns, cmd = m.patterns.Update(msg)
		cmd = forList(TabPatterns, cmd)
	case TabModels:
		m.models, cmd = m.models.Update(msg)
		cmd = forList(TabModels, cmd)
	case TabInput:
		m.input, cmd = m.input.Update(msg)
		if m.input.LineCount() >= tuiMaxInputLines {
			m.status = i18n.T("tui_status_input_limit")
		}
	case TabOutput:
		m.output, cmd = m.output.Update(msg)
	}
	return cmd
}

// forList wraps the messages of cmd in listMsg, so that they go back to the
// list of tab.
func forList(tab Tab, cmd tea.Cmd) tea.Cmd {
	if cmd == nil {
		return nil
	}
	return func() tea.Msg {
		msg := cmd()
		switch msg := msg.(type) {
		case nil:
			return nil
		case tea.BatchMsg:
			cmds := make(tea.BatchMsg, len(msg))
			for i, c := range msg {
				cmds[i] = forList(tab, c)
			}
			return cmds
		}
		return listMsg{tab: tab, msg: msg}
	}
}

func (m *Model) setFocus(t Tab) tea.Cmd {
	m.focus = t
	if t == TabInput {
		return m.input.Focus()
	}
	m.input.Blur()
	return nil
}

// startRun sends the request. It does nothing while a request runs.
func (m Model) startRun() (tea.Model, tea.Cmd) {
	if m.running {
		return m, nil
	}
	text := m.input.Value()
	if text == m.inputShown {
		text = m.inputText
	} else {
		text = unmarkTabs(text)
	}
	input := strings.TrimSpace(lineFeeds(text))
	if m.pattern == "" && input == "" && !m.cfg.Extra {
		m.status = i18n.T("tui_status_need_input")
		return m, nil
	}

	ctx, cancel := context.WithCancel(context.Background())
	updates := make(chan domain.StreamUpdate, 64)
	errc := make(chan runResult, 1)
	req := Request{ModelOption: m.model, Pattern: m.pattern, Input: input}
	send := m.cfg.Send
	go func() {
		used, err := callSend(ctx, send, req, updates)
		// Only the user cancels this context, and only before the run ends.
		// A cancel shows as canceled, even when the vendor returned nil or
		// another error. A run that was not canceled keeps its own result.
		if ctx.Err() != nil {
			err = ctx.Err()
		}
		errc <- runResult{used: used, err: err}
		close(updates)
	}()

	m.text, m.held = "", ""
	m.output.SetContent("")
	m.output.GotoTop()
	m.running = true
	m.cancel, m.updates, m.errc = cancel, updates, errc
	m.runName = m.patternLabel()
	m.status = fmt.Sprintf(i18n.T("tui_status_running"), m.runName, m.modelLabel())
	m.setFocus(TabOutput)
	return m, m.waitForStream()
}

// callSend runs send. A panic becomes an error, so the terminal stays usable.
func callSend(ctx context.Context, send SendFunc, req Request, updates chan domain.StreamUpdate) (used ModelOption, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf(i18n.T("tui_status_panic"), r)
		}
	}()
	return send(ctx, req, updates)
}

func (m *Model) cancelRun() {
	m.canceling = true
	m.cancel()
	m.status = i18n.T("tui_status_canceling")
}

// waitForStream returns a command that reads the next stream update. After
// the last update, it returns the result of the run. The updates that are
// already waiting are joined into one update, so that the output is drawn
// once for them. The TUI shows only text, so other updates in that group
// are not needed.
func (m Model) waitForStream() tea.Cmd {
	updates, errc := m.updates, m.errc
	return func() tea.Msg {
		u, ok := <-updates
		if !ok {
			return doneMsg{res: <-errc}
		}
		for u.Type == domain.StreamTypeContent {
			select {
			case next, ok := <-updates:
				if !ok || next.Type != domain.StreamTypeContent {
					return u
				}
				u.Content += next.Content
			default:
				return u
			}
		}
		return u
	}
}

// appendOutput adds s to the output. When the output shows its last line,
// it keeps the last line on the screen.
func (m *Model) appendOutput(s string) {
	if s == "" {
		return
	}
	follow := m.output.AtBottom()
	m.text += s
	m.output.SetContent(m.text)
	if follow {
		m.output.GotoBottom()
	}
}

var cleanReplacer = strings.NewReplacer("\r", "", "\t", "    ")

// cleanText removes all escape sequences and control characters, except
// newline, so that model output cannot change the layout. It changes tabs to
// spaces, because a tab has no fixed width.
func cleanText(s string) string {
	return cleanReplacer.Replace(domain.RemoveStyleSequences(domain.SanitizeTerminalOutput(s)))
}

// urlUserInfo matches the user name and password of a URL, for example
// http://user:password@host.
var urlUserInfo = regexp.MustCompile(`([a-zA-Z][a-zA-Z0-9+.-]*://)[^\s/@]+@`)

// displayText prepares an error or a notice for the screen. It hides the
// user name and password of any URL in it, because a provider error can
// contain the request URL.
func displayText(s string) string {
	return cleanText(urlUserInfo.ReplaceAllString(s, "${1}***@"))
}

// patternLabel and modelLabel return the names as they are shown. The names
// are cleaned, so that a name cannot change the terminal.
func (m Model) patternLabel() string {
	if m.pattern == "" {
		return "-"
	}
	return cleanText(m.pattern)
}

func (m Model) modelLabel() string { return modelText(m.model) }

// modelText returns the model as it is shown. An empty model is the default.
func modelText(opt ModelOption) string {
	if s := opt.String(); s != "" {
		return cleanText(s)
	}
	return i18n.T("tui_default_model")
}

// applyTheme sets the colors of the lists and the input for a light or dark background.
func (m *Model) applyTheme(isDark bool) {
	for _, l := range []*list.Model{&m.patterns, &m.models} {
		l.SetDelegate(newDelegate(isDark))
		l.Styles = list.DefaultStyles(isDark)
		l.FilterInput.SetStyles(l.Styles.Filter)
	}
	m.input.SetStyles(textarea.DefaultStyles(isDark))
}

// Layout: one header line, one tab line, the body, one status line and one
// help line.
const chromeLines = 4

func (m Model) bodyHeight() int { return max(m.height-chromeLines, 1) }

func (m *Model) resize() {
	w, h := max(m.width, 1), m.bodyHeight()
	m.patterns.SetSize(w, h)
	m.models.SetSize(w, h)
	m.input.SetWidth(w)
	m.input.SetHeight(h)
	follow := m.output.AtBottom()
	m.output.SetWidth(w)
	m.output.SetHeight(h)
	if follow {
		m.output.GotoBottom()
	}
}

var (
	activeTabStyle = lipgloss.NewStyle().Bold(true).Reverse(true).Padding(0, 1)
	tabStyle       = lipgloss.NewStyle().Padding(0, 1)
)

// View draws the screen.
func (m Model) View() tea.View {
	w, h := max(m.width, 1), m.bodyHeight()
	line := lipgloss.NewStyle().MaxWidth(w)

	tabs := make([]string, 0, tabCount)
	for t := range tabCount {
		if t == m.focus {
			tabs = append(tabs, activeTabStyle.Render(t.String()))
		} else {
			tabs = append(tabs, tabStyle.Render(t.String()))
		}
	}

	var body string
	switch m.focus {
	case TabPatterns:
		body = listView(m.patterns, "tui_no_patterns")
	case TabModels:
		body = listView(m.models, "tui_no_models")
	case TabInput:
		body = strings.ReplaceAll(m.input.View(), string(tabMark), "→")
	case TabOutput:
		body = m.output.View()
	}
	body = lipgloss.NewStyle().MaxWidth(w).Height(h).MaxHeight(h).Render(body)

	v := tea.NewView(strings.Join([]string{
		line.Render(fmt.Sprintf(i18n.T("tui_header"), m.patternLabel(), m.modelLabel())),
		line.Render(lipgloss.JoinHorizontal(lipgloss.Top, tabs...)),
		body,
		line.Render(m.status),
		line.Render(m.help()),
	}, "\n"))
	v.AltScreen = true
	return v
}

// listView draws l, or the message emptyKey when l has no items.
func listView(l list.Model, emptyKey string) string {
	if len(l.Items()) == 0 {
		return i18n.T(emptyKey)
	}
	return l.View()
}

func (m Model) help() string {
	var tab string
	switch m.focus {
	case TabPatterns, TabModels:
		tab = i18n.T("tui_help_list")
	case TabInput:
		tab = i18n.T("tui_help_input")
	case TabOutput:
		tab = i18n.T("tui_help_output")
	}
	if m.running {
		return tab + "  " + i18n.T("tui_help_running")
	}
	return tab + "  " + i18n.T("tui_help_idle")
}
