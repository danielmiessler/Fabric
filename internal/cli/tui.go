package cli

import (
	"context"
	"fmt"

	"github.com/danielmiessler/fabric/internal/core"
	"github.com/danielmiessler/fabric/internal/domain"
	"github.com/danielmiessler/fabric/internal/i18n"
	"github.com/danielmiessler/fabric/internal/plugins/ai"
	"github.com/danielmiessler/fabric/internal/tui"
)

// runTUI starts the terminal UI. Tests replace it, because tui.Run needs a terminal.
var runTUI = tui.Run

// validateTUIFlags returns an error for a flag that the TUI does not use.
// Each run shows the reply in the output tab only.
func validateTUIFlags(flags *Flags) error {
	unsupported := []struct {
		set  bool
		name string
	}{
		{flags.Output != "", "--output"},
		{flags.Copy, "--copy"},
		{flags.Notification, "--notification"},
		{flags.Workflow != "", "--workflow"},
		{flags.PrintPrompt, "--print-prompt"},
	}
	for _, f := range unsupported {
		if f.set {
			return fmt.Errorf(i18n.T("tui_unsupported_flag"), f.name)
		}
	}
	return nil
}

// handleTUI starts the terminal UI when --tui is set. The text of
// --transcribe-file, --readability and the tools (for example -y) is the
// start input. It returns handled = true when the TUI ran and the caller
// must exit.
func handleTUI(currentFlags *Flags, registry *core.PluginRegistry, messageTools string) (handled bool, err error) {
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
	if messageTools != "" {
		flags.AppendMessage(messageTools)
	}
	err = runTUI(tui.Config{
		Patterns: patterns,
		Models:   tuiModelOptions(models),
		Pattern:  flags.Pattern,
		Model:    model,
		Input:    flags.Message,
		Send: func(ctx context.Context, req tui.Request, updates chan domain.StreamUpdate) error {
			return sendTUIRequest(ctx, flags, registry, req, updates)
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

// sendTUIRequest runs one TUI request through the same chatter as a normal
// CLI run. The other flags of the command line, such as --temperature,
// --session or -v, apply too. The chatter does not print the reply. It sends
// the stream updates to updates.
func sendTUIRequest(ctx context.Context, flags Flags, registry *core.PluginRegistry, req tui.Request, updates chan domain.StreamUpdate) error {
	flags.Pattern = req.Pattern
	flags.Vendor = req.Vendor
	flags.Model = req.Model
	flags.Message = req.Input
	flags.Stream = true

	chatter, chatReq, opts, err := prepareChat(&flags, registry, "fabric --tui")
	if err != nil {
		return err
	}
	opts.UpdateChan = updates
	opts.Quiet = true
	_, err = chatter.Send(ctx, chatReq, opts)
	return err
}
