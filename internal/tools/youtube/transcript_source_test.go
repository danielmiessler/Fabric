package youtube

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const transcriptFetchTestBody = `{"ok":true,"data":{"language":"en","segments":[` +
	`{"start":1.36,"duration":1.68,"text":"We're no strangers to love"},{"start":18.64,"duration":3.24,"text":"You know the rules"}]}}`

// setTranscriptFetch sets the TranscriptFetch key of yt and sends its TranscriptFetch requests to handler.
func setTranscriptFetch(t *testing.T, yt *YouTube, handler http.HandlerFunc) {
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	yt.TranscriptFetch.ApiKey.Value = "secret"
	yt.TranscriptFetch.BaseURL = server.URL
}

func TestGrabTranscriptUsesTranscriptFetchWhenOnlyItsKeyIsSet(t *testing.T) {
	yt := NewYouTube()
	setTranscriptFetch(t, yt, func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(transcriptFetchTestBody)) })
	installFakeYtDlp(t)

	got, err := yt.GrabTranscriptWithArgs("dQw4w9WgXcQ", "en", "")
	if err != nil || got != "We're no strangers to love You know the rules" {
		t.Fatalf("unexpected transcript %q, error %v", got, err)
	}
	got, err = yt.GrabTranscriptWithTimestampsWithArgs("dQw4w9WgXcQ", "en", "")
	if err != nil || got != "[00:00:01] We're no strangers to love\n[00:00:18] You know the rules" {
		t.Fatalf("unexpected timestamped transcript %q, error %v", got, err)
	}
}

func TestTaplineGoesBeforeTranscriptFetch(t *testing.T) {
	yt := newTaplineYouTube(t, func(w http.ResponseWriter, r *http.Request) { writeTaplineSubtitles(w, "en") })
	setTranscriptFetch(t, yt, func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("TranscriptFetch was called although Tapline answered")
	})

	if _, err := yt.GrabTranscriptWithArgs("dQw4w9WgXcQ", "en", ""); err != nil {
		t.Fatalf("GrabTranscriptWithArgs returned error: %v", err)
	}
}

func TestTranscriptFetchAnswersWhenTaplineFails(t *testing.T) {
	yt := newTaplineYouTube(t, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusPaymentRequired) })
	setTranscriptFetch(t, yt, func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(transcriptFetchTestBody)) })
	installFakeYtDlp(t)
	log := captureLog(t)

	got, err := yt.GrabTranscriptWithArgs("dQw4w9WgXcQ", "en", "")
	if err != nil || got != "We're no strangers to love You know the rules" {
		t.Fatalf("unexpected transcript %q, error %v", got, err)
	}
	if !strings.Contains(log.String(), "Tapline transcript failed, falling back to TranscriptFetch") {
		t.Fatalf("expected a message naming both sources, got %q", log.String())
	}
}

func TestGrabTranscriptReturnsEveryErrorWhenAllSourcesFail(t *testing.T) {
	yt := newTaplineYouTube(t, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusPaymentRequired) })
	setTranscriptFetch(t, yt, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusUnauthorized) })
	t.Setenv("PATH", t.TempDir())
	log := captureLog(t)

	_, err := yt.GrabTranscriptWithArgs("dQw4w9WgXcQ", "en", "")
	if err == nil {
		t.Fatal("expected an error")
	}
	for _, want := range []string{"Tapline: ", "402", "TranscriptFetch: ", "401", "yt-dlp"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("expected %q in the error, got %v", want, err)
		}
	}
	if !strings.Contains(log.String(), "TranscriptFetch transcript failed, falling back to yt-dlp") {
		t.Fatalf("expected a message naming yt-dlp, got %q", log.String())
	}
}

const suprsonicTestBody = `{"success":true,"data":{"captions":{"language":"en","lines":[` +
	`{"start":1.36,"end":3.04,"text":"We're no strangers to love"},{"start":18.64,"end":21.88,"text":"You know the rules"}]}}}`

// setSuprsonic sets the Suprsonic key of yt and sends its Suprsonic requests to handler.
func setSuprsonic(t *testing.T, yt *YouTube, handler http.HandlerFunc) {
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	yt.Suprsonic.ApiKey.Value = "secret"
	yt.Suprsonic.BaseURL = server.URL
}

func TestGrabTranscriptUsesSuprsonicWhenOnlyItsKeyIsSet(t *testing.T) {
	yt := NewYouTube()
	setSuprsonic(t, yt, func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(suprsonicTestBody)) })
	installFakeYtDlp(t)

	got, err := yt.GrabTranscriptWithArgs("dQw4w9WgXcQ", "en", "")
	if err != nil || got != "We're no strangers to love You know the rules" {
		t.Fatalf("unexpected transcript %q, error %v", got, err)
	}
	got, err = yt.GrabTranscriptWithTimestampsWithArgs("dQw4w9WgXcQ", "en", "")
	if err != nil || got != "[00:00:01] We're no strangers to love\n[00:00:18] You know the rules" {
		t.Fatalf("unexpected timestamped transcript %q, error %v", got, err)
	}
}

func TestTranscriptFetchGoesBeforeSuprsonic(t *testing.T) {
	yt := NewYouTube()
	setTranscriptFetch(t, yt, func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(transcriptFetchTestBody)) })
	setSuprsonic(t, yt, func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("Suprsonic was called although TranscriptFetch answered")
	})
	installFakeYtDlp(t)

	if _, err := yt.GrabTranscriptWithArgs("dQw4w9WgXcQ", "en", ""); err != nil {
		t.Fatalf("GrabTranscriptWithArgs returned error: %v", err)
	}
}

func TestSuprsonicAnswersWhenTheSourcesBeforeItFail(t *testing.T) {
	yt := newTaplineYouTube(t, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusPaymentRequired) })
	setTranscriptFetch(t, yt, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusUnauthorized) })
	setSuprsonic(t, yt, func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(suprsonicTestBody)) })
	installFakeYtDlp(t)
	log := captureLog(t)

	got, err := yt.GrabTranscriptWithArgs("dQw4w9WgXcQ", "en", "")
	if err != nil || got != "We're no strangers to love You know the rules" {
		t.Fatalf("unexpected transcript %q, error %v", got, err)
	}
	if !strings.Contains(log.String(), "TranscriptFetch transcript failed, falling back to Suprsonic: TranscriptFetch: ") {
		t.Fatalf("expected a message naming both sources, got %q", log.String())
	}
}

func TestASuprsonicErrorIsReturnedWithTheYtDlpError(t *testing.T) {
	yt := NewYouTube()
	setSuprsonic(t, yt, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusUnauthorized) })
	t.Setenv("PATH", t.TempDir())
	log := captureLog(t)

	_, err := yt.GrabTranscriptWithArgs("dQw4w9WgXcQ", "en", "")
	if err == nil {
		t.Fatal("expected an error")
	}
	for _, want := range []string{"Suprsonic: ", "401", "yt-dlp"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("expected %q in the error, got %v", want, err)
		}
	}
	if !strings.Contains(log.String(), "Suprsonic transcript failed, falling back to yt-dlp: Suprsonic: ") {
		t.Fatalf("expected a message naming yt-dlp, got %q", log.String())
	}
}

const getYouTubeTranscriptTestBody = `{"success":true,"data":{"language_code":"en","segments":[` +
	`{"start":1.36,"duration":1.68,"text":"We're no strangers to love"},{"start":18.64,"duration":3.24,"text":"You know the rules"}]}}`

// setGetYouTubeTranscript sets the GetYouTubeTranscript key of yt and sends its GetYouTubeTranscript requests to handler.
func setGetYouTubeTranscript(t *testing.T, yt *YouTube, handler http.HandlerFunc) {
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	yt.GetYouTubeTranscript.ApiKey.Value = "secret"
	yt.GetYouTubeTranscript.BaseURL = server.URL
}

func TestGrabTranscriptUsesGetYouTubeTranscriptWhenOnlyItsKeyIsSet(t *testing.T) {
	yt := NewYouTube()
	setGetYouTubeTranscript(t, yt, func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(getYouTubeTranscriptTestBody)) })
	installFakeYtDlp(t)

	got, err := yt.GrabTranscriptWithArgs("dQw4w9WgXcQ", "en", "")
	if err != nil || got != "We're no strangers to love You know the rules" {
		t.Fatalf("unexpected transcript %q, error %v", got, err)
	}
	got, err = yt.GrabTranscriptWithTimestampsWithArgs("dQw4w9WgXcQ", "en", "")
	if err != nil || got != "[00:00:01] We're no strangers to love\n[00:00:18] You know the rules" {
		t.Fatalf("unexpected timestamped transcript %q, error %v", got, err)
	}
}

func TestSuprsonicGoesBeforeGetYouTubeTranscript(t *testing.T) {
	yt := NewYouTube()
	setSuprsonic(t, yt, func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(suprsonicTestBody)) })
	setGetYouTubeTranscript(t, yt, func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("GetYouTubeTranscript was called although Suprsonic answered")
	})
	installFakeYtDlp(t)

	if _, err := yt.GrabTranscriptWithArgs("dQw4w9WgXcQ", "en", ""); err != nil {
		t.Fatalf("GrabTranscriptWithArgs returned error: %v", err)
	}
}

func TestGetYouTubeTranscriptAnswersWhenTheSourcesBeforeItFail(t *testing.T) {
	yt := newTaplineYouTube(t, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusPaymentRequired) })
	setTranscriptFetch(t, yt, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusUnauthorized) })
	setSuprsonic(t, yt, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusUnauthorized) })
	setGetYouTubeTranscript(t, yt, func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte(getYouTubeTranscriptTestBody)) })
	installFakeYtDlp(t)
	log := captureLog(t)

	got, err := yt.GrabTranscriptWithArgs("dQw4w9WgXcQ", "en", "")
	if err != nil || got != "We're no strangers to love You know the rules" {
		t.Fatalf("unexpected transcript %q, error %v", got, err)
	}
	if !strings.Contains(log.String(), "Suprsonic transcript failed, falling back to GetYouTubeTranscript: Suprsonic: ") {
		t.Fatalf("expected a message naming both sources, got %q", log.String())
	}
}

func TestSuprsonicKeepsCaptionTextWithAngleBrackets(t *testing.T) {
	yt := NewYouTube()
	setSuprsonic(t, yt, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"success":true,"data":{"captions":{"language":"en","lines":[` +
			`{"start":0,"end":1,"text":"if a < b and c > d then"},{"start":1,"end":2,"text":"a --> b"}]}}}`))
	})
	installFakeYtDlp(t)

	got, err := yt.GrabTranscriptWithArgs("dQw4w9WgXcQ", "en", "")
	if err != nil || got != "if a < b and c > d then a --> b" {
		t.Fatalf("unexpected transcript %q, error %v", got, err)
	}
}

func TestTheLanguageMessageEscapesTheLanguages(t *testing.T) {
	yt := NewYouTube()
	setSuprsonic(t, yt, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(strings.Replace(suprsonicTestBody, `"language":"en"`, `"language":"de\n\u001b[31m"`, 1)))
	})
	installFakeYtDlp(t)
	log := captureLog(t)

	if _, err := yt.GrabTranscriptWithArgs("dQw4w9WgXcQ", "fr\nfake", ""); err != nil {
		t.Fatalf("GrabTranscriptWithArgs returned error: %v", err)
	}
	if want := `no "fr\nfake" subtitles; using the "de\n\x1b[31m" track`; !strings.Contains(log.String(), want) {
		t.Fatalf("expected %q in the log, got %q", want, log.String())
	}
}
