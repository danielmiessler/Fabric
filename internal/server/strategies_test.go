package restapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestStrategiesHandler_UsesUserHomeDir(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	NewStrategiesHandler(r)

	t.Run("reads strategies from user home directory", func(t *testing.T) {
		home := t.TempDir()
		stratDir := filepath.Join(home, ".config", "fabric", "strategies")
		if err := os.MkdirAll(stratDir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(
			filepath.Join(stratDir, "test_strat.json"),
			[]byte(`{"description":"Test strategy","prompt":"Think carefully."}`),
			0o644,
		); err != nil {
			t.Fatal(err)
		}

		if runtime.GOOS == "windows" {
			t.Setenv("HOME", "")
			t.Setenv("USERPROFILE", home)
		} else {
			t.Setenv("HOME", home)
		}

		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/strategies", nil)
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("status = %d, want %d, body = %s", w.Code, http.StatusOK, w.Body.String())
		}
		var got []StrategyMeta
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
			t.Fatalf("unmarshal failed: %v", err)
		}
		if len(got) != 1 || got[0].Name != "test_strat" || got[0].Description != "Test strategy" || got[0].Prompt != "Think carefully." {
			t.Fatalf("got %+v, want single test_strat entry", got)
		}
	})

	t.Run("returns 500 instead of reading cwd when home directory is unset", func(t *testing.T) {
		cwd := t.TempDir()
		cwdStratDir := filepath.Join(cwd, ".config", "fabric", "strategies")
		if err := os.MkdirAll(cwdStratDir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(
			filepath.Join(cwdStratDir, "decoy.json"),
			[]byte(`{"description":"Decoy","prompt":"Wrong dir."}`),
			0o644,
		); err != nil {
			t.Fatal(err)
		}
		t.Chdir(cwd)

		if runtime.GOOS == "windows" {
			t.Setenv("HOME", "")
			t.Setenv("USERPROFILE", "")
		} else {
			t.Setenv("HOME", "")
		}

		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/strategies", nil)
		r.ServeHTTP(w, req)

		if w.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d, want %d, body = %s", w.Code, http.StatusInternalServerError, w.Body.String())
		}
	})
}
