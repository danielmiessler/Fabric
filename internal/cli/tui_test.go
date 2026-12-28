package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/danielmiessler/fabric/internal/chat"
	"github.com/danielmiessler/fabric/internal/core"
	"github.com/danielmiessler/fabric/internal/domain"
	"github.com/danielmiessler/fabric/internal/plugins"
	"github.com/danielmiessler/fabric/internal/plugins/ai"
	"github.com/danielmiessler/fabric/internal/plugins/db/fsdb"
	"github.com/danielmiessler/fabric/internal/tools"
	langtool "github.com/danielmiessler/fabric/internal/tools/lang"
	"github.com/danielmiessler/fabric/internal/tui"
)

// tuiTestVendor streams a fixed reply and records the request.
type tuiTestVendor struct {
	name     string
	models   []string
	chunks   []string
	gotModel string
	gotMsgs  []*chat.ChatCompletionMessage
}

func (v *tuiTestVendor) GetName() string                              { return v.name }
func (v *tuiTestVendor) GetSetupDescription() string                  { return v.name }
func (v *tuiTestVendor) IsConfigured() bool                           { return true }
func (v *tuiTestVendor) Configure() error                             { return nil }
func (v *tuiTestVendor) Setup() error                                 { return nil }
func (v *tuiTestVendor) SetupFillEnvFileContent(*bytes.Buffer)        {}
func (v *tuiTestVendor) ListModels(context.Context) ([]string, error) { return v.models, nil }
func (v *tuiTestVendor) NeedsRawMode(string) bool                     { return false }

func (v *tuiTestVendor) SendStream(_ context.Context, msgs []*chat.ChatCompletionMessage, opts *domain.ChatOptions, ch chan domain.StreamUpdate) error {
	defer close(ch)
	v.gotModel = opts.Model
	v.gotMsgs = msgs
	for _, c := range v.chunks {
		ch <- domain.StreamUpdate{Type: domain.StreamTypeContent, Content: c}
	}
	ch <- domain.StreamUpdate{Type: domain.StreamTypeUsage, Usage: &domain.UsageMetadata{TotalTokens: 1}}
	return nil
}

func (v *tuiTestVendor) Send(context.Context, []*chat.ChatCompletionMessage, *domain.ChatOptions) (string, error) {
	return strings.Join(v.chunks, ""), nil
}

func newTUITestRegistry(t *testing.T, vendor *tuiTestVendor) *core.PluginRegistry {
	t.Helper()
	db := fsdb.NewDb(t.TempDir())
	must(t, os.WriteFile(db.EnvFilePath, nil, 0o644))
	must(t, db.Configure())
	for _, name := range []string{"summarize", "extract_wisdom"} {
		dir := filepath.Join(db.Patterns.Dir, name)
		must(t, os.MkdirAll(dir, 0o755))
		must(t, os.WriteFile(filepath.Join(dir, db.Patterns.SystemPatternFile), []byte("PATTERN "+name), 0o644))
	}

	vm := ai.NewVendorsManager()
	vm.AddVendors(vendor)
	return &core.PluginRegistry{
		Db:            db,
		VendorManager: vm,
		Language:      langtool.NewLanguage(),
		Defaults: &tools.Defaults{
			PluginBase:         &plugins.PluginBase{},
			Vendor:             &plugins.Setting{Value: vendor.name},
			Model:              &plugins.SetupQuestion{Setting: &plugins.Setting{Value: vendor.models[0]}},
			ModelContextLength: &plugins.SetupQuestion{Setting: &plugins.Setting{Value: "0"}},
		},
	}
}

func TestHandleTUINotSet(t *testing.T) {
	handled, err := handleTUI(&Flags{}, nil, "")
	if handled || err != nil {
		t.Fatalf("got handled=%v err=%v, want false, nil", handled, err)
	}
}

func TestHandleTUI(t *testing.T) {
	vendor := &tuiTestVendor{
		name:   "TestVendor",
		models: []string{"model-a", "model-b"},
		// The second chunk ends in the middle of an escape sequence.
		chunks: []string{"Hello \x1b[3", "1mworld\x1b[0m\r\n", "\x1b]52;c;ZXZpbA==\x07done"},
	}
	registry := newTUITestRegistry(t, vendor)

	var cfg tui.Config
	oldRun := runTUI
	runTUI = func(c tui.Config) error {
		cfg = c
		return nil
	}
	t.Cleanup(func() { runTUI = oldRun })

	handled, err := handleTUI(&Flags{TUI: true, Pattern: "summarize", Message: "piped text"}, registry, "tool text")
	if !handled || err != nil {
		t.Fatalf("got handled=%v err=%v, want true, nil", handled, err)
	}

	if strings.Join(cfg.Patterns, ",") != "extract_wisdom,summarize" {
		t.Errorf("Patterns = %v", cfg.Patterns)
	}
	wantModels := []tui.ModelOption{{Vendor: "TestVendor", Model: "model-a"}, {Vendor: "TestVendor", Model: "model-b"}}
	if len(cfg.Models) != 2 || cfg.Models[0] != wantModels[0] || cfg.Models[1] != wantModels[1] {
		t.Errorf("Models = %v, want %v", cfg.Models, wantModels)
	}
	if cfg.Pattern != "summarize" || cfg.Input != "piped text\ntool text" {
		t.Errorf("Pattern = %q, Input = %q", cfg.Pattern, cfg.Input)
	}
	// With no -m flag, the TUI starts on the default model.
	if cfg.Model != wantModels[0] {
		t.Errorf("Model = %v, want %v", cfg.Model, wantModels[0])
	}

	var out strings.Builder
	updates := make(chan domain.StreamUpdate)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for u := range updates {
			if u.Type == domain.StreamTypeContent {
				out.WriteString(u.Content)
			}
		}
	}()
	printed := captureStdout(t, func() {
		err = cfg.Send(context.Background(), tui.Request{
			ModelOption: tui.ModelOption{Vendor: "TestVendor", Model: "model-b"}, Pattern: "extract_wisdom", Input: "the input",
		}, updates)
	})
	close(updates)
	<-done
	must(t, err)

	// The TUI removes control sequences. Here the stream is raw.
	if got, want := out.String(), strings.Join(vendor.chunks, ""); got != want {
		t.Errorf("streamed output = %q, want %q", got, want)
	}
	if len(printed) != 0 {
		t.Errorf("Send printed to stdout: %q", printed)
	}
	if vendor.gotModel != "model-b" {
		t.Errorf("vendor got model %q, want model-b", vendor.gotModel)
	}
	var sent strings.Builder
	for _, m := range vendor.gotMsgs {
		sent.WriteString(m.Content)
	}
	if !strings.Contains(sent.String(), "PATTERN extract_wisdom") || !strings.Contains(sent.String(), "the input") {
		t.Errorf("vendor messages do not contain the pattern and the input: %q", sent.String())
	}
}

func TestHandleTUIWithModelFlag(t *testing.T) {
	registry := newTUITestRegistry(t, &tuiTestVendor{name: "TestVendor", models: []string{"model-a", "model-b"}})
	var cfg tui.Config
	oldRun := runTUI
	runTUI = func(c tui.Config) error { cfg = c; return nil }
	t.Cleanup(func() { runTUI = oldRun })

	_, err := handleTUI(&Flags{TUI: true, Vendor: "TestVendor", Model: "model-b"}, registry, "")
	must(t, err)
	if cfg.Model != (tui.ModelOption{Vendor: "TestVendor", Model: "model-b"}) {
		t.Errorf("Model = %v", cfg.Model)
	}
}

func TestValidateTUIFlags(t *testing.T) {
	if err := validateTUIFlags(&Flags{TUI: true, Pattern: "summarize", YouTube: "https://youtu.be/x"}); err != nil {
		t.Errorf("valid flags: %v", err)
	}
	for _, f := range []*Flags{
		{TUI: true, Output: "out.md"},
		{TUI: true, Copy: true},
		{TUI: true, Notification: true},
		{TUI: true, Workflow: "w"},
		{TUI: true, PrintPrompt: true},
	} {
		if err := validateTUIFlags(f); err == nil {
			t.Errorf("no error for %+v", f)
		}
	}
}

// With --tui, the tool text goes to the TUI input. The tools do not print it
// and exit, even with no pattern.
func TestTUIIsChatRequest(t *testing.T) {
	if !(&Flags{TUI: true}).IsChatRequest() {
		t.Error("--tui is not a chat request")
	}
}
