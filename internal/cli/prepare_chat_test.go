package cli

import (
	"context"
	"testing"
)

// TG7: prepareChat applies FABRIC_MODEL_<PATTERN> only when no model is set.
func TestPrepareChatPatternModelOnlyWithoutModel(t *testing.T) {
	a := &tuiTestVendor{name: "VendorA", models: []string{"model-a"}}
	b := &tuiTestVendor{name: "VendorB", models: []string{"model-b"}}
	registry := newTUITestRegistry(t, a, b)
	t.Setenv("FABRIC_MODEL_SUMMARIZE", "VendorB|model-b")

	withoutModel := &Flags{Pattern: "summarize", Message: "x"}
	if _, _, _, err := prepareChat(context.Background(), withoutModel, registry, ""); err != nil {
		t.Fatal(err)
	}
	if withoutModel.Vendor != "VendorB" || withoutModel.Model != "model-b" {
		t.Errorf("no model: vendor = %q, model = %q, want VendorB and model-b", withoutModel.Vendor, withoutModel.Model)
	}

	withModel := &Flags{Pattern: "summarize", Vendor: "VendorA", Model: "model-a", Message: "x"}
	if _, _, _, err := prepareChat(context.Background(), withModel, registry, ""); err != nil {
		t.Fatal(err)
	}
	if withModel.Vendor != "VendorA" || withModel.Model != "model-a" {
		t.Errorf("model set: vendor = %q, model = %q, want VendorA and model-a", withModel.Vendor, withModel.Model)
	}
}

// TG7: the default language applies only when no language is set.
func TestPrepareChatDefaultLanguage(t *testing.T) {
	vendor := &tuiTestVendor{name: "TestVendor", models: []string{"model-a"}}
	registry := newTUITestRegistry(t, vendor)
	registry.Language.DefaultLanguage.Value = "de"

	_, req, _, err := prepareChat(context.Background(), &Flags{Vendor: "TestVendor", Model: "model-a", Message: "x"}, registry, "")
	if err != nil {
		t.Fatal(err)
	}
	if req.Language != "de" {
		t.Errorf("language = %q, want the default de", req.Language)
	}

	_, req, _, err = prepareChat(context.Background(), &Flags{Vendor: "TestVendor", Model: "model-a", Message: "x", Language: "fr"}, registry, "")
	if err != nil {
		t.Fatal(err)
	}
	if req.Language != "fr" {
		t.Errorf("language = %q, want fr from the flag", req.Language)
	}
}

// TG7: --dry-run builds the request but sends nothing to the vendor.
func TestPrepareChatDryRunSendsNothing(t *testing.T) {
	vendor := &tuiTestVendor{name: "TestVendor", models: []string{"model-a"}, chunks: []string{"reply"}}
	registry := newTUITestRegistry(t, vendor)

	chatter, req, opts, err := prepareChat(context.Background(), &Flags{Vendor: "TestVendor", Model: "model-a", Message: "x", DryRun: true}, registry, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = chatter.Send(context.Background(), req, opts); err != nil {
		t.Fatal(err)
	}
	if vendor.calls != 0 {
		t.Errorf("vendor calls = %d, want 0 with --dry-run", vendor.calls)
	}
}

// TG7: --vendor and --modelContextLength reach the chatter and the options.
func TestPrepareChatPassesVendorAndContextLength(t *testing.T) {
	a := &tuiTestVendor{name: "VendorA", models: []string{"model-a"}, chunks: []string{"a"}}
	b := &tuiTestVendor{name: "VendorB", models: []string{"model-b"}, chunks: []string{"b"}}
	registry := newTUITestRegistry(t, a, b)

	chatter, req, opts, err := prepareChat(context.Background(), &Flags{Vendor: "VendorB", Model: "model-b", ModelContextLength: 4096, Message: "x"}, registry, "")
	if err != nil {
		t.Fatal(err)
	}
	if opts.ModelContextLength != 4096 {
		t.Errorf("model context length = %d, want 4096", opts.ModelContextLength)
	}
	if _, err = chatter.Send(context.Background(), req, opts); err != nil {
		t.Fatal(err)
	}
	if b.calls != 1 || a.calls != 0 {
		t.Errorf("calls: VendorB = %d, VendorA = %d, want 1 and 0", b.calls, a.calls)
	}
}

// TG7: an error from prepareChat stops a usual CLI run before the vendor is called.
func TestChatProcessingStopsOnPrepareError(t *testing.T) {
	vendor := &tuiTestVendor{name: "TestVendor", models: []string{"model-a"}}
	registry := newTUITestRegistry(t, vendor)

	if err := handleChatProcessing(&Flags{Vendor: "NoSuchVendor", Model: "missing", Message: "x"}, registry, ""); err == nil {
		t.Fatal("no error for an unknown vendor")
	}
	if vendor.calls != 0 {
		t.Errorf("vendor calls = %d, want 0", vendor.calls)
	}
}
