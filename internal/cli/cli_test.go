package cli

import (
	"errors"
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

// setupHome makes a temporary Fabric home with a summarize pattern and test API keys.
func setupHome(t *testing.T) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	for _, k := range []string{
		"YOUTUBE_API_KEY",
		"OPENAI_API_KEY",
		"OPENAI_API_BASE_URL",
		"DEFAULT_VENDOR",
		"DEFAULT_MODEL",
	} {
		// Register cleanup with t.Setenv, then unset so godotenv.Load reads .env.
		t.Setenv(k, "")
		must(t, os.Unsetenv(k))
	}

	cfgDir := filepath.Join(home, ".config", "fabric")
	must(t, os.MkdirAll(filepath.Join(cfgDir, "patterns", "summarize"), 0o755))
	must(t, os.MkdirAll(filepath.Join(cfgDir, "strategies"), 0o755))
	must(t, os.WriteFile(filepath.Join(cfgDir, "patterns", "summarize", "system.md"), []byte("Summarize."), 0o644))
	envContent := "YOUTUBE_API_KEY=test-key\n" +
		"DEFAULT_VENDOR=OpenAI\n" +
		"DEFAULT_MODEL=gpt-4o\n" +
		"OPENAI_API_KEY=test-key\n" +
		"OPENAI_API_BASE_URL=https://api.openai.com/v1\n"
	must(t, os.WriteFile(filepath.Join(cfgDir, ".env"), []byte(envContent), 0o600))
}

// runCli runs Cli with args and an empty stdin, and discards stdout.
func runCli(t *testing.T, args ...string) error {
	t.Helper()
	oldArgs := os.Args
	oldStdin := os.Stdin
	devNull, err := os.Open(os.DevNull)
	require.NoError(t, err)
	os.Args = append([]string{"fabric"}, args...)
	os.Stdin = devNull
	t.Cleanup(func() {
		os.Args = oldArgs
		os.Stdin = oldStdin
		devNull.Close()
	})
	var cliErr error
	captureStdout(t, func() {
		cliErr = Cli("test")
	})
	return cliErr
}

// TestCliOutputPreflight checks that an unusable -o path stops the run before any network call.
func TestCliOutputPreflight(t *testing.T) {
	var requests atomic.Int32
	stubHTTPDefaultTransport(t, func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		http.NotFound(w, r)
	})
	setupHome(t)
	workflow := filepath.Join(t.TempDir(), "wf.yaml")
	must(t, os.WriteFile(workflow, []byte("steps:\n  - pattern: summarize\n"), 0o644))
	const playlist = "https://www.youtube.com/playlist?list=test-playlist"

	for name, args := range map[string][]string{
		"pattern":          {"-p", "summarize", "input"},
		"workflow":         {"--workflow", workflow, "input"},
		"youtube":          {"-y", "https://www.youtube.com/watch?v=dQw4w9WgXcQ", "--metadata"},
		"playlist CSV":     {"-y", playlist, "--playlist"},
		"playlist pattern": {"-y", playlist, "--playlist", "--metadata", "-p", "summarize"},
	} {
		t.Run(name, func(t *testing.T) {
			requests.Store(0)
			output := filepath.Join(t.TempDir(), "out.md")
			must(t, os.WriteFile(output, []byte("keep"), 0o600))

			err := runCli(t, append([]string{"-o", output}, args...)...)

			require.ErrorContains(t, err, output+" already exists")
			assert.Zero(t, requests.Load(), "must fail before any network call")
			data, readErr := os.ReadFile(output)
			require.NoError(t, readErr)
			assert.Equal(t, "keep", string(data))
		})
	}

	t.Run("parent is a regular file", func(t *testing.T) {
		requests.Store(0)
		parent := filepath.Join(t.TempDir(), "file")
		must(t, os.WriteFile(parent, nil, 0o600))
		output := filepath.Join(parent, "out.md")
		// Windows can report this path as not found, the same as a new file.
		if _, statErr := os.Lstat(output); errors.Is(statErr, os.ErrNotExist) {
			t.Skip("the OS reports a regular-file parent as not found")
		}

		err := runCli(t, "-o", output, "-p", "summarize", "input")

		var pathErr *os.PathError
		require.ErrorAs(t, err, &pathErr)
		assert.Equal(t, output, pathErr.Path)
		assert.Zero(t, requests.Load(), "must fail before any network call")
	})
}
