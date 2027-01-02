package cli

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	maxRenderHTMLBytes      = 512 << 10
	maxRenderMarkdownBytes  = 2 << 20
	bloodBrowserTimeoutExit = 5 // Blood Browser's page command reports a timeout with exit code 5.
)

var errRenderOutputLimit = errors.New("Blood Browser output exceeds 2 MiB")

func writeRenderedHTML(ctx context.Context, path, output string) error {
	if err := checkOutputPathAvailable(output); err != nil {
		return err
	}
	markdown, err := renderLocalHTML(ctx, path)
	if err != nil {
		return err
	}
	if output != "" {
		if err := CreateOutputFile(markdown, output); err != nil {
			return err
		}
	}
	_, err = fmt.Print(markdown)
	return err
}

func readRenderHTML(path string) ([]byte, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("read HTML file: %w", err)
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("--render-html requires a regular local file")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open HTML file: %w", err)
	}
	defer f.Close()
	html, err := io.ReadAll(io.LimitReader(f, maxRenderHTMLBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read HTML file: %w", err)
	}
	if len(html) > maxRenderHTMLBytes {
		return nil, errors.New("--render-html input exceeds 512 KiB")
	}
	if len(html) == 0 || !utf8.Valid(html) {
		return nil, errors.New("--render-html requires a nonempty UTF-8 file")
	}
	return html, nil
}

func renderLocalHTML(ctx context.Context, path string) (string, error) {
	html, err := readRenderHTML(path)
	if err != nil {
		return "", err
	}
	bin, err := exec.LookPath("blood-browser")
	if err != nil || !filepath.IsAbs(bin) {
		return "", errors.New("--render-html requires a native blood-browser executable on PATH (tested with v0.1.14)")
	}
	dir, err := os.MkdirTemp("", "fabric-render-")
	if err != nil {
		return "", fmt.Errorf("create Blood Browser scratch directory: %w", err)
	}
	defer os.RemoveAll(dir)

	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	// A data URL over stdin keeps both the source and its path out of browser arguments
	// and lets us disable file and network loads without blocking the main document.
	stdin := base64.StdEncoding.AppendEncode([]byte("data:text/html;charset=utf-8;base64,"), html)
	cmd := exec.CommandContext(ctx, bin, "markdown", "--urls-file", "-",
		"--block-private-networks", "--block-hosts", "*", "--timeout", "10000")
	cmd.Stdin = bytes.NewReader(append(stdin, '\n'))
	cmd.Dir = dir
	cmd.Env = []string{
		"HOME=" + dir, "USERPROFILE=" + dir,
		"XDG_CONFIG_HOME=" + dir, "XDG_DATA_HOME=" + dir, "XDG_CACHE_HOME=" + dir,
		"TMPDIR=" + dir, "TEMP=" + dir, "TMP=" + dir,
		"BLOOD_BROWSER_NO_UPDATE_NOTIFIER=1",
	}
	cmd.WaitDelay = time.Second
	result := &renderOutput{cancel: cancel}
	cmd.Stdout = result
	// Discard browser stderr because diagnostics can include the source data URL.
	err = cmd.Run()
	if result.exceeded {
		return "", errRenderOutputLimit
	}
	var exit *exec.ExitError
	switch {
	case err == nil:
		markdown := result.buf.String()
		if strings.TrimSpace(markdown) == "" {
			return "", errors.New("Blood Browser returned no Markdown")
		}
		if !strings.HasSuffix(markdown, "\n") {
			markdown += "\n"
		}
		return markdown, nil
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		return "", errors.New("Blood Browser rendering timed out")
	case ctx.Err() != nil:
		return "", fmt.Errorf("Blood Browser rendering canceled: %w", ctx.Err())
	case errors.As(err, &exit) && exit.ExitCode() == bloodBrowserTimeoutExit:
		return "", errors.New("Blood Browser rendering timed out")
	default:
		return "", fmt.Errorf("Blood Browser rendering failed: %w", err)
	}
}

type renderOutput struct {
	buf      bytes.Buffer
	cancel   context.CancelFunc
	exceeded bool
}

func (w *renderOutput) Write(p []byte) (int, error) {
	if len(p) > maxRenderMarkdownBytes-w.buf.Len() {
		w.exceeded = true
		w.cancel()
		return 0, errRenderOutputLimit
	}
	return w.buf.Write(p)
}
