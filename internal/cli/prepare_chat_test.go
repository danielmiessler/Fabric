package cli

import (
	"context"
	"testing"
)

// The pattern model from FABRIC_MODEL_<PATTERN> applies only when no model is set.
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
