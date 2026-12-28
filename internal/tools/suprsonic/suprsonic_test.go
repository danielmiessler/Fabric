package suprsonic

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/danielmiessler/fabric/internal/tools/transcriptutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const languageMissing = `{"success":true,"data":{"captions":null,"captions_languages":["en","de"],"captions_note":"This video has no captions in that language."},"credits_used":1}`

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
		assert.Equal(t, "/v1/video/info", r.URL.Path)
		assert.Equal(t, "Bearer secret", r.Header.Get("Authorization"))
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))
		assert.Equal(t, "fabric-youtube-suprsonic", r.Header.Get("User-Agent"))
		assert.Equal(t, map[string]any{"url": "https://www.youtube.com/watch?v=dQw4w9WgXcQ", "captions": "en", "caption_times": true}, decodeRequest(t, r))
		_, _ = w.Write([]byte(`{"success":true,"data":{"captions":{"language":"en","automatic":false,"transcript":"We're no strangers to love You know","lines":[{"start":1.36,"end":3.04,"text":"We're no\nstrangers to love"},{"start":3661.9996,"end":3664,"text":"You know"}]},"captions_languages":[]},"credits_used":1}`))
	})

	got, err := client.GrabSubtitlesVTT("dQw4w9WgXcQ", "en", []string{"*"})
	require.NoError(t, err)
	require.Equal(t, &transcriptutil.Subtitles{
		VTT:      "WEBVTT\n\n00:00:01.360 --> 00:00:03.040\nWe're no strangers to love\n\n01:01:02.000 --> 01:01:04.000\nYou know\n",
		Language: "en",
	}, got)
}

// The response does not list "pt", so a request for "pt" after "pt-BR" would only cost another credit.
func TestGrabSubtitlesVTTFallsBackToTheSpokenLanguage(t *testing.T) {
	var asked []any
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		request := decodeRequest(t, r)
		asked = append(asked, request)
		if request["captions"] != "original" {
			_, _ = w.Write([]byte(languageMissing))
			return
		}
		_, _ = w.Write([]byte(`{"success":true,"data":{"captions":{"language":"de","lines":[{"start":0,"end":1,"text":"Hallo"}]}}}`))
	})

	got, err := client.GrabSubtitlesVTT("dQw4w9WgXcQ", "pt_BR", []string{"pt", "*"})
	require.NoError(t, err)
	require.Equal(t, &transcriptutil.Subtitles{VTT: "WEBVTT\n\n00:00:00.000 --> 00:00:01.000\nHallo\n", Language: "de"}, got)
	const videoURL = "https://www.youtube.com/watch?v=dQw4w9WgXcQ"
	require.Equal(t, []any{
		map[string]any{"url": videoURL, "captions": "pt-BR", "caption_times": true},
		map[string]any{"url": videoURL, "captions": "original", "caption_times": true},
	}, asked)
}

func TestGrabSubtitlesVTTAsksForAPrimaryLanguageThatTheResponseLists(t *testing.T) {
	var asked []any
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		language := decodeRequest(t, r)["captions"]
		asked = append(asked, language)
		if language != "pt" {
			_, _ = w.Write([]byte(`{"success":true,"data":{"captions":null,"captions_languages":["pt","en"]}}`))
			return
		}
		_, _ = w.Write([]byte(`{"success":true,"data":{"captions":{"language":"pt","lines":[{"start":0,"end":1,"text":"Olá"}]}}}`))
	})

	got, err := client.GrabSubtitlesVTT("dQw4w9WgXcQ", "pt-BR", []string{"pt", "*"})
	require.NoError(t, err)
	require.Equal(t, "pt", got.Language)
	require.Equal(t, []any{"pt-BR", "pt"}, asked)
}

func TestGrabSubtitlesVTTIgnoresCaseWhenItSkipsAPrimaryLanguage(t *testing.T) {
	requests := 0
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		requests++
		_, _ = w.Write([]byte(`{"success":true,"data":{"captions":null,"captions_languages":["de"]}}`))
	})

	_, err := client.GrabSubtitlesVTT("dQw4w9WgXcQ", "EN-us", []string{"en"})
	require.ErrorIs(t, err, errLanguageUnavailable)
	require.Equal(t, 1, requests)
}

func TestGrabSubtitlesVTTReportsAFailureOfTheSecondRequest(t *testing.T) {
	for name, test := range map[string]struct{ body, want string }{
		"no track":        {languageMissing, errLanguageUnavailable.Error() + `: "en, de"`},
		"no list":         {`{"success":true,"data":{}}`, errLanguagesUnknown.Error()},
		"empty list":      {`{"success":true,"data":{"captions_languages":[]}}`, errNoCaptions.Error()},
		"track, no lines": {`{"success":true,"data":{"captions":{"language":"en"}}}`, errNoSegments.Error()},
		"API error":       {`{"success":false,"error":{"status":402,"detail":"No credits left."}}`, "No credits left."},
	} {
		t.Run(name, func(t *testing.T) {
			requests := 0
			client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				requests++
				if requests == 1 {
					_, _ = w.Write([]byte(languageMissing))
					return
				}
				_, _ = w.Write([]byte(test.body))
			})

			got, err := client.GrabSubtitlesVTT("dQw4w9WgXcQ", "pt-BR", []string{"pt", "*"})
			require.ErrorContains(t, err, test.want)
			require.Nil(t, got)
			require.Equal(t, 2, requests)
		})
	}
}

func TestGrabSubtitlesVTTEscapesTheAvailableLanguages(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"success":true,"data":{"captions":null,"captions_languages":["de\nfake log line"]}}`))
	})

	_, err := client.GrabSubtitlesVTT("dQw4w9WgXcQ", "en", nil)
	require.EqualError(t, err, errLanguageUnavailable.Error()+`: "de\nfake log line"`)
}

func TestGrabSubtitlesVTTReportsAConnectionFailureWithoutTheKey(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	server.Close()
	client := NewClient()
	client.ApiKey.Value = "secret"
	client.BaseURL = server.URL

	got, err := client.GrabSubtitlesVTT("dQw4w9WgXcQ", "en", nil)
	require.ErrorContains(t, err, "Suprsonic: ")
	require.NotContains(t, err.Error(), "secret")
	require.Nil(t, got)
}

// An empty language and "*" both mean the spoken language, so the request must not repeat.
func TestGrabSubtitlesVTTDoesNotRepeatTheSpokenLanguage(t *testing.T) {
	for _, language := range []string{"", "*"} {
		t.Run("language="+language, func(t *testing.T) {
			requests := 0
			client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				requests++
				assert.Equal(t, "original", decodeRequest(t, r)["captions"])
				_, _ = w.Write([]byte(languageMissing))
			})

			_, err := client.GrabSubtitlesVTT("dQw4w9WgXcQ", language, []string{"*"})
			require.ErrorIs(t, err, errLanguageUnavailable)
			require.EqualError(t, err, errLanguageUnavailable.Error()+`: "en, de"`)
			require.Equal(t, 1, requests)
		})
	}
}

func TestGrabSubtitlesVTTStopsWhenTheVideoHasNoCaptions(t *testing.T) {
	requests := 0
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		requests++
		_, _ = w.Write([]byte(`{"success":true,"data":{"captions":null,"captions_languages":[]},"credits_used":0}`))
	})

	got, err := client.GrabSubtitlesVTT("dQw4w9WgXcQ", "en", []string{"*"})
	require.ErrorIs(t, err, errNoCaptions)
	require.ErrorContains(t, err, "Suprsonic: ")
	require.Nil(t, got)
	require.Equal(t, 1, requests)
}

// The public API reference names captions_note but not captions_languages, so a response without the
// list does not show that the video has no captions. Another request could cost a credit.
func TestGrabSubtitlesVTTStopsWhenTheResponseDoesNotListTheLanguages(t *testing.T) {
	for name, test := range map[string]struct{ data, want string }{
		"note without a list": {`{"captions":null,"captions_note":"This video has captions in: en, de."}`, `: "This video has captions in: en, de."`},
		"null list":           {`{"captions":null,"captions_languages":null,"captions_note":"Not in\nthat language."}`, `: "Not in\nthat language."`},
		"no note":             {`{"captions":null}`, ""},
	} {
		t.Run(name, func(t *testing.T) {
			requests := 0
			client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				requests++
				_, _ = w.Write([]byte(`{"success":true,"data":` + test.data + `}`))
			})

			got, err := client.GrabSubtitlesVTT("dQw4w9WgXcQ", "pt", []string{"*"})
			require.ErrorIs(t, err, errLanguagesUnknown)
			require.NotErrorIs(t, err, errNoCaptions)
			require.ErrorContains(t, err, "Suprsonic: ")
			require.EqualError(t, err, errLanguagesUnknown.Error()+test.want)
			require.Nil(t, got)
			require.Equal(t, 1, requests)
		})
	}
}

func TestGrabSubtitlesVTTReportsAFailedRequest(t *testing.T) {
	for name, test := range map[string]struct {
		status int
		body   string
		want   []string
	}{
		"failure with HTTP 200": {http.StatusOK, `{"success":false,"error":{"title":"Video info extraction failed","detail":"The video is private.","status":502}}`,
			[]string{"502", "The video is private."}},
		"failure with HTTP 200 and no status": {http.StatusOK, `{"success":false,"data":null,"error":{"detail":"The video is private."},"metadata":null,"credits_used":0}`,
			[]string{"200", "The video is private."}},
		"failure with HTTP 200 and no error": {http.StatusOK, `{"success":false,"data":null,"error":null}`,
			[]string{errNotSuccessful.Error()}},
		"empty object": {http.StatusOK, `{}`, []string{errNotSuccessful.Error()}},
		"title without detail": {http.StatusTooManyRequests, `{"success":false,"error":{"title":"Too many requests"}}`,
			[]string{"429", "Too many requests"}},
		"bad key": {http.StatusUnauthorized, `{"success":false,"error":{"title":"Unauthorized","detail":"Unknown API key."}}`,
			[]string{"401", "Unknown API key."}},
		"no credits": {http.StatusPaymentRequired, `{"success":false,"error":{"detail":"No credits left.","alternative_action":"Pay at https://example.com/personal"}}`,
			[]string{"402", "No credits left."}},
		"bad key in a detail object": {http.StatusUnauthorized, `{"detail":{"title":"Unauthorized","status":401,"detail":"Unknown API key."}}`,
			[]string{"401", "Unknown API key."}},
		"no credits in a detail object": {http.StatusPaymentRequired, `{"detail":{"title":"Insufficient credits","status":402,"detail":null,"payment_url":"https://example.com/personal"}}`,
			[]string{"402", "Insufficient credits"}},
		"detail list": {http.StatusUnprocessableEntity, `{"detail":[{"loc":["body","url"],"msg":"private page"}]}`,
			[]string{"422", "Unprocessable Entity"}},
		"not JSON": {http.StatusBadGateway, `<html>private page</html>`, []string{"502", "Bad Gateway"}},
	} {
		t.Run(name, func(t *testing.T) {
			requests := 0
			client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				requests++
				w.WriteHeader(test.status)
				_, _ = w.Write([]byte(test.body))
			})

			got, err := client.GrabSubtitlesVTT("dQw4w9WgXcQ", "en", []string{"*"})
			require.ErrorContains(t, err, "Suprsonic: ")
			for _, want := range test.want {
				require.ErrorContains(t, err, want)
			}
			require.NotContains(t, err.Error(), "example.com")
			require.NotContains(t, err.Error(), "private page")
			require.NotContains(t, err.Error(), "secret")
			require.Nil(t, got)
			require.Equal(t, 1, requests)
		})
	}
}

func TestGrabSubtitlesVTTBoundsTheTextOfADetailObject(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"detail":{"detail":"` + strings.Repeat("e", transcriptutil.MaxErrorTextBytes+1) + `"}}`))
	})

	_, err := client.GrabSubtitlesVTT("dQw4w9WgXcQ", "en", nil)
	require.ErrorContains(t, err, `"`+strings.Repeat("e", transcriptutil.MaxErrorTextBytes)+`"`)
}

func TestGrabSubtitlesVTTReportsATranscriptWithoutSegments(t *testing.T) {
	client := newTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"success":true,"data":{"captions":{"language":"en","lines":[]}}}`))
	})

	_, err := client.GrabSubtitlesVTT("dQw4w9WgXcQ", "en", nil)
	require.ErrorIs(t, err, errNoSegments)
	require.ErrorContains(t, err, "Suprsonic: ")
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
	require.ErrorContains(t, err, "Suprsonic: ")
}

func TestIsConfiguredNeedsAKey(t *testing.T) {
	var unset *Client
	require.False(t, unset.IsConfigured())
	client := NewClient()
	client.ApiKey.Value = ""
	require.False(t, client.IsConfigured())
	client.ApiKey.Value = "secret"
	require.True(t, client.IsConfigured())
	require.Equal(t, "SUPRSONIC_API_KEY", client.ApiKey.EnvVariable)
}

func TestNewClientDefaults(t *testing.T) {
	client := NewClient()
	require.Equal(t, "https://suprsonic.ai", client.BaseURL)
	require.False(t, client.ApiKey.Required)
	require.Equal(t, 90*time.Second, httpClient.Timeout)
}
