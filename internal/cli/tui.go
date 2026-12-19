package cli

import (
	"context"
	"regexp"
	"strings"

	"github.com/danielmiessler/fabric/internal/core"
	"github.com/danielmiessler/fabric/internal/domain"
	"github.com/danielmiessler/fabric/internal/plugins/ai"
	"github.com/danielmiessler/fabric/internal/tui"
)

// runTUI starts the terminal UI. Tests replace it, because tui.Run needs a terminal.
var runTUI = tui.Run

// handleTUI starts the terminal UI when --tui is set.
// It returns handled = true when the TUI ran and the caller must exit.
func handleTUI(currentFlags *Flags, registry *core.PluginRegistry) (handled bool, err error) {
	if !currentFlags.TUI {
		return false, nil
	}

	var patterns []string
	if patterns, err = registry.Db.Patterns.GetNames(); err != nil {
		return true, err
	}

	var models *ai.VendorsModels
	if models, err = registry.VendorManager.GetModels(); err != nil {
		return true, err
	}

	model := tui.ModelOption{Vendor: currentFlags.Vendor, Model: currentFlags.Model}
	if model.Model == "" {
		model = tui.ModelOption{Vendor: registry.Defaults.Vendor.Value, Model: registry.Defaults.Model.Value}
	}

	flags := *currentFlags
	err = runTUI(tui.Config{
		Patterns: patterns,
		Models:   tuiModelOptions(models),
		Pattern:  currentFlags.Pattern,
		Model:    model,
		Input:    currentFlags.Message,
		Send: func(ctx context.Context, req tui.Request, onChunk func(string)) error {
			return sendTUIRequest(ctx, flags, registry, req, onChunk)
		},
	})
	return true, err
}

// tuiModelOptions lists the models of all vendors, in the order of --listmodels.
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
	return ret
}

// sendTUIRequest runs one TUI request through the same chatter as a
// normal CLI run. The other flags of the command line, such as
// --temperature, --session or -v, apply too. The chatter does not print the
// reply. It sends each part of the reply to onChunk.
func sendTUIRequest(ctx context.Context, flags Flags, registry *core.PluginRegistry, req tui.Request, onChunk func(string)) (err error) {
	flags.Pattern = req.Pattern
	flags.Vendor = req.Vendor
	flags.Model = req.Model
	flags.Message = req.Input
	applyPatternModel(&flags)

	var chatter *core.Chatter
	if chatter, err = registry.GetChatter(flags.Model, flags.ModelContextLength, flags.Vendor, true, flags.DryRun); err != nil {
		return
	}

	var chatReq *domain.ChatRequest
	if chatReq, err = flags.BuildChatRequest("fabric --tui"); err != nil {
		return
	}
	if chatReq.Language == "" {
		chatReq.Language = registry.Language.DefaultLanguage.Value
	}

	var opts *domain.ChatOptions
	if opts, err = flags.BuildChatOptions(); err != nil {
		return
	}
	updates := make(chan domain.StreamUpdate)
	opts.UpdateChan = updates
	opts.Quiet = true

	done := make(chan struct{})
	go func() {
		defer close(done)
		forwardStreamContent(updates, onChunk)
	}()

	_, err = chatter.Send(ctx, chatReq, opts)
	close(updates)
	<-done
	return
}

// tuiSGRSequence matches a color or style sequence. SanitizeTerminalOutput keeps
// these sequences, but the TUI draws plain text.
var tuiSGRSequence = regexp.MustCompile(`\x1b\[[0-9;:]*m`)

// tuiText removes all escape sequences and control characters, except tab
// and newline, so that model output cannot change the TUI layout.
func tuiText(s string) string {
	s = tuiSGRSequence.ReplaceAllString(domain.SanitizeTerminalOutput(s), "")
	return strings.ReplaceAll(s, "\r", "")
}

// forwardStreamContent sends the content of each stream update to onChunk.
// It removes terminal control sequences, as the chatter does for the CLI. It
// keeps an escape sequence that is not complete until the next update.
func forwardStreamContent(updates <-chan domain.StreamUpdate, onChunk func(string)) {
	held := ""
	for update := range updates {
		if update.Type != domain.StreamTypeContent {
			continue
		}
		var done string
		done, held = domain.SplitOpenEscape(held + update.Content)
		if s := tuiText(done); s != "" {
			onChunk(s)
		}
	}
	if s := tuiText(held); s != "" {
		onChunk(s)
	}
}
