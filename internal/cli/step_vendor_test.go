package cli

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/danielmiessler/fabric/internal/chat"
	"github.com/danielmiessler/fabric/internal/core"
	"github.com/danielmiessler/fabric/internal/domain"
	"github.com/danielmiessler/fabric/internal/plugins"
	"github.com/danielmiessler/fabric/internal/plugins/ai"
	"github.com/danielmiessler/fabric/internal/plugins/ai/dryrun"
	"github.com/danielmiessler/fabric/internal/plugins/db/fsdb"
	"github.com/danielmiessler/fabric/internal/tools"
)

// stepVendor records each input and model. Set firstReply to give the first step a different reply.
type stepVendor struct {
	*dryrun.Client
	reply       string
	firstReply  string
	providerErr error
	inputs      []string
	models      []string
	modelList   []string
}

func (v *stepVendor) Send(_ context.Context, msgs []*chat.ChatCompletionMessage, opts *domain.ChatOptions) (string, error) {
	v.models = append(v.models, opts.Model)
	v.inputs = append(v.inputs, msgs[len(msgs)-1].Content)
	if len(v.inputs) == 1 && v.firstReply != "" {
		return v.firstReply, nil
	}
	return v.reply, v.providerErr
}

// ListModels returns modelList when the test sets it.
func (v *stepVendor) ListModels(ctx context.Context) ([]string, error) {
	if v.modelList != nil {
		return v.modelList, nil
	}
	return v.Client.ListModels(ctx)
}

// Send one character per update to split both fences.
func (v *stepVendor) SendStream(ctx context.Context, msgs []*chat.ChatCompletionMessage, opts *domain.ChatOptions, updates chan domain.StreamUpdate) error {
	defer close(updates)
	reply, err := v.Send(ctx, msgs, opts)
	for _, ch := range reply {
		updates <- domain.StreamUpdate{Type: domain.StreamTypeContent, Content: string(ch)}
	}
	if err != nil {
		updates <- domain.StreamUpdate{Type: domain.StreamTypeError, Content: err.Error()}
	}
	return err
}

// newStepRegistry makes a registry with vendor as the default vendor and a
// pattern for each step of wf.
func newStepRegistry(t *testing.T, vendor *stepVendor, wf *Workflow) *core.PluginRegistry {
	t.Helper()
	db := fsdb.NewDb(t.TempDir())
	for _, step := range wf.Steps {
		dir := filepath.Join(db.Patterns.Dir, step.Pattern)
		must(t, os.MkdirAll(dir, 0o755))
		must(t, os.WriteFile(filepath.Join(dir, "system.md"), []byte("Do the task."), 0o644))
	}
	vendors := ai.NewVendorsManager()
	vendors.AddVendors(vendor)
	return &core.PluginRegistry{
		Db:            db,
		VendorManager: vendors,
		Defaults: &tools.Defaults{
			PluginBase:         &plugins.PluginBase{},
			Vendor:             &plugins.Setting{Value: vendor.GetName()},
			Model:              &plugins.SetupQuestion{Setting: &plugins.Setting{Value: "test-model"}},
			ModelContextLength: &plugins.SetupQuestion{Setting: &plugins.Setting{Value: "0"}},
		},
	}
}
