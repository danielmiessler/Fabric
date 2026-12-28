package restapi

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/danielmiessler/fabric/internal/plugins/ai"
	"github.com/danielmiessler/fabric/internal/plugins/ai/dryrun"
)

// brokenVendor is a dry-run vendor whose model list always fails.
type brokenVendor struct {
	*dryrun.Client
}

func (v *brokenVendor) ListModels(context.Context) ([]string, error) {
	return nil, errors.New("boom")
}

// A vendor failure is printed by the first model read only. A REST request
// that uses the cached catalog prints nothing, so the log does not repeat the
// same line on every request.
func TestModelNamesDoesNotRepeatVendorFailure(t *testing.T) {
	gin.SetMode(gin.TestMode)
	manager := ai.NewVendorsManager()
	manager.AddVendors(&brokenVendor{dryrun.NewClient()}, &emptyModelsVendor{dryrun.NewClient()})
	handler := &ModelsHandler{vendorManager: manager}

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	oldStdout := os.Stdout
	os.Stdout = w
	for range 3 {
		rec := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(rec)
		c.Request = httptest.NewRequest(http.MethodGet, "/models/names", nil)
		handler.GetModelNames(c)
		if rec.Code != http.StatusOK {
			t.Errorf("status = %d, want 200", rec.Code)
		}
	}
	w.Close()
	os.Stdout = oldStdout
	out, _ := io.ReadAll(r)

	if n := strings.Count(string(out), "DryRun boom"); n != 1 {
		t.Errorf("failure printed %d times over 3 requests, want 1. Output:\n%s", n, out)
	}
}

// emptyModelsVendor is a healthy vendor with no models.
type emptyModelsVendor struct {
	*dryrun.Client
}

func (v *emptyModelsVendor) ListModels(context.Context) ([]string, error) { return nil, nil }
