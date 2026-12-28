package restapi

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/danielmiessler/fabric/internal/core"
	"github.com/danielmiessler/fabric/internal/tools/youtube"
	"github.com/gin-gonic/gin"
)

// The REST server must not return the yt-dlp detail. The detail can show
// operator-set arguments and local paths.
func TestYouTubeTranscriptHidesYtDlpDetail(t *testing.T) {
	gin.SetMode(gin.TestMode)
	fakeBin := t.TempDir()
	script := "#!/bin/bash\necho \"yt-dlp: error: wrong --add-headers formatting; it should be FIELD:VALUE, not \\\"TOKEN-s3cret\\\"\"\nexit 2\n"
	if err := os.WriteFile(filepath.Join(fakeBin, "yt-dlp"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", fakeBin+string(os.PathListSeparator)+os.Getenv("PATH"))

	yt := youtube.NewYouTube()
	yt.YtDlpArgs = "--cookies-from-browser firefox:/Users/op/work-profile"
	r := gin.New()
	NewYouTubeHandler(r, &core.PluginRegistry{YouTube: yt})

	req := httptest.NewRequest(http.MethodPost, "/youtube/transcript", strings.NewReader(`{"url":"https://www.youtube.com/watch?v=dQw4w9WgXcQ"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("got %d, want %d: %s", w.Code, http.StatusInternalServerError, w.Body)
	}
	if body := w.Body.String(); strings.Contains(body, "s3cret") || strings.Contains(body, "work-profile") || strings.Contains(body, "yt-dlp:") {
		t.Errorf("body leaks the yt-dlp detail: %s", body)
	}
}
