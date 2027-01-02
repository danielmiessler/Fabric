package core

import (
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/danielmiessler/fabric/internal/i18n"
)

// unconfiguredVendor stays unconfigured although Configure returns no error.
type unconfiguredVendor struct{ *testVendor }

func (*unconfiguredVendor) IsConfigured() bool { return false }

func TestGetChatterPrefixedVendorRouting(t *testing.T) {
	failed := errors.New("temporary vendor configuration failure")
	defaultFailed := errors.New("default vendor configuration failure")
	allFailed := i18n.T("vendors_all_failed_list_models")
	notAvailable := fmt.Sprintf(i18n.T("plugin_registry_model_not_available_for_vendor"), "beta-model", "Beta")
	cases := []struct {
		name        string
		query       string
		vendor      string
		alphaDown   bool   // Alpha, the only active vendor, fails to list models
		defaultDown bool   // Alpha, the default vendor, fails to configure, so no vendor is active
		beta        string // ok, recovering (fails once at startup), failing, or unconfigured
		warm        bool
		reconfigure bool
		wantVendor  string
		wantModel   string
		wantErr     []string
		wantBeta    bool // Beta must be active after GetChatter
	}{
		{name: "explicit recovered control", query: "bEtA-mOdEl", vendor: "bEtA", beta: "recovering", wantVendor: "Beta", wantModel: "beta-model", wantBeta: true},
		{name: "recovered prefix cold", query: "bEtA/bEtA-mOdEl", beta: "recovering", wantVendor: "Beta", wantModel: "beta-model", wantBeta: true},
		{name: "recovered prefix warm", query: "bEtA/bEtA-mOdEl", beta: "recovering", warm: true, wantVendor: "Beta", wantModel: "beta-model", wantBeta: true},
		{name: "recovered prefix after reconfigure", query: "bEtA/bEtA-mOdEl", beta: "recovering", reconfigure: true, wantVendor: "Beta", wantModel: "beta-model", wantBeta: true},
		{name: "active prefix control", query: "Alpha/alpha-model", beta: "recovering", wantVendor: "Alpha", wantModel: "alpha-model"},
		{name: "catalog ID control", query: "Beta/opaque-model", beta: "recovering", wantVendor: "Alpha", wantModel: "Beta/opaque-model"},
		{name: "unknown prefix control", query: "Gamma/beta-model", beta: "recovering", wantVendor: "Alpha", wantModel: "Gamma/beta-model"},
		{name: "prefix configure error", query: "Beta/beta-model", beta: "failing", wantErr: []string{failed.Error()}},
		{name: "known prefix unconfigured", query: "Beta/beta-model", beta: "unconfigured", wantErr: []string{notAvailable}},
		{name: "explicit vendor unconfigured", query: "beta-model", vendor: "Beta", beta: "unconfigured", wantErr: []string{notAvailable}},

		{name: "discovery failure recovers prefix", query: "Beta/beta-model", alphaDown: true, beta: "recovering", wantVendor: "Beta", wantModel: "beta-model", wantBeta: true},
		{name: "discovery failure explicit vendor control", query: "beta-model", vendor: "Beta", alphaDown: true, beta: "recovering", wantVendor: "Beta", wantModel: "beta-model", wantBeta: true},
		{name: "discovery failure unknown prefix", query: "Gamma/beta-model", alphaDown: true, beta: "recovering", wantErr: []string{allFailed}},
		{name: "discovery failure active prefix", query: "Alpha/alpha-model", alphaDown: true, beta: "recovering", wantErr: []string{allFailed}},
		{name: "discovery failure known prefix unconfigured", query: "Beta/beta-model", alphaDown: true, beta: "unconfigured", wantErr: []string{allFailed}},
		{name: "discovery failure known prefix configure error", query: "Beta/beta-model", alphaDown: true, beta: "failing", wantErr: []string{allFailed, failed.Error()}},

		{name: "default failure recovers prefix", query: "bEtA/bEtA-mOdEl", defaultDown: true, beta: "recovering", wantVendor: "Beta", wantModel: "beta-model", wantBeta: true},
		{name: "default failure explicit vendor control", query: "beta-model", vendor: "Beta", defaultDown: true, beta: "recovering", wantVendor: "Beta", wantModel: "beta-model", wantBeta: true},
		{name: "default failure keeps slash ID", query: "bEtA/fUlL-mOdEl", defaultDown: true, beta: "recovering", wantVendor: "Beta", wantModel: "Beta/full-model", wantBeta: true},
		{name: "default failure without prefix", query: "beta-model", defaultDown: true, beta: "recovering", wantErr: []string{defaultFailed.Error()}},
		{name: "default failure default prefix", query: "Alpha/alpha-model", defaultDown: true, beta: "recovering", wantErr: []string{defaultFailed.Error()}},
		{name: "default failure unknown prefix", query: "Gamma/beta-model", defaultDown: true, beta: "recovering", wantErr: []string{defaultFailed.Error()}},
		{name: "default failure known prefix unconfigured", query: "Beta/beta-model", defaultDown: true, beta: "unconfigured", wantErr: []string{defaultFailed.Error()}},
		{name: "default failure known prefix configure error", query: "Beta/beta-model", defaultDown: true, beta: "failing", wantErr: []string{defaultFailed.Error(), failed.Error()}},
		{name: "recovered prefix keeps slash ID cold", query: "bEtA/fUlL-mOdEl", beta: "recovering", wantVendor: "Beta", wantModel: "Beta/full-model", wantBeta: true},
		{name: "recovered prefix keeps slash ID warm", query: "bEtA/fUlL-mOdEl", beta: "recovering", warm: true, wantVendor: "Beta", wantModel: "Beta/full-model", wantBeta: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			alpha := &testVendor{name: "Alpha", models: []string{"alpha-model", "Beta/opaque-model"}}
			beta := &testVendor{name: "Beta", models: []string{"beta-model", "Beta/full-model"}}
			if tc.defaultDown {
				alpha.configureErr = defaultFailed
			}
			if tc.beta == "failing" || tc.beta == "recovering" {
				beta.configureErr = failed
			}
			registry := newInactiveVendorRegistry(t, "Alpha", "alpha-model", alpha)
			if tc.beta == "unconfigured" {
				registry.VendorsAll.AddVendors(&unconfiguredVendor{beta})
			} else {
				registry.VendorsAll.AddVendors(beta)
			}
			registry.ConfigureVendors()

			if tc.beta == "recovering" {
				beta.configureErr = nil
			}
			if tc.reconfigure {
				registry.ConfigureVendors()
			}
			if tc.alphaDown {
				alpha.listErr = failed
			}
			if tc.warm {
				if _, err := registry.VendorManager.GetModels(); err != nil {
					t.Fatal(err)
				}
			}

			chatter, err := registry.GetChatter(tc.query, 0, tc.vendor, false, false)
			if len(tc.wantErr) > 0 {
				if err == nil {
					t.Fatalf("GetChatter() succeeded, want error containing %q", tc.wantErr)
				}
				for _, want := range tc.wantErr {
					if !strings.Contains(err.Error(), want) {
						t.Errorf("error = %q, want it to contain %q", err, want)
					}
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
			if got := registry.VendorManager.FindByName("Beta") != nil; got != tc.wantBeta {
				t.Errorf("Beta active = %v, want %v", got, tc.wantBeta)
			}
		})
	}
}

type countingVendor struct {
	*testVendor
	configures int
}

func (v *countingVendor) Configure() error {
	v.configures++
	return v.testVendor.Configure()
}

// TestGetChatterPrefixedVendorConcurrent selects an inactive vendor from many
// goroutines at the same time. Run it with -race.
func TestGetChatterPrefixedVendorConcurrent(t *testing.T) {
	for _, defaultDown := range []bool{false, true} {
		for query, wantModel := range map[string]string{
			"Beta/beta-model": "beta-model",
			"Beta/full-model": "Beta/full-model",
		} {
			t.Run(fmt.Sprintf("%s defaultDown=%v", query, defaultDown), func(t *testing.T) {
				alpha := &testVendor{name: "Alpha", models: []string{"alpha-model"}}
				if defaultDown {
					alpha.configureErr = errors.New("default vendor configuration failure")
				}
				beta := &countingVendor{testVendor: &testVendor{
					name: "Beta", models: []string{"beta-model", "Beta/full-model"}, configureErr: errors.New("startup failure"),
				}}
				registry := newInactiveVendorRegistry(t, "Alpha", "alpha-model", alpha)
				registry.VendorsAll.AddVendors(beta)
				registry.ConfigureVendors()
				beta.configureErr = nil
				beta.configures = 0
				_, _ = registry.VendorManager.GetModels() // Warm the catalog. It fails when no vendor is active.

				var wg sync.WaitGroup
				start := make(chan struct{})
				for range 8 {
					wg.Go(func() {
						<-start
						chatter, err := registry.GetChatter(query, 0, "", false, false)
						if err != nil {
							t.Error(err)
							return
						}
						if got := chatter.vendor.GetName(); got != "Beta" || chatter.model != wantModel {
							t.Errorf("got %s|%s, want Beta|%s", got, chatter.model, wantModel)
						}
					})
				}
				close(start)
				wg.Wait()

				if beta.configures != 1 {
					t.Errorf("Beta configured %d times, want 1", beta.configures)
				}
				wantActive := 2
				if defaultDown {
					wantActive = 1
				}
				manager := registry.VendorManager
				if len(manager.Vendors) != wantActive || len(manager.VendorsByName) != wantActive {
					t.Errorf("active vendors: slice %d, map %d, want %d", len(manager.Vendors), len(manager.VendorsByName), wantActive)
				}
				if manager.FindByName("Beta") != beta {
					t.Error("the name map does not contain Beta")
				}
			})
		}
	}
}
