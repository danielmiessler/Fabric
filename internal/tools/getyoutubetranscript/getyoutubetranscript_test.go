package getyoutubetranscript

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/danielmiessler/fabric/internal/tools/transcriptutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	client := NewClient()
	client.ApiKey.Value = "secret"
	client.BaseURL = server.URL
	return client
}

func TestGrabSubtitlesVTTSendsTheRequestAndWritesVTT(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodGet, r.Method)
		assert.Equal(t, "/api/v1/transcript", r.URL.Path)
		assert.Equal(t, "Bearer secret", r.Header.Get("Authorization"))
		assert.Equal(t, "fabric-youtube-getyoutubetranscript", r.Header.Get("User-Agent"))
		assert.Equal(t, url.Values{"v": {"dQw4w9WgXcQ"}, "language": {"en"}, "timestamps": {"true"}, "mode": {"native"}}, r.URL.Query())
		_, _ = w.Write([]byte(`{"success":true,"data":{"language_code":"en","requested_language":"en","segments":[{"text":"We're no\nstrangers to love","start":1.36,"duration":1.68},{"text":"You know","start":3661.9996,"duration":2}]}}`))
	})

	got, err := client.GrabSubtitlesVTT("dQw4w9WgXcQ", "en", []string{"*"})
	require.NoError(t, err)
	require.Equal(t, &transcriptutil.Subtitles{
		VTT:      "WEBVTT\n\n00:00:01.360 --> 00:00:03.040\nWe're no strangers to love\n\n01:01:02.000 --> 01:01:04.000\nYou know\n",
		Language: "en",
	}, got)
}

// The API serves a track the video has when the requested one is missing, so one request is enough.
func TestGrabSubtitlesVTTReturnsTheTrackTheVideoHasWithOneRequest(t *testing.T) {
	var asked []string
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		asked = append(asked, r.URL.Query().Get("language"))
		_, _ = w.Write([]byte(`{"success":true,"data":{"language_code":"de","requested_language":"pt-BR","segments":[{"text":"Hallo","start":0,"duration":1}]}}`))
	})

	got, err := client.GrabSubtitlesVTT("dQw4w9WgXcQ", "pt_BR", []string{"pt", "*"})
	require.NoError(t, err)
	require.Equal(t, "de", got.Language)
	require.Equal(t, []string{"pt-BR"}, asked)
}

func TestGrabSubtitlesVTTLeavesOutTheLanguageForTheDefaultTrack(t *testing.T) {
	for _, language := range []string{"", "*"} {
		t.Run("language="+language, func(t *testing.T) {
			client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				assert.False(t, r.URL.Query().Has("language"))
				_, _ = w.Write([]byte(`{"success":true,"data":{"language_code":"en","segments":[{"text":"Hi","start":0,"duration":1}]}}`))
			})

			_, err := client.GrabSubtitlesVTT("dQw4w9WgXcQ", language, []string{"*"})
			require.NoError(t, err)
		})
	}
}

func TestGrabSubtitlesVTTReportsAnAPIError(t *testing.T) {
	requests := 0
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		requests++
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"success":false,"code":"TRANSCRIPT_DISABLED","message":"Transcripts are disabled for this video."}`))
	})

	got, err := client.GrabSubtitlesVTT("dQw4w9WgXcQ", "en", []string{"*"})
	require.ErrorContains(t, err, "GetYouTubeTranscript: ")
	require.ErrorContains(t, err, "404")
	require.ErrorContains(t, err, "TRANSCRIPT_DISABLED: Transcripts are disabled for this video")
	require.Nil(t, got)
	require.Equal(t, 1, requests)
}

func TestGrabSubtitlesVTTLeavesTheAccountLinksOutOfAnError(t *testing.T) {
	// The bodies are answers of the API.
	tests := map[string]struct {
		status int
		body   string
		want   string
	}{
		"no credits": {http.StatusPaymentRequired,
			`{"success":false,"code":"PAYMENT_REQUIRED","message":"You have used all your credits. Buy a top-up or upgrade your plan at https://getyoutubetranscript.com/dashboard?plans=developers#plans","creditsLeft":0,"topupCreditsLeft":0,"upgradeUrl":"https://getyoutubetranscript.com/dashboard?plans=developers#plans"}`,
			"PAYMENT_REQUIRED: You have used all your credits"},
		"wrong key": {http.StatusUnauthorized,
			`{"success":false,"code":"INVALID_API_KEY","message":"This API key is invalid or has been revoked. Check it or create a new one at https://getyoutubetranscript.com/developers","keysUrl":"https://getyoutubetranscript.com/developers","docsUrl":"https://getyoutubetranscript.com/docs"}`,
			"INVALID_API_KEY: This API key is invalid or has been revoked"},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(test.status)
				_, _ = w.Write([]byte(test.body))
			})

			_, err := client.GrabSubtitlesVTT("dQw4w9WgXcQ", "en", nil)
			require.ErrorContains(t, err, strconv.Itoa(test.status))
			require.ErrorContains(t, err, test.want)
			require.NotContains(t, err.Error(), "https://")
		})
	}
}

func TestGrabSubtitlesVTTBoundsAndEscapesTheErrorText(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte("a\n" + strings.Repeat("e", transcriptutil.MaxErrorTextBytes)))
	})

	_, err := client.GrabSubtitlesVTT("dQw4w9WgXcQ", "en", nil)
	require.ErrorContains(t, err, `"a\ne`)
	require.NotContains(t, err.Error(), strings.Repeat("e", transcriptutil.MaxErrorTextBytes))
}

func TestGrabSubtitlesVTTReportsATranscriptWithoutSegments(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"success":true,"data":{"language_code":"en","segments":[]}}`))
	})

	_, err := client.GrabSubtitlesVTT("dQw4w9WgXcQ", "en", nil)
	require.ErrorIs(t, err, errNoSegments)
}

func TestTheClientDoesNotFollowARedirect(t *testing.T) {
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("the key was sent to another host: %q", r.Header.Get("Authorization"))
	}))
	t.Cleanup(other.Close)
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, other.URL, http.StatusTemporaryRedirect)
	})

	_, err := client.GrabSubtitlesVTT("dQw4w9WgXcQ", "en", nil)
	require.ErrorContains(t, err, "307")
}

func TestIsConfiguredNeedsAKey(t *testing.T) {
	var missing *Client
	require.False(t, missing.IsConfigured())

	client := NewClient()
	client.ApiKey.Value = ""
	require.False(t, client.IsConfigured())
	client.ApiKey.Value = "secret"
	require.True(t, client.IsConfigured())
}
