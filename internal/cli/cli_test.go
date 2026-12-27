package cli

import (
	"net/http"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"

	"github.com/danielmiessler/fabric/internal/i18n"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCli(t *testing.T) {
	t.Skip("Skipping test for now, collision with flag -t")
	originalArgs := os.Args
	defer func() { os.Args = originalArgs }()

	os.Args = []string{os.Args[0]}
	err := Cli("test")
	assert.Error(t, err)
	assert.Equal(t, i18n.T("chatter_error_no_session_pattern_user_messages"), err.Error())
}

// TestCliExistingOutputFile checks that an existing -o file stops the run before any network call.
func TestCliExistingOutputFile(t *testing.T) {
	var requests atomic.Int32
	stubHTTPDefaultTransport(t, func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		http.NotFound(w, r)
	})

	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	for k, v := range map[string]string{
		"YOUTUBE_API_KEY":     "test-key",
		"OPENAI_API_KEY":      "test-key",
		"OPENAI_API_BASE_URL": "https://api.openai.com/v1",
		"DEFAULT_VENDOR":      "OpenAI",
		"DEFAULT_MODEL":       "gpt-4o",
	} {
		t.Setenv(k, v)
	}
	cfgDir := filepath.Join(home, ".config", "fabric")
	must(t, os.MkdirAll(filepath.Join(cfgDir, "patterns", "summarize"), 0o755))
	must(t, os.WriteFile(filepath.Join(cfgDir, "patterns", "summarize", "system.md"), []byte("Summarize."), 0o644))
	must(t, os.WriteFile(filepath.Join(cfgDir, ".env"), nil, 0o600))
	workflow := filepath.Join(home, "wf.yaml")
	must(t, os.WriteFile(workflow, []byte("steps:\n  - pattern: summarize\n"), 0o644))

	oldArgs, oldStdin := os.Args, os.Stdin
	devNull, err := os.Open(os.DevNull)
	require.NoError(t, err)
	os.Stdin = devNull
	t.Cleanup(func() {
		os.Args, os.Stdin = oldArgs, oldStdin
		devNull.Close()
	})

	for name, args := range map[string][]string{
		"pattern":  {"-p", "summarize", "input"},
		"workflow": {"--workflow", workflow, "input"},
		"youtube":  {"-y", "https://www.youtube.com/watch?v=dQw4w9WgXcQ", "--metadata"},
	} {
		t.Run(name, func(t *testing.T) {
			requests.Store(0)
			output := filepath.Join(t.TempDir(), "out.md")
			must(t, os.WriteFile(output, []byte("keep"), 0o600))

			os.Args = append([]string{"fabric", "-o", output}, args...)
			var err error
			captureStdout(t, func() { err = Cli("test") })

			require.ErrorContains(t, err, output+" already exists")
			assert.Zero(t, requests.Load(), "must fail before any network call")
			data, readErr := os.ReadFile(output)
			require.NoError(t, readErr)
			assert.Equal(t, "keep", string(data))
		})
	}
}
