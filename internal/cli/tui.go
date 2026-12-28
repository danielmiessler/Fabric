package cli

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/danielmiessler/fabric/internal/core"
	"github.com/danielmiessler/fabric/internal/domain"
	"github.com/danielmiessler/fabric/internal/i18n"
	debuglog "github.com/danielmiessler/fabric/internal/log"
	"github.com/danielmiessler/fabric/internal/plugins/ai"
	"github.com/danielmiessler/fabric/internal/plugins/db/fsdb"
	"github.com/danielmiessler/fabric/internal/plugins/template"
	"github.com/danielmiessler/fabric/internal/tui"
)

// runTUI starts the terminal UI. Tests replace it, because tui.Run needs a terminal.
var runTUI = tui.Run

// validateTUIFlags returns an error for a flag that the TUI does not use.
// Each run shows the reply in the output tab only. The TUI keeps the text in
// memory, so a flag that writes it elsewhere, or that changes the text after
// the vendor sends it, is refused. A flag in the YAML config file is refused
// too, because the flags do not show their source.
func validateTUIFlags(flags *Flags) error {
	unsupported := []struct {
		set  bool
		name string
	}{
		{flags.Output != "", "--output"},
		{flags.Copy, "--copy"},
		{flags.Notification, "--notification"},
		{flags.NotificationCommand != "", "--notification-command"},
		{flags.Workflow != "", "--workflow"},
		{flags.PrintPrompt, "--print-prompt"},
		{flags.ImageFile != "", "--image-file"},
		{flags.SuppressThink, "--suppress-think"},
		{flags.Extract, "--extract"},
		{flags.ExtractLast, "--extract-last"},
		{flags.ShowMetadata, "--show-metadata"},
		{flags.OutputSession, "--output-session"},
	}
	for _, f := range unsupported {
		if f.set {
			return fmt.Errorf(i18n.T("tui_unsupported_flag"), f.name)
		}
	}
	return nil
}

// tuiTerminalCheck checks the real terminal. Tests replace it, because the
// test process has no terminal.
var tuiTerminalCheck = func() error { return checkTUITerminal(os.Stdin, os.Stdout) }

// openTTY opens the controlling terminal. Tests replace it.
var openTTY = tea.OpenTTY

// checkTUITerminal returns an error when stdout is not a terminal, because a
// redirected output gets the screen codes. Piped stdin is allowed when there is
// a controlling terminal, because Bubble Tea reads the keys from it. Without
// one, the TUI would have no keys, so it is refused.
func checkTUITerminal(stdin, stdout *os.File) error {
	if !isTerminal(stdout) {
		return errors.New(i18n.T("tui_requires_terminal"))
	}
	if isTerminal(stdin) {
		return nil
	}
	in, out, err := openTTY()
	if err != nil {
		return errors.New(i18n.T("tui_requires_terminal"))
	}
	_ = in.Close()
	_ = out.Close()
	return nil
}

func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

// handleTUI starts the terminal UI when --tui is set. The text of
// --transcribe-file, --readability and the tools (for example -y) is the
// start input. The notices are shown in the TUI status line, not printed,
// so that they do not break the screen. It returns handled = true when the
// TUI was started. The caller must then exit, also when err is not nil.
func handleTUI(currentFlags *Flags, registry *core.PluginRegistry, messageTools string, notices ...string) (handled bool, err error) {
	if !currentFlags.TUI {
		return false, nil
	}

	// The TUI draws the screen, so nothing below may print over it. Vendor
	// failures become notices, and the extension commands run without a line.
	registry.VendorManager.Quiet = true
	template.SetExtensionQuiet(true)

	var patterns []string
	if patterns, err = registry.Db.Patterns.GetNames(); err != nil {
		return true, err
	}
	// A name that looks like a file path is read as a file, so it is not a pattern here.
	patterns = slices.DeleteFunc(patterns, fsdb.LooksLikePatternFilePath)

	// Without models the TUI still starts. It shows the errors in the status line.
	var models *ai.VendorsModels
	if models, err = registry.VendorManager.GetModels(); err != nil {
		notices = append(notices, err.Error())
		err = nil
	}
	if models != nil {
		notices = append(notices, models.Failures...)
	}
	// An unknown pattern is a notice, not an error. The TUI starts with no pattern.
	pattern := currentFlags.Pattern
	if pattern != "" && !fsdb.LooksLikePatternFilePath(pattern) && !slices.Contains(patterns, pattern) {
		notices = append(notices, fmt.Sprintf(i18n.T("tui_status_unknown_pattern"), pattern))
		pattern = ""
	}
	// An empty notice, such as a readability step that did not fail, is not shown.
	notices = slices.DeleteFunc(notices, func(s string) bool { return s == "" })
	options := tuiModelOptions(models)

	// With -m and no -V, a model that two vendors offer would go to one of them
	// with no message. Ask for the vendor instead.
	if currentFlags.Model != "" && currentFlags.Vendor == "" {
		if vendors := vendorsWithModel(options, currentFlags.Model); len(vendors) > 1 {
			return true, fmt.Errorf(i18n.T("tui_model_ambiguous"), currentFlags.Model, strings.Join(vendors, ", "))
		}
	}

	flags := *currentFlags
	if messageTools != "" {
		flags.AppendMessage(messageTools)
	}
	restoreLog, logPath, err := redirectDebugLog()
	if err != nil {
		return true, err
	}
	// The restore runs even if the TUI panics, so that stderr is not left on a log file.
	defer restoreLog()
	err = runTUI(tui.Config{
		Patterns: patterns,
		Models:   options,
		Pattern:  pattern,
		// An empty model is sent as it is, so that Fabric picks the vendor and model.
		Model:   tui.ModelOption{Vendor: currentFlags.Vendor, Model: currentFlags.Model},
		Default: tui.ModelOption{Vendor: registry.Defaults.Vendor.Value, Model: registry.Defaults.Model.Value},
		Input:   flags.Message,
		Extra:   len(flags.Attachments) > 0 || flags.Context != "" || flags.Session != "",
		Notice:  strings.Join(notices, "\n"),
		Send: func(ctx context.Context, req tui.Request, updates chan<- domain.StreamUpdate) error {
			return sendTUIRequest(ctx, flags, registry, req, updates)
		},
	})
	if logPath != "" {
		fmt.Fprintln(os.Stderr, fmt.Sprintf(i18n.T("tui_debug_log"), logPath))
	}
	return true, err
}

// redirectDebugLog sends debug output to a private file while the TUI owns
// the screen. Debug lines written to stderr would draw over the screen. The
// returned restore function puts stderr back. The path is empty when debug
// output is off, and then restore does nothing.
func redirectDebugLog() (restore func(), path string, err error) {
	restore = func() {}
	if debuglog.GetLevel() == debuglog.Off {
		return restore, "", nil
	}
	// os.CreateTemp makes the file readable by its owner only.
	f, err := os.CreateTemp("", "fabric-tui-debug-*.log")
	if err != nil {
		return restore, "", err
	}
	debuglog.SetOutput(f)
	restore = func() {
		debuglog.SetOutput(os.Stderr)
		_ = f.Close()
	}
	return restore, f.Name(), nil
}

// tuiModelOptions lists the models of all vendors, sorted by vendor and model,
// so that the list is the same at each start.
func tuiModelOptions(models *ai.VendorsModels) []tui.ModelOption {
	var ret []tui.ModelOption
	if models == nil {
		return ret
	}
	for _, group := range models.GroupsItems {
		for _, item := range group.Items {
			ret = append(ret, tui.ModelOption{Vendor: group.Group, Model: item})
		}
	}
	// The same case-insensitive order as PrintWithVendor. The vendor order
	// from the parallel model reads is not stable, so the list is sorted.
	slices.SortFunc(ret, func(a, b tui.ModelOption) int {
		return cmp.Or(
			cmp.Compare(strings.ToLower(a.Vendor), strings.ToLower(b.Vendor)),
			cmp.Compare(strings.ToLower(a.Model), strings.ToLower(b.Model)),
		)
	})
	return ret
}

// vendorsWithModel returns the vendors that offer model, in list order.
func vendorsWithModel(options []tui.ModelOption, model string) []string {
	var vendors []string
	for _, o := range options {
		if strings.EqualFold(o.Model, model) {
			vendors = append(vendors, o.Vendor)
		}
	}
	return vendors
}

// sendTUIRequest runs one TUI request through the same chatter as a normal
// CLI run. The other flags of the command line, such as --temperature,
// --session or -v, apply too. The chatter does not print the reply. It sends
// the stream updates to updates.
func sendTUIRequest(ctx context.Context, flags Flags, registry *core.PluginRegistry, req tui.Request, updates chan<- domain.StreamUpdate) error {
	// The pattern would write files, and a TTS model needs an audio file.
	// The TUI has no place for either.
	if req.Pattern == "create_coding_feature" {
		return fmt.Errorf(i18n.T("tui_pattern_writes_files"), req.Pattern)
	}
	if isTTSModel(req.Model) {
		return fmt.Errorf(i18n.T("tui_tts_model"), req.Model)
	}

	flags.Pattern = req.Pattern
	flags.Vendor = req.Vendor
	flags.Model = req.Model
	flags.Message = req.Input
	flags.Stream = true

	chatter, chatReq, opts, err := prepareChat(ctx, &flags, registry, "fabric --tui")
	if err != nil {
		return err
	}
	opts.UpdateChan = updates
	opts.Quiet = true
	_, err = chatter.Send(ctx, chatReq, opts)
	return err
}
