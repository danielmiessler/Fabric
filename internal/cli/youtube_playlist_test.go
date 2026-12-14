package cli

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/danielmiessler/fabric/internal/core"
	"github.com/danielmiessler/fabric/internal/plugins/ai/dryrun"
	"github.com/danielmiessler/fabric/internal/tools/youtube"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestYouTubePlaylistOutput checks what a --playlist run with -o writes.
// A run that is not a chat request writes the video list as CSV to the file.
// A chat request sends the playlist content to the model, and the file gets the model response.
func TestYouTubePlaylistOutput(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
	}))
	t.Cleanup(server.Close)

	// The YouTube client uses http.DefaultTransport and a fixed host name.
	// This transport sends each connection to the test server.
	transport := server.Client().Transport.(*http.Transport).Clone()
	// The certificate of the test server is for 127.0.0.1, not for the YouTube host name.
	transport.TLSClientConfig.ServerName = "127.0.0.1"
	transport.DialContext = func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "tcp", server.Listener.Addr().String())
	}
	oldTransport := http.DefaultTransport
	http.DefaultTransport = transport
	t.Cleanup(func() { http.DefaultTransport = oldTransport })

	// newRun gives each subtest its own flags, registry, and vendor.
	newRun := func(t *testing.T, output string) (*Flags, *core.PluginRegistry, *stepVendor) {
		t.Helper()
		vendor := &stepVendor{Client: dryrun.NewClient(), reply: "Playlist summary"}
		registry := newStepRegistry(t, vendor, &Workflow{Steps: []WorkflowStep{{Pattern: "summarize"}}})
		registry.YouTube = youtube.NewYouTube()
		registry.YouTube.ApiKey.Value = "test-key"
		return &Flags{
			YouTube:         "https://www.youtube.com/playlist?list=test-playlist",
			YouTubePlaylist: true,
			// The video metadata comes from the test server. The default is the transcript, which needs yt-dlp.
			YouTubeMetadata: true,
			// The registry has no language plugin, thus the chat path must not read its default language.
			Language: "en",
			Output:   filepath.Join(t.TempDir(), output),
		}, registry, vendor
	}

	t.Run("no chat request writes the CSV", func(t *testing.T) {
		flags, registry, _ := newRun(t, "playlist.csv")

		input, err := handleToolProcessing(flags, registry)
		require.NoError(t, err)
		require.Empty(t, input)
		csv, err := os.ReadFile(flags.Output)
		require.NoError(t, err)
		require.Equal(t, "VideoID,Title\nvideo1,Playlist item title\n", string(csv))
	})

	t.Run("pattern writes the model response", func(t *testing.T) {
		flags, registry, vendor := newRun(t, "summary.md")
		flags.Pattern = "summarize"

		input, err := handleToolProcessing(flags, registry)
		require.NoError(t, err)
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
			flags, registry, _ := newRun(t, "out.md")
			set(flags)

			input, err := handleToolProcessing(flags, registry)
			require.NoError(t, err)
			require.NotEmpty(t, input)
			require.NoFileExists(t, flags.Output)
		})
	}
}
