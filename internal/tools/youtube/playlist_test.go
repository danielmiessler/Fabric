package youtube

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/api/googleapi"
)

func newMockYouTubeServer(t *testing.T, handler http.HandlerFunc) *YouTube {
	t.Helper()
	server := httptest.NewTLSServer(handler)
	t.Cleanup(server.Close)

	transport := server.Client().Transport.(*http.Transport).Clone()
	transport.TLSClientConfig.ServerName = "127.0.0.1"
	transport.DialContext = func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "tcp", server.Listener.Addr().String())
	}
	oldTransport := http.DefaultTransport
	http.DefaultTransport = transport
	t.Cleanup(func() { http.DefaultTransport = oldTransport })

	yt := NewYouTube()
	yt.ApiKey.Value = "test-key"
	return yt
}

func TestFetchPlaylistVideos(t *testing.T) {
	oldDelay := playlistPageDelay
	playlistPageDelay = 0
	t.Cleanup(func() { playlistPageDelay = oldDelay })

	t.Run("two videos across two pages and skips nil snippet or resourceId", func(t *testing.T) {
		var pages int
		yt := newMockYouTubeServer(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			require.Equal(t, "/youtube/v3/playlistItems", r.URL.Path)
			require.Equal(t, "pl-1", r.URL.Query().Get("playlistId"))
			pages++
			switch r.URL.Query().Get("pageToken") {
			case "":
				fmt.Fprint(w, `{"nextPageToken":"page2","items":[{"snippet":{"resourceId":{"videoId":"vid1"},"title":"First Video!"}},{"snippet":{"title":"Missing ResourceId"}},{}]}`)
			case "page2":
				fmt.Fprint(w, `{"items":[{"snippet":{"resourceId":{"videoId":"-vid2"},"title":"Second Video"}}]}`)
			default:
				http.NotFound(w, r)
			}
		})

		videos, err := yt.FetchPlaylistVideos("pl-1")
		require.NoError(t, err)
		assert.Equal(t, 2, pages)
		require.Len(t, videos, 2)
		assert.Equal(t, "vid1", videos[0].Id)
		assert.Equal(t, "First Video!", videos[0].Title)
		assert.Equal(t, "First_Video_", videos[0].TitleNormalized)
		assert.Equal(t, "-vid2", videos[1].Id)
		assert.Equal(t, "Second Video", videos[1].Title)
	})

	t.Run("empty playlist", func(t *testing.T) {
		yt := newMockYouTubeServer(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{"items":[]}`)
		})

		videos, err := yt.FetchPlaylistVideos("pl-empty")
		require.NoError(t, err)
		assert.Empty(t, videos)
	})
}

func TestNormalizeFileName(t *testing.T) {
	yt := NewYouTube()
	for title, want := range map[string]string{
		"First Video!":           "First_Video_",
		"../a\\b:c":              "_a_b_c",
		"Урок 1: Введение":       "Урок_1_Введение",
		"日本語の動画":                 "日本語の動画",
		"हिन्दी":                 "हिन्दी",
		strings.Repeat("語", 100): strings.Repeat("語", 80),
	} {
		assert.Equal(t, want, yt.normalizeFileName(title), title)
	}
}

func TestSaveVideosToCSV(t *testing.T) {
	yt := NewYouTube()

	t.Run("sanitizes formula titles and preserves video IDs", func(t *testing.T) {
		out := filepath.Join(t.TempDir(), "playlist.csv")
		videos := []*VideoMeta{
			{Id: "-abc123", Title: "Normal title"},
			nil,
			{Id: "v1", Title: "=CMD()"},
			{Id: "v2", Title: "+SUM(A1:A2)"},
			{Id: "v3", Title: "-1+1"},
			{Id: "v4", Title: "@mention"},
			{Id: "v5", Title: "\t=CMD()"},
			{Id: "v6", Title: "\r=CMD()"},
			{Id: "v7", Title: " =CMD()"},
			{Id: "v8", Title: "\tTabbed"},
		}
		require.NoError(t, yt.SaveVideosToCSV(out, videos))
		data, err := os.ReadFile(out)
		require.NoError(t, err)
		records, err := csv.NewReader(strings.NewReader(string(data))).ReadAll()
		require.NoError(t, err)
		want := [][]string{
			{"VideoID", "Title"},
			{"-abc123", "Normal title"},
			{"v1", "'=CMD()"},
			{"v2", "'+SUM(A1:A2)"},
			{"v3", "'-1+1"},
			{"v4", "'@mention"},
			{"v5", "'\t=CMD()"},
			{"v6", "'\r=CMD()"},
			{"v7", "' =CMD()"},
			{"v8", "'\tTabbed"},
		}
		assert.Equal(t, want, records)
	})

	t.Run("refuses to overwrite existing file", func(t *testing.T) {
		out := filepath.Join(t.TempDir(), "existing.csv")
		require.NoError(t, os.WriteFile(out, []byte("keep me"), 0o600))

		err := yt.SaveVideosToCSV(out, []*VideoMeta{{Id: "v1", Title: "Title"}})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "already exists")

		data, readErr := os.ReadFile(out)
		require.NoError(t, readErr)
		assert.Equal(t, "keep me", string(data))
	})

	t.Run("nonexistent directory returns error", func(t *testing.T) {
		out := filepath.Join(t.TempDir(), "missing", "playlist.csv")
		err := yt.SaveVideosToCSV(out, []*VideoMeta{{Id: "v1", Title: "Title"}})
		require.Error(t, err)
	})
}

func TestFetchAndSavePlaylist(t *testing.T) {
	t.Run("saves CSV on success", func(t *testing.T) {
		yt := newMockYouTubeServer(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{"items":[{"snippet":{"resourceId":{"videoId":"vid1"},"title":"=Formula"}}]}`)
		})

		out := filepath.Join(t.TempDir(), "out.csv")
		require.NoError(t, yt.FetchAndSavePlaylist("pl-1", out))
		data, err := os.ReadFile(out)
		require.NoError(t, err)
		assert.Equal(t, "VideoID,Title\nvid1,'=Formula\n", string(data))
	})

	t.Run("formats API error with %w cleanly", func(t *testing.T) {
		yt := newMockYouTubeServer(t, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusForbidden)
			fmt.Fprint(w, `{"error":{"code":403,"message":"forbidden"}}`)
		})

		out := filepath.Join(t.TempDir(), "out.csv")
		err := yt.FetchAndSavePlaylist("pl-1", out)
		require.Error(t, err)
		assert.NotContains(t, err.Error(), "%!w")
		var apiErr *googleapi.Error
		assert.True(t, errors.As(err, &apiErr))
		assert.Equal(t, http.StatusForbidden, apiErr.Code)
	})

	t.Run("existing file fails before API call", func(t *testing.T) {
		var calls atomic.Int32
		yt := newMockYouTubeServer(t, func(w http.ResponseWriter, r *http.Request) {
			calls.Add(1)
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprint(w, `{"items":[]}`)
		})

		out := filepath.Join(t.TempDir(), "exists.csv")
		require.NoError(t, os.WriteFile(out, []byte("original"), 0o600))

		err := yt.FetchAndSavePlaylist("pl-1", out)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "already exists")
		assert.Equal(t, int32(0), calls.Load())
		data, readErr := os.ReadFile(out)
		require.NoError(t, readErr)
		assert.Equal(t, "original", string(data))
	})
}

func TestGrabMetadataNilStatistics(t *testing.T) {
	yt := newMockYouTubeServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		require.Equal(t, "/youtube/v3/videos", r.URL.Path)
		fmt.Fprint(w, `{"items":[{"id":"vid1","snippet":{"title":"No Stats"}}]}`)
	})

	meta, err := yt.GrabMetadata("vid1")
	require.NoError(t, err)
	assert.Equal(t, "vid1", meta.Id)
	assert.Equal(t, "No Stats", meta.Title)
	assert.Equal(t, uint64(0), meta.ViewCount)
	assert.Equal(t, uint64(0), meta.LikeCount)
}
