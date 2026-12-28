package transcriptfetch

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/danielmiessler/fabric/internal/tools/transcriptutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const languageUnavailable = `{"ok":false,"error":{"code":"language_unavailable","number":1422,"message":"No track in that language.","details":{"available":[{"code":"de","name":"German","auto":false}]}}}`

func newTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	client := NewClient()
	client.ApiKey.Value = "secret"
	client.BaseURL = server.URL
	return client
}

func decodeRequest(t *testing.T, r *http.Request) (ret map[string]any) {
	assert.NoError(t, json.NewDecoder(r.Body).Decode(&ret))
	return
}

func TestGrabSubtitlesVTTSendsTheRequestAndWritesVTT(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/api/v2/transcripts/video", r.URL.Path)
		assert.Equal(t, "Bearer secret", r.Header.Get("Authorization"))
		assert.Equal(t, "fabric-youtube-transcriptfetch", r.Header.Get("User-Agent"))
		assert.Equal(t, map[string]any{"video": "dQw4w9WgXcQ", "mode": "captions", "language": "en"}, decodeRequest(t, r))
		_, _ = w.Write([]byte(`{"ok":true,"data":{"language":"en","segments":[{"start":1.36,"duration":1.68,"text":"We're no\nstrangers to love"},{"start":3661.9996,"duration":2,"text":"You know"}]}}`))
	})

	got, err := client.GrabSubtitlesVTT("dQw4w9WgXcQ", "en", []string{"*"})
	require.NoError(t, err)
	require.Equal(t, &transcriptutil.Subtitles{
		VTT:      "WEBVTT\n\n00:00:01.360 --> 00:00:03.040\nWe're no strangers to love\n\n01:01:02.000 --> 01:01:04.000\nYou know\n",
		Language: "en",
	}, got)
}

func TestGrabSubtitlesVTTWalksTheFallbackLanguages(t *testing.T) {
	var asked []any
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		language, sent := decodeRequest(t, r)["language"]
		asked = append(asked, language)
		if sent {
			w.WriteHeader(http.StatusUnprocessableEntity)
			_, _ = w.Write([]byte(languageUnavailable))
			return
		}
		_, _ = w.Write([]byte(`{"ok":true,"data":{"language":"de","segments":[{"start":0,"duration":1,"text":"Hallo"}]}}`))
	})

	got, err := client.GrabSubtitlesVTT("dQw4w9WgXcQ", "pt-BR", []string{"pt", "*"})
	require.NoError(t, err)
	require.Equal(t, "de", got.Language)
	require.Equal(t, []any{"pt-BR", "pt", nil}, asked)
}

// An empty language and "*" both mean the spoken language, so the request must not repeat.
func TestGrabSubtitlesVTTDoesNotRepeatTheSpokenLanguage(t *testing.T) {
	for _, language := range []string{"", "*"} {
		t.Run("language="+language, func(t *testing.T) {
			requests := 0
			client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				requests++
				w.WriteHeader(http.StatusUnprocessableEntity)
				_, _ = w.Write([]byte(languageUnavailable))
			})

			_, err := client.GrabSubtitlesVTT("dQw4w9WgXcQ", language, []string{"*"})
			require.ErrorIs(t, err, errLanguageUnavailable)
			require.Equal(t, 1, requests)
		})
	}
}

func TestGrabSubtitlesVTTStopsOnAnyOtherError(t *testing.T) {
	requests := 0
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		requests++
		w.WriteHeader(http.StatusUnprocessableEntity)
		_, _ = w.Write([]byte(`{"ok":false,"error":{"code":"no_captions","message":"This video has no captions."}}`))
	})

	got, err := client.GrabSubtitlesVTT("dQw4w9WgXcQ", "en", []string{"*"})
	require.ErrorContains(t, err, "TranscriptFetch: ")
	require.ErrorContains(t, err, "422")
	require.ErrorContains(t, err, "no_captions")
	require.Nil(t, got)
	require.Equal(t, 1, requests)
}

// The error text has a limit, but the client must find an error code that comes after that limit.
func TestGrabSubtitlesVTTBoundsAndEscapesTheErrorText(t *testing.T) {
	message := "a\n" + strings.Repeat("e", transcriptutil.MaxErrorTextBytes)
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnprocessableEntity)
		_, _ = w.Write([]byte("{\n\"error\":{\"message\":" + strconv.Quote(message) + `,"code":"language_unavailable"}}`))
	})

	_, err := client.GrabSubtitlesVTT("dQw4w9WgXcQ", "en", nil)
	require.ErrorIs(t, err, errLanguageUnavailable)
	require.ErrorContains(t, err, `"{\n\"error\"`)
	require.NotContains(t, err.Error(), strings.Repeat("e", transcriptutil.MaxErrorTextBytes))
}

func TestGrabSubtitlesVTTReportsATranscriptWithoutSegments(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"ok":true,"data":{"language":"en","segments":[]}}`))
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

func TestTheClientRejectsAResponseAboveTheSizeLimit(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(strings.Repeat(" ", transcriptutil.MaxResponseBytes+1)))
	})

	_, err := client.GrabSubtitlesVTT("dQw4w9WgXcQ", "en", nil)
	require.ErrorIs(t, err, transcriptutil.ErrResponseTooLarge)
	require.ErrorContains(t, err, "TranscriptFetch: ")
}

func TestIsConfiguredNeedsAKey(t *testing.T) {
	var unset *Client
	require.False(t, unset.IsConfigured())
	client := NewClient()
	client.ApiKey.Value = ""
	require.False(t, client.IsConfigured())
	client.ApiKey.Value = "secret"
	require.True(t, client.IsConfigured())
	require.Equal(t, "TRANSCRIPTFETCH_API_KEY", client.ApiKey.EnvVariable)
}

func TestNewClientDefaults(t *testing.T) {
	client := NewClient()
	require.Equal(t, "https://transcriptfetch.com", client.BaseURL)
	require.False(t, client.ApiKey.Required)
	require.Equal(t, 60*time.Second, httpClient.Timeout)
}
