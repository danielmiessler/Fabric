package tapline

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/danielmiessler/fabric/internal/tools/transcriptutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestClient(t *testing.T, apiKey string, handler http.HandlerFunc) *Client {
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	client := NewClient()
	client.ApiKey.Value = apiKey
	client.BaseURL = server.URL
	return client
}

func TestGrabSubtitlesVTTSendsKeyLanguagesAndUserAgent(t *testing.T) {
	client := newTestClient(t, "secret", func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/v1/youtube/videos/dQw4w9WgXcQ/subtitles", r.URL.Path)
		assert.Equal(t, "secret", r.Header.Get("X-API-Key"))
		assert.Equal(t, "fabric-youtube-tapline", r.Header.Get("User-Agent"))
		assert.Equal(t, "vtt", r.URL.Query().Get("subtitle_format"))
		assert.Equal(t, "pt-BR", r.URL.Query().Get("language"))
		assert.Equal(t, []string{"pt,*"}, r.URL.Query()["fallback_languages"])
		_, _ = w.Write([]byte(`{"transcript":"WEBVTT\n\n00:00:01.000 --> 00:00:02.000\nOlá\n","language":"pt"}`))
	})

	got, err := client.GrabSubtitlesVTT("dQw4w9WgXcQ", "pt-BR", []string{"pt", "*"})
	require.NoError(t, err)
	require.Equal(t, &transcriptutil.Subtitles{VTT: "WEBVTT\n\n00:00:01.000 --> 00:00:02.000\nOlá\n", Language: "pt"}, got)
}

func TestGrabMetadataDecodesFields(t *testing.T) {
	client := newTestClient(t, "secret", func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/v1/youtube/videos/dQw4w9WgXcQ/metadata", r.URL.Path)
		_, _ = w.Write([]byte(`{"video_id":"dQw4w9WgXcQ","title":"Never Gonna Give You Up","description":"The official video","upload_date":"2009-10-25","timestamp":1256453853,"channel_id":"UCuAXFkgsw1L7xaCfnd5JJOw","channel":"Rick Astley","tags":["rick astley"],"view_count":1843485670,"like_count":19528583}`))
	})

	got, err := client.GrabMetadata("dQw4w9WgXcQ")
	require.NoError(t, err)
	require.Equal(t, &Metadata{
		VideoId:     "dQw4w9WgXcQ",
		Title:       "Never Gonna Give You Up",
		Description: "The official video",
		UploadDate:  "2009-10-25",
		Timestamp:   1256453853,
		ChannelId:   "UCuAXFkgsw1L7xaCfnd5JJOw",
		Channel:     "Rick Astley",
		Tags:        []string{"rick astley"},
		ViewCount:   1843485670,
		LikeCount:   19528583,
	}, got)
}

func TestGrabMetadataRejectsAResponseWithoutVideoIdOrTitle(t *testing.T) {
	client := newTestClient(t, "secret", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"video_id":"dQw4w9WgXcQ"}`))
	})

	got, err := client.GrabMetadata("dQw4w9WgXcQ")
	require.ErrorIs(t, err, errEmptyMetadata)
	require.Nil(t, got)
}

func TestGrabCommentsReturnsTopLevelTextAndSkipsEmptyText(t *testing.T) {
	client := newTestClient(t, "secret", func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/v1/youtube/videos/dQw4w9WgXcQ/comments", r.URL.Path)
		_, _ = w.Write([]byte(`{"threads":[{"comment":{"text":"first"},"replies_cursor":null},{"comment":{"text":null}},{"comment":{"text":"second"},"replies_cursor":"abc"}]}`))
	})

	got, err := client.GrabComments("dQw4w9WgXcQ")
	require.NoError(t, err)
	require.Equal(t, []string{"first", "second"}, got)
}

func TestFetchPlaylistFollowsTheCursorToTheLastPage(t *testing.T) {
	var cursors []string
	client := newTestClient(t, "secret", func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/v1/youtube/playlist/PL123", r.URL.Path)
		cursors = append(cursors, r.URL.Query().Get("cursor"))
		if r.URL.Query().Get("cursor") == "" {
			_, _ = w.Write([]byte(`{"entries":[{"video_id":"a1","title":"One"}],"pagination":{"next_cursor":"page2","completion":null}}`))
			return
		}
		_, _ = w.Write([]byte(`{"entries":[{"video_id":"b2","title":"Two"}],"pagination":{"next_cursor":null,"completion":"exhausted"}}`))
	})

	got, err := client.FetchPlaylist("PL123")
	require.NoError(t, err)
	require.Equal(t, []PlaylistEntry{{VideoId: "a1", Title: "One"}, {VideoId: "b2", Title: "Two"}}, got)
	require.Equal(t, []string{"", "page2"}, cursors)
}

func TestFetchPlaylistStopsWhenTheCursorRepeats(t *testing.T) {
	var requests atomic.Int32
	client := newTestClient(t, "secret", func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		_, _ = w.Write([]byte(`{"entries":[{"video_id":"a1","title":"One"}],"pagination":{"next_cursor":"same","completion":null}}`))
	})

	got, err := client.FetchPlaylist("PL123")
	require.ErrorIs(t, err, errPlaylistCursorRepeat)
	require.Nil(t, got)
	require.Equal(t, int32(2), requests.Load())
}

func TestFetchPlaylistStopsAfterTheMaximumPageCount(t *testing.T) {
	var requests atomic.Int32
	client := newTestClient(t, "secret", func(w http.ResponseWriter, r *http.Request) {
		n := requests.Add(1)
		_, _ = w.Write([]byte(`{"entries":[{"video_id":"a1","title":"One"}],"pagination":{"next_cursor":"page` + strconv.Itoa(int(n)) + `"}}`))
	})

	_, err := client.FetchPlaylist("PL123")
	require.ErrorIs(t, err, errPlaylistTooManyPages)
	require.Equal(t, int32(maxPlaylistPages), requests.Load())
}

func TestFetchPlaylistStopsOnAnEmptyPage(t *testing.T) {
	var requests atomic.Int32
	client := newTestClient(t, "secret", func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		_, _ = w.Write([]byte(`{"entries":[],"pagination":{"next_cursor":"more"}}`))
	})

	got, err := client.FetchPlaylist("PL123")
	require.NoError(t, err)
	require.Empty(t, got)
	require.Equal(t, int32(1), requests.Load())
}

func TestFetchPlaylistReportsTheDepthLimit(t *testing.T) {
	client := newTestClient(t, "secret", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"entries":[{"video_id":"a1","title":"One"}],"pagination":{"next_cursor":null,"completion":"depth_limit"}}`))
	})

	_, err := client.FetchPlaylist("PL123")
	require.ErrorIs(t, err, errPlaylistDepthLimit)
}

func TestGetJSONReturnsAQuotedAPIErrorNamingTapline(t *testing.T) {
	client := newTestClient(t, "bad", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte("Invalid API key.\x1b[31m\nfake log line"))
	})

	_, err := client.GrabComments("dQw4w9WgXcQ")
	require.ErrorContains(t, err, "Tapline: ")
	require.ErrorContains(t, err, "401")
	require.ErrorContains(t, err, `"Invalid API key.\x1b[31m\nfake log line"`)
}

func TestGetJSONDoesNotFollowARedirect(t *testing.T) {
	var redirectedKey atomic.Value
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		redirectedKey.Store(r.Header.Get("X-API-Key"))
	}))
	t.Cleanup(target.Close)
	client := newTestClient(t, "secret", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL, http.StatusFound)
	})

	_, err := client.GrabComments("dQw4w9WgXcQ")
	require.ErrorContains(t, err, "302")
	require.Nil(t, redirectedKey.Load())
}

func TestIsConfiguredOnlyWithKey(t *testing.T) {
	client := NewClient()
	require.False(t, client.IsConfigured())
	client.ApiKey.Value = "secret"
	require.True(t, client.IsConfigured())
	var unset *Client
	require.False(t, unset.IsConfigured())
}

func TestEnvVariableIsTaplineAPIKey(t *testing.T) {
	require.Equal(t, "TAPLINE_API_KEY", NewClient().ApiKey.EnvVariable)
}

func TestNewClientDefaults(t *testing.T) {
	client := NewClient()
	require.Equal(t, "https://api.tapline.sh", client.BaseURL)
	require.False(t, client.ApiKey.Required)
	require.Equal(t, 60*time.Second, httpClient.Timeout)
}
