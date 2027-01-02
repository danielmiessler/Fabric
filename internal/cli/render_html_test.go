package cli

import (
	"context"
	"encoding/base64"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/danielmiessler/fabric/internal/i18n"
	"github.com/stretchr/testify/require"
)

func TestRenderHTMLFlags(t *testing.T) {
	oldArgs := os.Args
	t.Cleanup(func() { os.Args = oldArgs })
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	config := filepath.Join(home, ".config", "fabric")
	require.NoError(t, os.MkdirAll(config, 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(config, "config.yaml"), []byte("invalid: ["), 0o600))

	os.Args = []string{"fabric", "--render-html", "a file.html", "-o", "page.md"}
	flags, err := Init()
	require.NoError(t, err)
	require.Equal(t, "a file.html", flags.RenderHTML)
	require.Equal(t, "page.md", flags.Output)

	for _, args := range [][]string{
		{"--render-html="}, {"--render-html=a.html", "other.html"},
		{"--render-html=a.html", "--serve"}, {"--render-html=a.html", "--serveOllama"},
		{"--render-html=a.html", "--setup"}, {"--render-html=a.html", "-p", "summarize"},
		{"--render-html=a.html", "-u", "https://example.invalid"},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			os.Args = append([]string{"fabric"}, args...)
			_, err := Init()
			require.ErrorContains(t, err, "--render-html")
		})
	}
}

func TestRenderHTMLInput(t *testing.T) {
	dir := t.TempDir()
	_, err := readRenderHTML(dir)
	require.ErrorContains(t, err, "regular local file")
	_, err = readRenderHTML(filepath.Join(dir, "missing"))
	require.ErrorIs(t, err, os.ErrNotExist)

	path := filepath.Join(dir, "page.html")
	for _, tc := range []struct {
		content []byte
		err     string
	}{
		{nil, "nonempty UTF-8"},
		{[]byte{0xff}, "nonempty UTF-8"},
		{[]byte(strings.Repeat("x", maxRenderHTMLBytes+1)), "512 KiB"},
	} {
		require.NoError(t, os.WriteFile(path, tc.content, 0o600))
		_, err := readRenderHTML(path)
		require.ErrorContains(t, err, tc.err)
	}
}

func TestRenderHTMLSubprocess(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses a POSIX executable test double")
	}
	dir := t.TempDir()
	runDir := filepath.Join(dir, "scratch")
	require.NoError(t, os.Mkdir(runDir, 0o700))
	t.Setenv("TMPDIR", runDir)
	t.Setenv("PATH", dir)
	t.Setenv("FABRIC_TEST_PARENT_ONLY", "not for the child")

	path := filepath.Join(dir, "--serve immutable.html")
	html := []byte("<h1>Local page</h1>\n<script>document.body.append('é')</script>")
	require.NoError(t, os.WriteFile(path, html, 0o600))
	browser := filepath.Join(dir, "blood-browser")
	writeBrowser := func(body string) {
		t.Helper()
		require.NoError(t, os.WriteFile(browser, []byte("#!/bin/sh\nset -eu\n"+body), 0o700))
	}
	expectNoScratchFiles := func() {
		t.Helper()
		entries, err := os.ReadDir(runDir)
		require.NoError(t, err)
		require.Empty(t, entries)
	}
	ctx := context.Background()

	require.NoError(t, i18n.InitEmbeddedEnglish())
	existing := filepath.Join(dir, "page.md")
	require.NoError(t, os.WriteFile(existing, []byte("existing"), 0o600))
	require.ErrorContains(t, writeRenderedHTML(ctx, path, existing), "already exists")

	_, err := renderLocalHTML(ctx, path)
	require.ErrorContains(t, err, "executable on PATH")
	writeBrowser(`test "$*" = "markdown --urls-file - --block-private-networks --block-hosts * --timeout 10000"
test -z "${FABRIC_TEST_PARENT_ONLY:-}"
test "$(cd "$HOME" && pwd -P)" = "$(pwd -P)"
test "$BLOOD_BROWSER_NO_UPDATE_NOTIFIER" = 1
IFS= read -r line
test "$line" = 'data:text/html;charset=utf-8;base64,` + base64.StdEncoding.EncodeToString(html) + `'
printf '# Test Markdown'
`)
	markdown, err := renderLocalHTML(ctx, path)
	require.NoError(t, err)
	require.Equal(t, "# Test Markdown\n", markdown)
	expectNoScratchFiles()

	writeBrowser("printf 'private diagnostics' >&2\nprintf 'partial output'\nexit 4\n")
	markdown, err = renderLocalHTML(ctx, path)
	require.Empty(t, markdown)
	require.ErrorContains(t, err, "exit status 4")
	require.NotContains(t, err.Error(), "private diagnostics")
	expectNoScratchFiles()

	writeBrowser("exit 5\n")
	_, err = renderLocalHTML(ctx, path)
	require.ErrorContains(t, err, "timed out")
	expectNoScratchFiles()

	writeBrowser("exit 0\n")
	_, err = renderLocalHTML(ctx, path)
	require.ErrorContains(t, err, "returned no Markdown")
	expectNoScratchFiles()

	writeBrowser("exec /usr/bin/head -c 2097153 /dev/zero\n")
	markdown, err = renderLocalHTML(ctx, path)
	require.Empty(t, markdown)
	require.ErrorIs(t, err, errRenderOutputLimit)
	expectNoScratchFiles()

	writeBrowser("exec /bin/sleep 10\n")
	shortCtx, cancel := context.WithTimeout(ctx, 200*time.Millisecond)
	defer cancel()
	_, err = renderLocalHTML(shortCtx, path)
	require.ErrorContains(t, err, "timed out")
	expectNoScratchFiles()
}
