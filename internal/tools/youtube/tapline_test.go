package youtube

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"

	debuglog "github.com/danielmiessler/fabric/internal/log"
	"google.golang.org/api/option"
	"google.golang.org/api/youtube/v3"
)

const taplineTestVTT = "WEBVTT\nKind: captions\nLanguage: en\n\n00:00:01.360 --> 00:00:03.040\nWe're no strangers to love\n\n00:00:18.640 --> 00:00:21.880\nYou know the rules\n"

// newTaplineYouTube returns a YouTube whose Tapline key is set and whose Tapline requests go to handler.
func newTaplineYouTube(t *testing.T, handler http.HandlerFunc) *YouTube {
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	yt := NewYouTube()
	yt.Tapline.ApiKey.Value = "secret"
	yt.Tapline.BaseURL = server.URL
	return yt
}

// useYouTubeAPIServer sets the YouTube API key of yt and sends its YouTube API requests to handler.
func useYouTubeAPIServer(t *testing.T, yt *YouTube, handler http.HandlerFunc) {
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	yt.ApiKey.Value = "google-secret"
	var err error
	if yt.service, err = youtube.NewService(context.Background(), option.WithEndpoint(server.URL+"/"), option.WithHTTPClient(&http.Client{})); err != nil {
		t.Fatal(err)
	}
}

// captureLog returns the buffer that the Fabric log writes to until the test ends.
func captureLog(t *testing.T) *bytes.Buffer {
	var buffer bytes.Buffer
	debuglog.SetOutput(&buffer)
	t.Cleanup(func() { debuglog.SetOutput(os.Stderr) })
	return &buffer
}

// installFakeYtDlp puts first in PATH a yt-dlp that writes a VTT file with the text "from yt-dlp".
func installFakeYtDlp(t *testing.T) {
	binDir := t.TempDir()
	writeExecutable(t, binDir, "yt-dlp", "#!/usr/bin/env bash\nwhile [ $# -gt 0 ]; do if [ \"$1\" = -o ]; then out=\"$2\"; fi; shift; done\n"+
		"printf 'WEBVTT\\n\\n00:00:01.000 --> 00:00:02.000\\nfrom yt-dlp\\n' > \"$(dirname \"$out\")/video.en.vtt\"\n")
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
}

func writeTaplineSubtitles(w http.ResponseWriter, language string) {
	_, _ = w.Write([]byte(`{"transcript":` + strings.ReplaceAll(`"`+taplineTestVTT+`"`, "\n", `\n`) + `,"language":"` + language + `"}`))
}

func TestGrabTranscriptUsesTaplineFirstWhenKeySet(t *testing.T) {
	yt := newTaplineYouTube(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/youtube/videos/dQw4w9WgXcQ/subtitles" {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		if got := r.URL.Query()["fallback_languages"]; strings.Join(got, "|") != "*" {
			t.Errorf("expected one fallback parameter, any language, got %v", got)
		}
		writeTaplineSubtitles(w, "en")
	})
	installFakeYtDlp(t)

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

func TestGrabTranscriptPrintsAMessageWhenTaplineServesAnotherLanguage(t *testing.T) {
	yt := newTaplineYouTube(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query()["fallback_languages"]; strings.Join(got, "|") != "pt,*" {
			t.Errorf("expected the primary language, then any, in one parameter, got %v", got)
		}
		writeTaplineSubtitles(w, "en")
	})
	log := captureLog(t)

	if _, err := yt.GrabTranscriptWithArgs("dQw4w9WgXcQ", "pt-BR", ""); err != nil {
		t.Fatalf("GrabTranscriptWithArgs returned error: %v", err)
	}
	if !strings.Contains(log.String(), "pt-BR") || !strings.Contains(log.String(), "en") {
		t.Fatalf("expected a message naming pt-BR and en, got %q", log.String())
	}
}

func TestPrimaryLanguageCutsAtTheFirstSeparator(t *testing.T) {
	for language, want := range map[string]string{"pt-BR": "pt", "zh_Hans": "zh", "fil": "fil", "en": "en", "es-419": "es", "": ""} {
		if got := primaryLanguage(language); got != want {
			t.Errorf("primaryLanguage(%q) = %q, want %q", language, got, want)
		}
	}
}

func TestGrabTranscriptFallsBackToYtDlpWhenTaplineFails(t *testing.T) {
	yt := newTaplineYouTube(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusPaymentRequired)
		_, _ = w.Write([]byte(`{"code":"insufficient_credits"}`))
	})
	installFakeYtDlp(t)

	got, err := yt.GrabTranscriptWithArgs("dQw4w9WgXcQ", "en", "")
	if err != nil || got != "from yt-dlp" {
		t.Fatalf("expected the yt-dlp transcript after the Tapline failure, got %q, error %v", got, err)
	}
}

func TestGrabTranscriptReturnsBothErrorsWhenTaplineAndYtDlpFail(t *testing.T) {
	yt := newTaplineYouTube(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusPaymentRequired)
	})
	t.Setenv("PATH", t.TempDir())

	_, err := yt.GrabTranscriptWithArgs("dQw4w9WgXcQ", "en", "")
	if err == nil || !strings.Contains(err.Error(), "Tapline: ") || !strings.Contains(err.Error(), "402") || !strings.Contains(err.Error(), "yt-dlp") {
		t.Fatalf("expected the Tapline and the yt-dlp errors, got %v", err)
	}
}

func TestTaplineIsNotCalledWithoutItsKey(t *testing.T) {
	yt := newTaplineYouTube(t, func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("Tapline was called without a key: %s", r.URL.Path)
	})
	yt.Tapline.ApiKey.Value = ""
	t.Setenv("PATH", t.TempDir())

	if _, err := yt.GrabTranscriptWithArgs("dQw4w9WgXcQ", "en", ""); err == nil || !strings.Contains(err.Error(), "yt-dlp") {
		t.Fatalf("expected the yt-dlp error, got %v", err)
	}
}

func TestTaplineAndYouTubeAPIKeyStates(t *testing.T) {
	tests := []struct {
		name          string
		taplineKey    bool
		taplineFails  bool
		youtubeKey    bool
		wantSource    string
		wantErrorText string
	}{
		{name: "no keys", wantErrorText: "YouTube API key"},
		{name: "YouTube key only", youtubeKey: true, wantSource: "youtube"},
		{name: "Tapline key only", taplineKey: true, wantSource: "tapline"},
		{name: "Tapline key only, Tapline fails", taplineKey: true, taplineFails: true, wantErrorText: "Tapline: "},
		{name: "both keys", taplineKey: true, youtubeKey: true, wantSource: "tapline"},
		{name: "both keys, Tapline fails", taplineKey: true, taplineFails: true, youtubeKey: true, wantSource: "youtube"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			captureLog(t)
			yt := newTaplineYouTube(t, func(w http.ResponseWriter, r *http.Request) {
				if tt.taplineFails {
					w.WriteHeader(http.StatusInternalServerError)
					return
				}
				switch r.URL.Path {
				case "/v1/youtube/videos/dQw4w9WgXcQ/comments":
					_, _ = w.Write([]byte(`{"threads":[{"comment":{"text":"tapline"}}]}`))
				case "/v1/youtube/videos/dQw4w9WgXcQ/metadata":
					_, _ = w.Write([]byte(`{"video_id":"dQw4w9WgXcQ","title":"tapline"}`))
				case "/v1/youtube/playlist/PL123":
					_, _ = w.Write([]byte(`{"entries":[{"video_id":"dQw4w9WgXcQ","title":"tapline"}],"pagination":{"next_cursor":null}}`))
				default:
					t.Errorf("unexpected Tapline path %s", r.URL.Path)
				}
			})
			if !tt.taplineKey {
				yt.Tapline.ApiKey.Value = ""
			}
			if tt.youtubeKey {
				useYouTubeAPIServer(t, yt, func(w http.ResponseWriter, r *http.Request) {
					switch r.URL.Path {
					case "/youtube/v3/commentThreads":
						_, _ = w.Write([]byte(`{"items":[{"snippet":{"topLevelComment":{"snippet":{"textDisplay":"youtube"}}}}]}`))
					case "/youtube/v3/videos":
						_, _ = w.Write([]byte(`{"items":[{"id":"dQw4w9WgXcQ","snippet":{"title":"youtube"},"statistics":{}}]}`))
					case "/youtube/v3/playlistItems":
						_, _ = w.Write([]byte(`{"items":[{"snippet":{"title":"youtube","resourceId":{"videoId":"dQw4w9WgXcQ"}}}]}`))
					default:
						t.Errorf("unexpected YouTube API path %s", r.URL.Path)
					}
				})
			}

			comments, commentsErr := yt.GrabComments("dQw4w9WgXcQ")
			metadata, metadataErr := yt.GrabMetadata("dQw4w9WgXcQ")
			videos, playlistErr := yt.FetchPlaylistVideos("PL123")

			if tt.wantErrorText != "" {
				for name, err := range map[string]error{"GrabComments": commentsErr, "GrabMetadata": metadataErr, "FetchPlaylistVideos": playlistErr} {
					if err == nil || !strings.Contains(err.Error(), tt.wantErrorText) {
						t.Errorf("%s: expected an error with %q, got %v", name, tt.wantErrorText, err)
					}
				}
				return
			}
			if commentsErr != nil || len(comments) != 1 || comments[0] != tt.wantSource {
				t.Errorf("GrabComments = %v, %v; want [%s]", comments, commentsErr, tt.wantSource)
			}
			if metadataErr != nil || metadata.Title != tt.wantSource {
				t.Errorf("GrabMetadata = %+v, %v; want title %s", metadata, metadataErr, tt.wantSource)
			}
			if playlistErr != nil || len(videos) != 1 || videos[0].Title != tt.wantSource {
				t.Errorf("FetchPlaylistVideos = %+v, %v; want title %s", videos, playlistErr, tt.wantSource)
			}
		})
	}
}

func TestTaplineMetadataHasTheYouTubeAPIShape(t *testing.T) {
	yt := newTaplineYouTube(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"video_id":"dQw4w9WgXcQ","title":"Never Gonna Give You Up","description":"The official video","upload_date":"2009-10-25","timestamp":1256453853,"channel_id":"UCuAXFkgsw1L7xaCfnd5JJOw","channel":"Rick Astley","categories":["Music"],"tags":["rick astley"],"view_count":10,"like_count":2}`))
	})

	metadata, err := yt.GrabMetadata("dQw4w9WgXcQ")
	if err != nil {
		t.Fatalf("GrabMetadata returned error: %v", err)
	}
	want := &VideoMetadata{Id: "dQw4w9WgXcQ", Title: "Never Gonna Give You Up", Description: "The official video",
		PublishedAt: "2009-10-25T06:57:33Z", ChannelId: "UCuAXFkgsw1L7xaCfnd5JJOw", ChannelTitle: "Rick Astley",
		Tags: []string{"rick astley"}, ViewCount: 10, LikeCount: 2}
	if !reflect.DeepEqual(metadata, want) {
		t.Fatalf("metadata = %+v, want %+v", metadata, want)
	}
}

func TestTaplinePlaylistSkipsEntriesWithoutAYouTubeVideoId(t *testing.T) {
	yt := newTaplineYouTube(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"entries":[{"video_id":"../pwned","title":"Bad"},{"video_id":"","title":"Empty"},{"video_id":"dQw4w9WgXcQ","title":"Song: One!"}],"pagination":{"next_cursor":null}}`))
	})

	videos, err := yt.FetchPlaylistVideos("PL123")
	if err != nil || len(videos) != 1 || videos[0].Id != "dQw4w9WgXcQ" || videos[0].TitleNormalized != "Song_One_" {
		t.Fatalf("expected only the valid entry, got %+v, error %v", videos, err)
	}
}
