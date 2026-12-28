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

// A vendor failure is printed once by a fresh read, and not at all when Quiet
// is set. The failure stays in Failures either way, so the TUI can show it.
func TestGetModelsPrintsFailureOnceUnlessQuiet(t *testing.T) {
	newManager := func(quiet bool) *VendorsManager {
		m := NewVendorsManager()
		m.Quiet = quiet
		m.AddVendors(&brokenVendor{testVendor{name: "broken"}}, &emptyVendor{testVendor{name: "empty"}})
		return m
	}

	loud := newManager(false)
	out := captureStdout(t, func() {
		for range 3 {
			if _, err := loud.GetModels(); err != nil {
				t.Errorf("partial success returned error: %v", err)
			}
		}
	})
	if n := strings.Count(out, "broken boom"); n != 1 {
		t.Errorf("failure printed %d times over 3 calls, want 1", n)
	}

	var models *VendorsModels
	out = captureStdout(t, func() { models, _ = newManager(true).GetModels() })
	if out != "" {
		t.Errorf("quiet read printed %q", out)
	}
	if models == nil || len(models.Failures) != 1 || !strings.Contains(models.Failures[0], "broken boom") {
		t.Errorf("failures = %v, want the broken vendor", models)
	}
}
