package tapline

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func newTestServer(t *testing.T, handler http.HandlerFunc) {
	server := httptest.NewServer(handler)
	oldURL := baseURL
	baseURL = server.URL
	t.Cleanup(func() {
		baseURL = oldURL
		server.Close()
	})
}

func newTestClient(apiKey string) *Client {
	client := NewClient()
	client.ApiKey.Value = apiKey
	return client
}

func TestGrabSubtitlesVTTSendsKeyLanguagesAndUserAgent(t *testing.T) {
	newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/v1/youtube/videos/dQw4w9WgXcQ/subtitles", r.URL.Path)
		require.Equal(t, "secret", r.Header.Get("X-API-Key"))
		require.Equal(t, "fabric-youtube-tapline", r.Header.Get("User-Agent"))
		require.Equal(t, "vtt", r.URL.Query().Get("subtitle_format"))
		require.Equal(t, "pt-BR", r.URL.Query().Get("language"))
		require.Equal(t, []string{"pt", "*"}, r.URL.Query()["fallback_languages"])
		_, _ = w.Write([]byte(`{"transcript":"WEBVTT\n\n00:00:01.000 --> 00:00:02.000\nOlá\n","language":"pt-BR"}`))
	})

	got, err := newTestClient("secret").GrabSubtitlesVTT("dQw4w9WgXcQ", "pt-BR", []string{"pt", "*"})
	require.NoError(t, err)
	require.Equal(t, "WEBVTT\n\n00:00:01.000 --> 00:00:02.000\nOlá\n", got)
}

func TestGrabMetadataDecodesFields(t *testing.T) {
	newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/v1/youtube/videos/dQw4w9WgXcQ/metadata", r.URL.Path)
		_, _ = w.Write([]byte(`{"video_id":"dQw4w9WgXcQ","title":"Never Gonna Give You Up","description":"The official video","upload_date":"2009-10-25","timestamp":1256453853,"categories":["Music"],"channel_id":"UCuAXFkgsw1L7xaCfnd5JJOw","channel":"Rick Astley","tags":["rick astley"],"view_count":1843485670,"like_count":19528583}`))
	})

	got, err := newTestClient("secret").GrabMetadata("dQw4w9WgXcQ")
	require.NoError(t, err)
	require.Equal(t, &Metadata{
		VideoId:     "dQw4w9WgXcQ",
		Title:       "Never Gonna Give You Up",
		Description: "The official video",
		UploadDate:  "2009-10-25",
		Timestamp:   1256453853,
		Categories:  []string{"Music"},
		ChannelId:   "UCuAXFkgsw1L7xaCfnd5JJOw",
		Channel:     "Rick Astley",
		Tags:        []string{"rick astley"},
		ViewCount:   1843485670,
		LikeCount:   19528583,
	}, got)
}

func TestGrabCommentsReturnsTopLevelText(t *testing.T) {
	newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/v1/youtube/videos/dQw4w9WgXcQ/comments", r.URL.Path)
		_, _ = w.Write([]byte(`{"threads":[{"comment":{"text":"first"},"replies_cursor":null},{"comment":{"text":"second"},"replies_cursor":"abc"}]}`))
	})

	got, err := newTestClient("secret").GrabComments("dQw4w9WgXcQ")
	require.NoError(t, err)
	require.Equal(t, []string{"first", "second"}, got)
}

func TestFetchPlaylistFollowsTheCursorToTheLastPage(t *testing.T) {
	var cursors []string
	newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "/v1/youtube/playlist/PL123", r.URL.Path)
		cursors = append(cursors, r.URL.Query().Get("cursor"))
		if r.URL.Query().Get("cursor") == "" {
			_, _ = w.Write([]byte(`{"entries":[{"video_id":"a1","title":"One"}],"pagination":{"next_cursor":"page2","completion":null}}`))
			return
		}
		_, _ = w.Write([]byte(`{"entries":[{"video_id":"b2","title":"Two"}],"pagination":{"next_cursor":null,"completion":"exhausted"}}`))
	})

	got, err := newTestClient("secret").FetchPlaylist("PL123")
	require.NoError(t, err)
	require.Equal(t, []PlaylistEntry{{VideoId: "a1", Title: "One"}, {VideoId: "b2", Title: "Two"}}, got)
	require.Equal(t, []string{"", "page2"}, cursors)
}

func TestGetJSONReturnsAPIError(t *testing.T) {
	newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"code":"unauthorized","message":"Invalid API key."}`))
	})

	_, err := newTestClient("bad").GrabComments("dQw4w9WgXcQ")
	require.ErrorContains(t, err, "401")
	require.ErrorContains(t, err, "Invalid API key")
}

func TestIsConfiguredOnlyWithKey(t *testing.T) {
	require.False(t, newTestClient("").IsConfigured())
	require.True(t, newTestClient("secret").IsConfigured())
}

func TestEnvVariableIsTaplineAPIKey(t *testing.T) {
	require.Equal(t, "TAPLINE_API_KEY", NewClient().ApiKey.EnvVariable)
}
