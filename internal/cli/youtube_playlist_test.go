package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"testing"
	"testing/synctest"

	"github.com/danielmiessler/fabric/internal/core"
	"github.com/danielmiessler/fabric/internal/plugins/ai/dryrun"
	"github.com/danielmiessler/fabric/internal/tools/youtube"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/api/googleapi"
)

func stubHTTPDefaultTransport(t *testing.T, handler http.HandlerFunc) *httptest.Server {
	t.Helper()
	server := httptest.NewTLSServer(handler)
	t.Cleanup(server.Close)

	// The YouTube and OpenAI clients use http.DefaultTransport and fixed host names.
	// This transport sends each connection to the test server.
	transport := server.Client().Transport.(*http.Transport).Clone()
	// The certificate of the test server is for 127.0.0.1, not for the remote host name.
	transport.TLSClientConfig.ServerName = "127.0.0.1"
	transport.DialContext = func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "tcp", server.Listener.Addr().String())
	}
	oldTransport := http.DefaultTransport
	http.DefaultTransport = transport
	t.Cleanup(func() { http.DefaultTransport = oldTransport })
	return server
}

func newPlaylistTestRun(t *testing.T, output string) (*Flags, *core.PluginRegistry, *stepVendor) {
	t.Helper()
	vendor := &stepVendor{Client: dryrun.NewClient(), reply: "Playlist summary"}
	registry := newStepRegistry(t, vendor, &Workflow{Steps: []WorkflowStep{{Pattern: "summarize"}}})
	registry.YouTube = youtube.NewYouTube()
	registry.YouTube.ApiKey.Value = "test-key"
	var outPath string
	if output != "" {
		outPath = filepath.Join(t.TempDir(), output)
	}
	return &Flags{
		YouTube:         "https://www.youtube.com/playlist?list=test-playlist",
		YouTubePlaylist: true,
		// The video metadata comes from the test server. The default is the transcript, which needs yt-dlp.
		YouTubeMetadata: true,
		// The registry has no language plugin, thus the chat path must not read its default language.
		Language: "en",
		Output:   outPath,
	}, registry, vendor
}

// installFakeYtDlp puts a yt-dlp test double in a temporary directory.
// The directory is added at the start of PATH. This is a POSIX shell script.
// On Windows the test is skipped, because the double is not a Windows program.
// If failVideo is not empty and is in the video URL, the fake prints a 429 error.
func installFakeYtDlp(t *testing.T, failVideo string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("fake yt-dlp is a POSIX shell script; skipped on Windows")
	}
	binDir := t.TempDir()
	script := "#!/bin/sh\n" +
		"outdir=\"\"\n" +
		"prev=\"\"\n" +
		"last=\"\"\n" +
		"for arg in \"$@\"; do\n" +
		"  if [ \"$prev\" = \"-o\" ]; then\n" +
		"    outdir=\"$(dirname \"$arg\")\"\n" +
		"  fi\n" +
		"  prev=\"$arg\"\n" +
		"  last=\"$arg\"\n" +
		"done\n"
	if failVideo != "" {
		script += fmt.Sprintf("case \"$last\" in *%s*) echo 'HTTP Error 429: Too Many Requests' >&2; exit 1 ;; esac\n", failVideo)
	}
	script += "vid=\"${last##*v=}\"\n" +
		"printf 'WEBVTT\\n\\n00:00:00.000 --> 00:00:02.000\\nTranscript for %s\\n' \"$vid\" > \"$outdir/video.en.vtt\"\n"
	must(t, os.WriteFile(filepath.Join(binDir, "yt-dlp"), []byte(script), 0o755))
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

// TestYouTubePlaylistOutput checks what a --playlist run with -o writes.
// A run that is not a chat request writes the video list as CSV to the file.
// A chat request sends the playlist content to the model, and the file gets the model response.
func TestYouTubePlaylistOutput(t *testing.T) {
	stubHTTPDefaultTransport(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/youtube/v3/playlistItems":
			assert.Equal(t, "test-playlist", r.URL.Query().Get("playlistId"))
			fmt.Fprint(w, `{"items":[{"snippet":{"resourceId":{"videoId":"video1"},"title":"Playlist item title"}}]}`)
		case "/youtube/v3/videos":
			fmt.Fprint(w, `{"items":[{"id":"video1","snippet":{"title":"Video title"},"statistics":{}}]}`)
		default:
			http.NotFound(w, r)
		}
	})

	t.Run("no chat request writes the CSV", func(t *testing.T) {
		flags, registry, _ := newPlaylistTestRun(t, "playlist.csv")

		input, handled, err := handleToolProcessing(flags, registry)
		require.NoError(t, err)
		require.True(t, handled)
		require.Empty(t, input)
		csv, err := os.ReadFile(flags.Output)
		require.NoError(t, err)
		require.Equal(t, "VideoID,Title\nvideo1,Playlist item title\n", string(csv))
	})

	t.Run("pattern writes the model response", func(t *testing.T) {
		flags, registry, vendor := newPlaylistTestRun(t, "summary.md")
		flags.Pattern = "summarize"

		input, handled, err := handleToolProcessing(flags, registry)
		require.NoError(t, err)
		require.False(t, handled)
		require.Contains(t, input, "# Playlist item title")
		require.Contains(t, input, "Video title")
		require.NoFileExists(t, flags.Output)

		require.NoError(t, handleChatProcessing(flags, registry, input))
		require.Equal(t, []string{input}, vendor.inputs)
		summary, err := os.ReadFile(flags.Output)
		require.NoError(t, err)
		require.Equal(t, "Playlist summary\n", string(summary))
	})

	// Each flag that makes a chat request must stop the CSV export.
	for name, set := range map[string]func(*Flags){
		"message":      func(f *Flags) { f.Message = "text" },
		"attachment":   func(f *Flags) { f.Attachments = []string{"image.png"} },
		"context":      func(f *Flags) { f.Context = "context" },
		"session":      func(f *Flags) { f.Session = "session" },
		"pattern":      func(f *Flags) { f.Pattern = "summarize" },
		"workflow":     func(f *Flags) { f.Workflow = "workflow.yaml" },
		"print-prompt": func(f *Flags) { f.PrintPrompt = true },
	} {
		t.Run(name+" stops the CSV export", func(t *testing.T) {
			flags, registry, _ := newPlaylistTestRun(t, "out.md")
			set(flags)

			input, handled, err := handleToolProcessing(flags, registry)
			require.NoError(t, err)
			require.False(t, handled)
			require.NotEmpty(t, input)
			require.NoFileExists(t, flags.Output)
		})
	}
}

// TestCliYouTubePlaylist exercises Cli() end-to-end for both CSV export (no chat flag)
// and pattern summarization with -o.
func TestCliYouTubePlaylist(t *testing.T) {
	var modelCalls atomic.Int32
	var lastModelBody string

	stubHTTPDefaultTransport(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/youtube/v3/playlistItems":
			fmt.Fprint(w, `{"items":[{"snippet":{"resourceId":{"videoId":"video1"},"title":"Playlist item title"}}]}`)
		case "/youtube/v3/videos":
			fmt.Fprint(w, `{"items":[{"id":"video1","snippet":{"title":"Video title"},"statistics":{}}]}`)
		case "/v1/chat/completions":
			modelCalls.Add(1)
			body, _ := io.ReadAll(r.Body)
			lastModelBody = string(body)
			fmt.Fprint(w, `{"id":"chatcmpl-test","object":"chat.completion","model":"gpt-4o","choices":[{"index":0,"message":{"role":"assistant","content":"CLI playlist summary"},"finish_reason":"stop"}]}`)
		default:
			http.NotFound(w, r)
		}
	})

	setupHome := func(t *testing.T) {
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

	runCli := func(t *testing.T, args ...string) error {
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

	t.Run("CSV export does not continue into chat path", func(t *testing.T) {
		setupHome(t)
		modelCalls.Store(0)
		outFile := filepath.Join(t.TempDir(), "playlist.csv")

		err := runCli(t,
			"-y", "https://www.youtube.com/playlist?list=test-playlist",
			"--playlist",
			"--disable-responses-api",
			"-o", outFile,
		)
		require.NoError(t, err)
		assert.Equal(t, int32(0), modelCalls.Load(), "CSV export must not call the model")
		csv, err := os.ReadFile(outFile)
		require.NoError(t, err)
		assert.Equal(t, "VideoID,Title\nvideo1,Playlist item title\n", string(csv))
	})

	t.Run("pattern with -o calls model and writes summary", func(t *testing.T) {
		setupHome(t)
		modelCalls.Store(0)
		lastModelBody = ""
		outFile := filepath.Join(t.TempDir(), "summary.md")

		err := runCli(t,
			"-y", "https://www.youtube.com/playlist?list=test-playlist",
			"--playlist",
			"--metadata",
			"--disable-responses-api",
			"-p", "summarize",
			"-o", outFile,
		)
		require.NoError(t, err)
		assert.Equal(t, int32(1), modelCalls.Load())
		assert.Contains(t, lastModelBody, "# Playlist item title")
		assert.Contains(t, lastModelBody, "Video title")
		summary, err := os.ReadFile(outFile)
		require.NoError(t, err)
		assert.Equal(t, "CLI playlist summary\n", string(summary))
	})
}

// TestYouTubePlaylistWritesOneFilePerVideo checks a --playlist run with no chat flag and no -o.
// It writes one file for each video, also when the titles have no Latin letters.
func TestYouTubePlaylistWritesOneFilePerVideo(t *testing.T) {
	stubHTTPDefaultTransport(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/youtube/v3/playlistItems" {
			fmt.Fprint(w, `{"items":[{"snippet":{"resourceId":{"videoId":"vidA"},"title":"Первый урок"}},{"snippet":{"resourceId":{"videoId":"vidB"},"title":"Второй урок"}}]}`)
			return
		}
		http.NotFound(w, r)
	})
	installFakeYtDlp(t, "")
	flags, registry, _ := newPlaylistTestRun(t, "")
	flags.YouTubeMetadata = false
	t.Chdir(t.TempDir())

	_, handled, err := handleToolProcessing(flags, registry)
	require.NoError(t, err)
	require.True(t, handled)
	for name, want := range map[string]string{
		"Первый_урок.md": "Transcript for vidA\n",
		"Второй_урок.md": "Transcript for vidB\n",
	} {
		got, err := os.ReadFile(name)
		require.NoError(t, err)
		assert.Equal(t, want, string(got))
	}
}

func TestYouTubePlaylistDefaultTranscript(t *testing.T) {
	stubHTTPDefaultTransport(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/youtube/v3/playlistItems" {
			fmt.Fprint(w, `{"items":[{"snippet":{"resourceId":{"videoId":"vidA"},"title":"Alpha Video"}},{"snippet":{"resourceId":{"videoId":"vidB"},"title":"Beta Video"}}]}`)
			return
		}
		http.NotFound(w, r)
	})

	t.Run("default transcript path fetches each video via yt-dlp with title headers", func(t *testing.T) {
		installFakeYtDlp(t, "")
		flags, registry, _ := newPlaylistTestRun(t, "summary.md")
		flags.YouTubeMetadata = false
		flags.Pattern = "summarize"

		input, handled, err := handleToolProcessing(flags, registry)
		require.NoError(t, err)
		require.False(t, handled)
		assert.Contains(t, input, "# Alpha Video\n\nTranscript for vidA")
		assert.Contains(t, input, "# Beta Video\n\nTranscript for vidB")
	})

	t.Run("transcript error includes video id and title", func(t *testing.T) {
		installFakeYtDlp(t, "vidB")
		flags, registry, _ := newPlaylistTestRun(t, "summary.md")
		flags.YouTubeMetadata = false
		flags.Pattern = "summarize"

		_, _, err := handleToolProcessing(flags, registry)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "vidB")
		assert.Contains(t, err.Error(), "Beta Video")
	})
}

func TestYouTubePlaylistErrors(t *testing.T) {
	t.Run("playlist fetch error on pattern path formats cleanly without %!w", func(t *testing.T) {
		stubHTTPDefaultTransport(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			fmt.Fprint(w, `{"error":{"code":500,"message":"backend error"}}`)
		})
		flags, registry, _ := newPlaylistTestRun(t, "summary.md")
		flags.Pattern = "summarize"

		_, _, err := handleToolProcessing(flags, registry)
		require.Error(t, err)
		assert.NotContains(t, err.Error(), "%!w")
		var apiErr *googleapi.Error
		assert.True(t, errors.As(err, &apiErr))
		assert.Equal(t, http.StatusInternalServerError, apiErr.Code)
	})

	t.Run("video error in playlist loop includes video id and title", func(t *testing.T) {
		stubHTTPDefaultTransport(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch r.URL.Path {
			case "/youtube/v3/playlistItems":
				fmt.Fprint(w, `{"items":[{"snippet":{"resourceId":{"videoId":"badvid"},"title":"Broken Video"}}]}`)
			case "/youtube/v3/videos":
				w.WriteHeader(http.StatusInternalServerError)
				fmt.Fprint(w, `{"error":{"code":500,"message":"video failed"}}`)
			default:
				http.NotFound(w, r)
			}
		})
		flags, registry, _ := newPlaylistTestRun(t, "summary.md")
		flags.Pattern = "summarize"

		_, _, err := handleToolProcessing(flags, registry)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "badvid")
		assert.Contains(t, err.Error(), "Broken Video")
	})

	t.Run("CSV export error for nonexistent directory", func(t *testing.T) {
		stubHTTPDefaultTransport(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{"items":[{"snippet":{"resourceId":{"videoId":"video1"},"title":"Video 1"}}]}`)
		})
		flags, registry, _ := newPlaylistTestRun(t, "")
		flags.Output = filepath.Join(t.TempDir(), "no-such-dir", "playlist.csv")

		_, handled, err := handleToolProcessing(flags, registry)
		require.Error(t, err)
		assert.True(t, handled)
	})

	t.Run("existing -o file fails before playlist loop on both CSV and pattern paths", func(t *testing.T) {
		var apiCalls atomic.Int32
		stubHTTPDefaultTransport(t, func(w http.ResponseWriter, r *http.Request) {
			apiCalls.Add(1)
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{"items":[]}`)
		})

		for _, pattern := range []string{"", "summarize"} {
			t.Run("pattern="+pattern, func(t *testing.T) {
				apiCalls.Store(0)
				flags, registry, _ := newPlaylistTestRun(t, "existing.out")
				flags.Pattern = pattern
				must(t, os.WriteFile(flags.Output, []byte("keep"), 0o600))

				_, _, err := handleToolProcessing(flags, registry)
				require.Error(t, err)
				assert.Contains(t, err.Error(), "already exists")
				assert.Equal(t, int32(0), apiCalls.Load(), "must fail before fetching playlist")
				data, readErr := os.ReadFile(flags.Output)
				require.NoError(t, readErr)
				assert.Equal(t, "keep", string(data))
			})
		}
	})
}

func TestYouTubePlaylistPaginationAndEmpty(t *testing.T) {
	t.Run("two videos across two pages", func(t *testing.T) {
		var pages int
		stubHTTPDefaultTransport(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch r.URL.Path {
			case "/youtube/v3/playlistItems":
				pages++
				switch r.URL.Query().Get("pageToken") {
				case "":
					fmt.Fprint(w, `{"nextPageToken":"p2","items":[{"snippet":{"resourceId":{"videoId":"v1"},"title":"First Part"}}]}`)
				case "p2":
					fmt.Fprint(w, `{"items":[{"snippet":{"resourceId":{"videoId":"v2"},"title":"Second Part"}}]}`)
				default:
					http.NotFound(w, r)
				}
			case "/youtube/v3/videos":
				id := r.URL.Query().Get("id")
				fmt.Fprintf(w, `{"items":[{"id":%q,"snippet":{"title":"Meta %s"}}]}`, id, id)
			default:
				http.NotFound(w, r)
			}
		})

		// An idle connection stops the fake clock, so close each connection after its response.
		http.DefaultTransport.(*http.Transport).DisableKeepAlives = true

		flags, registry, _ := newPlaylistTestRun(t, "summary.md")
		flags.Pattern = "summarize"

		var input string
		var handled bool
		var err error
		// The wait between pages uses the fake clock. The test server stays outside the bubble.
		synctest.Test(t, func(*testing.T) {
			input, handled, err = handleToolProcessing(flags, registry)
		})
		require.NoError(t, err)
		require.False(t, handled)
		assert.Equal(t, 2, pages)
		assert.Contains(t, input, "# First Part")
		assert.Contains(t, input, "Meta v1")
		assert.Contains(t, input, "# Second Part")
		assert.Contains(t, input, "Meta v2")
	})

	t.Run("empty playlist returns error for chat request", func(t *testing.T) {
		stubHTTPDefaultTransport(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{"items":[]}`)
		})
		flags, registry, _ := newPlaylistTestRun(t, "summary.md")
		flags.Pattern = "summarize"

		_, _, err := handleToolProcessing(flags, registry)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "no videos")
	})

	t.Run("empty playlist without chat flag is handled without falling into chat", func(t *testing.T) {
		stubHTTPDefaultTransport(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{"items":[]}`)
		})
		flags, registry, _ := newPlaylistTestRun(t, "")

		input, handled, err := handleToolProcessing(flags, registry)
		require.NoError(t, err)
		assert.True(t, handled)
		assert.Empty(t, input)
	})
}
