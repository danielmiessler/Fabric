package youtube

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"reflect"
	"strings"
	"testing"

	"google.golang.org/api/option"
	"google.golang.org/api/youtube/v3"
)

const taplineTestVTT = "WEBVTT\nKind: captions\nLanguage: en\n\n00:00:01.360 --> 00:00:03.040\nWe're no strangers to love\n\n00:00:18.640 --> 00:00:21.880\nYou know the rules\n"

// routeTaplineToServer sends every request of the default transport, which the
// Tapline client uses, to a test server that runs handler.
func routeTaplineToServer(t *testing.T, handler http.HandlerFunc) {
	server := httptest.NewServer(handler)
	serverURL, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	oldTransport := http.DefaultTransport
	http.DefaultTransport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		r.URL.Scheme = serverURL.Scheme
		r.URL.Host = serverURL.Host
		return oldTransport.RoundTrip(r)
	})
	t.Cleanup(func() {
		http.DefaultTransport = oldTransport
		server.Close()
	})
}

// installFakeYtDlp puts first in PATH a yt-dlp that writes a VTT file with the text "from yt-dlp".
func installFakeYtDlp(t *testing.T) {
	binDir := t.TempDir()
	writeExecutable(t, binDir, "yt-dlp", "#!/usr/bin/env bash\nwhile [ $# -gt 0 ]; do if [ \"$1\" = -o ]; then out=\"$2\"; fi; shift; done\n"+
		"printf 'WEBVTT\\n\\n00:00:01.000 --> 00:00:02.000\\nfrom yt-dlp\\n' > \"$(dirname \"$out\")/video.en.vtt\"\n")
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestGrabTranscriptUsesTaplineFirstWhenKeySet(t *testing.T) {
	routeTaplineToServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/youtube/videos/dQw4w9WgXcQ/subtitles" {
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
		if got := r.URL.Query()["fallback_languages"]; strings.Join(got, ",") != "*" {
			t.Fatalf("expected fallback to any language, got %v", got)
		}
		_, _ = w.Write([]byte(`{"transcript":` + strings.ReplaceAll(`"`+taplineTestVTT+`"`, "\n", `\n`) + `}`))
	})
	installFakeYtDlp(t)

	yt := NewYouTube()
	yt.Tapline.ApiKey.Value = "secret"

	got, err := yt.GrabTranscriptWithArgs("dQw4w9WgXcQ", "en", "")
	if err != nil {
		t.Fatalf("GrabTranscriptWithArgs returned error: %v", err)
	}
	if got != "We're no strangers to love You know the rules" {
		t.Fatalf("unexpected transcript %q", got)
	}

	got, err = yt.GrabTranscriptWithTimestampsWithArgs("dQw4w9WgXcQ", "en", "")
	if err != nil {
		t.Fatalf("GrabTranscriptWithTimestampsWithArgs returned error: %v", err)
	}
	if !strings.Contains(got, "[00:00:01] We're no strangers to love") || !strings.Contains(got, "[00:00:18] You know the rules") {
		t.Fatalf("unexpected timestamped transcript %q", got)
	}
}

func TestGrabTranscriptFallsBackToYtDlpWhenTaplineFails(t *testing.T) {
	routeTaplineToServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusPaymentRequired)
		_, _ = w.Write([]byte(`{"code":"insufficient_credits"}`))
	})
	installFakeYtDlp(t)

	yt := NewYouTube()
	yt.Tapline.ApiKey.Value = "secret"

	got, err := yt.GrabTranscriptWithArgs("dQw4w9WgXcQ", "en", "")
	if err != nil || got != "from yt-dlp" {
		t.Fatalf("expected the yt-dlp transcript after the Tapline failure, got %q, error %v", got, err)
	}
}

func TestTaplineIsNotCalledWithoutItsKey(t *testing.T) {
	routeTaplineToServer(t, func(w http.ResponseWriter, r *http.Request) {
		t.Fatalf("Tapline was called without a key: %s", r.URL.Path)
	})
	t.Setenv("PATH", t.TempDir())

	yt := NewYouTube()

	if _, err := yt.GrabTranscriptWithArgs("dQw4w9WgXcQ", "en", ""); err == nil || !strings.Contains(err.Error(), "yt-dlp") {
		t.Fatalf("expected the yt-dlp error, got %v", err)
	}
	if _, err := yt.GrabComments("dQw4w9WgXcQ"); err == nil {
		t.Fatal("expected the YouTube API key error")
	}
}

func TestCommentsMetadataAndPlaylistUseTaplineWithoutYouTubeKey(t *testing.T) {
	routeTaplineToServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/youtube/videos/dQw4w9WgXcQ/comments":
			_, _ = w.Write([]byte(`{"threads":[{"comment":{"text":"first"}},{"comment":{"text":"second"}}]}`))
		case "/v1/youtube/videos/dQw4w9WgXcQ/metadata":
			_, _ = w.Write([]byte(`{"video_id":"dQw4w9WgXcQ","title":"Never Gonna Give You Up","description":"The official video","upload_date":"2009-10-25","timestamp":1256453853,"channel_id":"UCuAXFkgsw1L7xaCfnd5JJOw","channel":"Rick Astley","categories":["Music"],"tags":["rick astley"],"view_count":10,"like_count":2}`))
		case "/v1/youtube/playlist/PL123":
			_, _ = w.Write([]byte(`{"entries":[{"video_id":"a1","title":"Song: One!"}],"pagination":{"next_cursor":null}}`))
		default:
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
	})

	yt := NewYouTube()
	yt.Tapline.ApiKey.Value = "secret"

	comments, err := yt.GrabComments("dQw4w9WgXcQ")
	if err != nil || strings.Join(comments, "|") != "first|second" {
		t.Fatalf("unexpected comments %v, error %v", comments, err)
	}

	metadata, err := yt.GrabMetadata("dQw4w9WgXcQ")
	if err != nil {
		t.Fatalf("GrabMetadata returned error: %v", err)
	}
	want := &VideoMetadata{Id: "dQw4w9WgXcQ", Title: "Never Gonna Give You Up", Description: "The official video",
		PublishedAt: "2009-10-25T06:57:33Z", ChannelId: "UCuAXFkgsw1L7xaCfnd5JJOw", ChannelTitle: "Rick Astley", CategoryId: "10",
		Tags: []string{"rick astley"}, ViewCount: 10, LikeCount: 2}
	if !reflect.DeepEqual(metadata, want) {
		t.Fatalf("metadata = %+v, want %+v", metadata, want)
	}

	videos, err := yt.FetchPlaylistVideos("PL123")
	if err != nil || len(videos) != 1 || videos[0].Id != "a1" || videos[0].TitleNormalized != "Song_One_" {
		t.Fatalf("unexpected playlist %+v, error %v", videos, err)
	}
}

func TestTaplineGoesFirstWhenBothKeysAreSetAndFallsBackToTheYouTubeAPI(t *testing.T) {
	taplineFails := false
	routeTaplineToServer(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/v1/youtube/videos/dQw4w9WgXcQ/comments" && !taplineFails:
			_, _ = w.Write([]byte(`{"threads":[{"comment":{"text":"from tapline"}}]}`))
		case strings.HasPrefix(r.URL.Path, "/v1/"):
			w.WriteHeader(http.StatusInternalServerError)
		case r.URL.Path == "/youtube/v3/commentThreads":
			_, _ = w.Write([]byte(`{"items":[{"snippet":{"topLevelComment":{"snippet":{"textDisplay":"from the youtube api"}}}}]}`))
		default:
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
	})

	yt := NewYouTube()
	yt.ApiKey.Value = "google-secret"
	yt.Tapline.ApiKey.Value = "secret"
	var err error
	if yt.service, err = youtube.NewService(context.Background(), option.WithHTTPClient(&http.Client{})); err != nil {
		t.Fatal(err)
	}

	comments, err := yt.GrabComments("dQw4w9WgXcQ")
	if err != nil || strings.Join(comments, "|") != "from tapline" {
		t.Fatalf("expected the Tapline comments first, got %v, error %v", comments, err)
	}

	taplineFails = true
	comments, err = yt.GrabComments("dQw4w9WgXcQ")
	if err != nil || strings.Join(comments, "|") != "from the youtube api" {
		t.Fatalf("expected the YouTube API comments after the Tapline failure, got %v, error %v", comments, err)
	}
}
