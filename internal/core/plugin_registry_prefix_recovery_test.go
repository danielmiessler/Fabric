package core

import (
	"errors"
	"fmt"
	"testing"

	"github.com/danielmiessler/fabric/internal/i18n"
)

func TestGetChatterRecoversPrefixedVendor(t *testing.T) {
	cases := []struct {
		name         string
		query        string
		vendor       string
		warm         bool
		reconfigure  bool
		keepError    bool
		wantVendor   string
		wantModel    string
		wantInactive bool
	}{
		{"explicit recovered control", "bEtA-mOdEl", "bEtA", false, false, false, "Beta", "beta-model", false},
		{"active prefix control", "bEtA/bEtA-mOdEl", "", false, true, false, "Beta", "beta-model", false},
		{"recovered prefix cold", "bEtA/bEtA-mOdEl", "", false, false, false, "Beta", "beta-model", false},
		{"recovered prefix warm", "bEtA/bEtA-mOdEl", "", true, false, false, "Beta", "beta-model", false},
		{"prefix configure error", "bEtA/beta-model", "", false, false, true, "", "", true},
		{"known vendor opaque ID control", "Beta/opaque-model", "", false, false, false, "Alpha", "Beta/opaque-model", true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			failed := errors.New("temporary vendor configuration failure")
			alpha := &testVendor{name: "Alpha", models: []string{"alpha-model", "Beta/opaque-model"}}
			beta := &testVendor{name: "Beta", models: []string{"beta-model"}, configureErr: failed}
			registry := newInactiveVendorRegistry(t, "Alpha", "alpha-model", alpha)
			registry.VendorsAll.AddVendors(beta)
			registry.ConfigureVendors()
			if registry.VendorManager.FindByName("Beta") != nil {
				t.Fatal("failed vendor was unexpectedly activated")
			}
			if !tc.keepError {
				beta.configureErr = nil
			}
			if tc.reconfigure {
				registry.ConfigureVendors()
			}
			if tc.warm {
				if _, err := registry.VendorManager.GetModels(); err != nil {
					t.Fatal(err)
				}
			}

			chatter, err := registry.GetChatter(tc.query, 0, tc.vendor, false, false)
			if tc.keepError {
				if !errors.Is(err, failed) {
					t.Fatalf("error = %v, want configuration failure", err)
				}
			} else {
				if err != nil {
					t.Fatal(err)
				}
				if got := chatter.vendor.GetName(); got != tc.wantVendor {
					t.Errorf("vendor = %q, want %q", got, tc.wantVendor)
				}
				if chatter.model != tc.wantModel {
					t.Errorf("model = %q, want %q", chatter.model, tc.wantModel)
				}
			}
			if tc.wantInactive && registry.VendorManager.FindByName("Beta") != nil {
				t.Fatal("unselected or failed vendor was unexpectedly activated")
			}
		})
	}
}

// unconfiguredVendor stays unconfigured although Configure returns no error.
type unconfiguredVendor struct{ *testVendor }

func (*unconfiguredVendor) IsConfigured() bool { return false }

func TestGetChatterRejectsUnconfiguredPrefixedVendor(t *testing.T) {
	notAvailable := fmt.Sprintf(i18n.T("plugin_registry_model_not_available_for_vendor"), "beta-model", "Beta")
	cases := []struct {
		name       string
		query      string
		vendor     string
		wantVendor string
		wantErr    string
	}{
		{"known prefix", "Beta/beta-model", "", "", notAvailable},
		{"explicit vendor control", "beta-model", "Beta", "", notAvailable},
		{"catalog ID control", "Beta/opaque-model", "", "Alpha", ""},
		{"unknown prefix control", "Gamma/beta-model", "", "Alpha", ""},
		{"active prefix control", "Alpha/alpha-model", "", "Alpha", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			alpha := &testVendor{name: "Alpha", models: []string{"alpha-model", "Beta/opaque-model"}}
			beta := &unconfiguredVendor{&testVendor{name: "Beta", models: []string{"beta-model"}}}
			registry := newInactiveVendorRegistry(t, "Alpha", "alpha-model", alpha)
			registry.VendorsAll.AddVendors(beta)
			registry.ConfigureVendors()

			chatter, err := registry.GetChatter(tc.query, 0, tc.vendor, false, false)
			if tc.wantErr != "" {
				if err == nil {
					t.Fatalf("selected vendor %q with model %q, want error %q", chatter.vendor.GetName(), chatter.model, tc.wantErr)
				}
				if err.Error() != tc.wantErr {
					t.Fatalf("error = %q, want %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got := chatter.vendor.GetName(); got != tc.wantVendor {
				t.Errorf("vendor = %q, want %q", got, tc.wantVendor)
			}
		})
	}
}
