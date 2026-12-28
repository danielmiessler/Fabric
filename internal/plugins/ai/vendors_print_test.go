package ai

import (
	"context"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
)

// brokenVendor always fails to list models.
type brokenVendor struct {
	testVendor
}

func (v *brokenVendor) ListModels(context.Context) ([]string, error) {
	return nil, errors.New("boom")
}

// captureStdout returns what fn prints to standard output.
func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	oldStdout := os.Stdout
	os.Stdout = w
	defer func() { os.Stdout = oldStdout }()

	fn()

	w.Close()
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

// A vendor failure is printed by the first discovery only. Cached calls, from
// the REST server or from repeated CLI calls, print nothing. Without this, the
// same line would repeat on every request.
func TestGetModelsPrintsFailureOnlyOnFreshRead(t *testing.T) {
	manager := NewVendorsManager()
	manager.AddVendors(&brokenVendor{testVendor{name: "broken"}}, &emptyVendor{testVendor{name: "empty"}})

	out := captureStdout(t, func() {
		for range 3 {
			if _, err := manager.GetModels(); err != nil {
				t.Errorf("partial success returned error: %v", err)
			}
		}
	})
	if n := strings.Count(out, "broken boom"); n != 1 {
		t.Errorf("failure printed %d times over 3 calls, want 1. Output:\n%s", n, out)
	}
}

// GetModelsQuiet prints nothing, on a fresh read or a cached one. The failure
// stays on the catalog, so that the TUI can show it.
func TestGetModelsQuietKeepsFailureOnCatalog(t *testing.T) {
	manager := NewVendorsManager()
	manager.AddVendors(&brokenVendor{testVendor{name: "broken"}}, &emptyVendor{testVendor{name: "empty"}})

	out := captureStdout(t, func() {
		for range 2 {
			models, err := manager.GetModelsQuiet()
			if err != nil {
				t.Errorf("partial success returned error: %v", err)
			}
			if len(models.Failures) != 1 || !strings.Contains(models.Failures[0], "broken boom") {
				t.Errorf("failures = %v, want the broken vendor", models.Failures)
			}
		}
	})
	if out != "" {
		t.Errorf("quiet calls printed %q", out)
	}
}
