package youtube

import (
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/danielmiessler/fabric/internal/i18n"
)

func TestParseSeconds(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    int
		wantErr bool
	}{
		{
			name:    "integer seconds",
			input:   "42",
			want:    42,
			wantErr: false,
		},
		{
			name:    "fractional seconds",
			input:   "42.567",
			want:    42,
			wantErr: false,
		},
		{
			name:    "zero",
			input:   "0",
			want:    0,
			wantErr: false,
		},
		{
			name:    "zero with fraction",
			input:   "0.999",
			want:    0,
			wantErr: false,
		},
		{
			name:    "decimal point at start",
			input:   ".5",
			want:    0,
			wantErr: false,
		},
		{
			name:    "invalid input",
			input:   "abc",
			want:    0,
			wantErr: true,
		},
		{
			name:    "empty string",
			input:   "",
			want:    0,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseSeconds(tt.input)

			if tt.wantErr {
				if err == nil {
					t.Errorf("parseSeconds(%q) expected error but got none", tt.input)
				}
				return
			}

			if err != nil {
				t.Fatalf("parseSeconds(%q) unexpected error: %v", tt.input, err)
			}

			if got != tt.want {
				t.Errorf("parseSeconds(%q) = %d, want %d", tt.input, got, tt.want)
			}
		})
	}
}

func TestExtractAndValidateVideoId(t *testing.T) {
	yt := NewYouTube()

	tests := []struct {
		name      string
		url       string
		wantId    string
		wantError bool
		errorMsg  string
	}{
		{
			name:      "valid video URL",
			url:       "https://www.youtube.com/watch?v=dQw4w9WgXcQ",
			wantId:    "dQw4w9WgXcQ",
			wantError: false,
		},
		{
			name:      "valid short URL",
			url:       "https://youtu.be/dQw4w9WgXcQ",
			wantId:    "dQw4w9WgXcQ",
			wantError: false,
		},
		{
			name:      "video with playlist URL - should extract video",
			url:       "https://www.youtube.com/watch?v=dQw4w9WgXcQ&list=PLrAXtmErZgOeiKm4sgNOknGvNjby9efdf",
			wantId:    "dQw4w9WgXcQ",
			wantError: false,
		},
		{
			name:      "playlist-only URL",
			url:       "https://www.youtube.com/playlist?list=PLrAXtmErZgOeiKm4sgNOknGvNjby9efdf",
			wantId:    "",
			wantError: true,
			errorMsg:  "URL is a playlist, not a video",
		},
		{
			name:      "invalid URL",
			url:       "https://example.com",
			wantId:    "",
			wantError: true,
			errorMsg:  "invalid YouTube URL",
		},
		{
			name:      "empty URL",
			url:       "",
			wantId:    "",
			wantError: true,
		},
		{
			name:      "malformed URL",
			url:       "not-a-url",
			wantId:    "",
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := yt.extractAndValidateVideoId(tt.url)

			if tt.wantError {
				if err == nil {
					t.Errorf("extractAndValidateVideoId(%q) expected error but got none", tt.url)
					return
				}
				if tt.errorMsg != "" && !strings.Contains(err.Error(), tt.errorMsg) {
					t.Errorf("extractAndValidateVideoId(%q) error = %v, want error containing %q", tt.url, err, tt.errorMsg)
				}
				if got != "" {
					t.Errorf("extractAndValidateVideoId(%q) returned videoId %q on error, want empty string", tt.url, got)
				}
				return
			}

			if err != nil {
				t.Errorf("extractAndValidateVideoId(%q) unexpected error = %v", tt.url, err)
				return
			}

			if got != tt.wantId {
				t.Errorf("extractAndValidateVideoId(%q) = %q, want %q", tt.url, got, tt.wantId)
			}
		})
	}
}

func TestYtDlpLangArgs(t *testing.T) {
	tests := []struct {
		name     string
		language string
		userArgs []string
		want     []string
	}{
		{"no user flag", "en", nil, []string{"--sub-langs", "en,en.*"}},
		{"user --sub-lang", "en", []string{"--sub-lang", "en-orig"}, nil},
		{"user --sub-langs=", "en", []string{"--sub-langs=en-orig"}, nil},
		{"no language", "", nil, nil},
		{"one letter language", "e", nil, []string{"--sub-langs", "e,e.*"}},
		{"regional language", "en-GB", nil, []string{"--sub-langs", "en-GB,en.*,en"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ytDlpLangArgs(tt.language, tt.userArgs)
			if strings.Join(got, " ") != strings.Join(tt.want, " ") {
				t.Errorf("ytDlpLangArgs(%q, %v) = %v, want %v", tt.language, tt.userArgs, got, tt.want)
			}
		})
	}
}

func TestDetectError(t *testing.T) {
	rateLimit := i18n.T("youtube_rate_limit_exceeded")
	botDetection := i18n.T("youtube_auth_required_bot_detection")

	tests := []struct {
		name   string
		output string
		want   string
	}{
		{"video ID with 429", "[youtube] a429bcdefgh: Downloading webpage", ""},
		{"video ID with 429 in a warning", "WARNING: [youtube] a429bcdefgh: Some formats may be missing", ""},
		{"title with the error text", "[info] Writing video subtitles to: /tmp/HTTP Error 429 Too Many Requests.en.vtt", ""},
		{"file size with 429", "\r[download]  429.00KiB at    2.71MiB/s (00:00:00)", ""},
		{"rate limit", "[youtube] abcdefghijk: Downloading webpage\nERROR: Unable to download video subtitles for 'en': HTTP Error 429: Too Many Requests", rateLimit},
		{"bot detection", "ERROR: [youtube] abcdefghijk: Sign in to confirm you’re not a bot. Use --cookies-from-browser or --cookies for the authentication.", botDetection},
		{"bot detection, straight apostrophe", "ERROR: [youtube] abcdefghijk: Sign in to confirm you're not a bot.", botDetection},
		// The cookies hint alone is not a bot check. yt-dlp adds it to private and age-restricted videos too.
		{"private video with cookies hint", "ERROR: [youtube] abcdefghijk: Private video. Use --cookies-from-browser or --cookies for the authentication.", ""},
		{"age restriction with cookies hint", "ERROR: [youtube] abcdefghijk: Sign in to confirm your age. Use --cookies-from-browser or --cookies for the authentication.", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ""
			if err := detectError(strings.NewReader(tt.output)); err != nil {
				got = err.Error()
			}
			if got != tt.want {
				t.Errorf("detectError() = %q, want %q", got, tt.want)
			}
		})
	}
}

// TestGrabTranscriptLongTitle uses a fake yt-dlp that fills in the -o template
// and, as most Linux file systems do, refuses a name longer than 255 bytes.
func TestGrabTranscriptLongTitle(t *testing.T) {
	// 100 characters, the limit for a YouTube title, are 300 bytes here.
	title := strings.Repeat("ไทย", 33) + "ก"
	binDir := t.TempDir()
	writeExecutable(t, binDir, "yt-dlp", `#!/usr/bin/env bash
export LC_ALL=C
while [ $# -gt 0 ]; do if [ "$1" = -o ]; then out="$2"; fi; url="$1"; shift; done
out="${out//"%(title)s"/`+title+`}"
out="${out//"%(id)s"/${url##*v=}}"
out="${out//"%(ext)s"/en.vtt}"
name="${out##*/}.part"
if [ ${#name} -gt 255 ]; then
  echo "ERROR: unable to open for writing: [Errno 36] File name too long: '$out.part'" >&2
  exit 1
fi
printf 'WEBVTT\n\n00:00:01.000 --> 00:00:02.000\nfrom yt-dlp\n' > "$out"
`)
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))

	got, err := NewYouTube().GrabTranscript("dQw4w9WgXcQ", "en")
	if err != nil || got != "from yt-dlp" {
		t.Errorf("GrabTranscript() = %q, %v, want %q", got, err, "from yt-dlp")
	}
}

// When yt-dlp writes no subtitles, the error must show why yt-dlp failed.
func TestGrabTranscriptShowsYtDlpFailure(t *testing.T) {
	tests := []struct {
		name, output, exit, want string
	}{
		{"video error", "[youtube] abc: Downloading webpage\nERROR: [youtube] abc: Private video", "1", `: yt-dlp: "ERROR: [youtube] abc: Private video"`},
		{"wrong option", "Usage: yt-dlp [OPTIONS] URL [URL...]\n\nyt-dlp: error: no such option: --nope", "2", `: yt-dlp: "yt-dlp: error: no such option: --nope"`},
		{"no error line", "Traceback (most recent call last):", "1", `: yt-dlp: "exit status 1"`},
		{"escape sequence", "ERROR: \033]0;title\007bad", "1", `: yt-dlp: "ERROR: \x1b]0;title\abad"`},
		{"no subtitles", "[info] abc: There are no subtitles for the requested languages", "0", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			binDir := t.TempDir()
			writeExecutable(t, binDir, "yt-dlp", "#!/usr/bin/env bash\ncat <<'EOF'\n"+tt.output+"\nEOF\nexit "+tt.exit+"\n")
			t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))

			_, err := NewYouTube().GrabTranscript("abc", "en")
			// The REST server gets this error, so it must not contain the yt-dlp detail.
			if base := i18n.T("youtube_no_vtt_files_found"); err == nil || err.Error() != base {
				t.Errorf("GrabTranscript() error = %v, want %q", err, base)
			}
			// The CLI adds the detail.
			if want := i18n.T("youtube_no_vtt_files_found") + tt.want; err == nil || WithYtDlpDetail(err).Error() != want {
				t.Errorf("WithYtDlpDetail() error = %v, want %q", err, want)
			}
		})
	}
}

// A failed hosted source and a failed yt-dlp run give a joined error. The REST
// error must keep the hosted error and no yt-dlp detail. WithYtDlpDetail, used
// only by the CLI, must add the detail and keep the hosted error.
func TestHostedFailureAddsYtDlpDetailOnlyForCLI(t *testing.T) {
	yt := newTaplineYouTube(t, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusPaymentRequired) })
	binDir := t.TempDir()
	writeExecutable(t, binDir, "yt-dlp", "#!/usr/bin/env bash\necho 'ERROR: [youtube] abc: Private video. Use --cookies-from-browser or --cookies for the authentication.'\nexit 1\n")
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))

	_, err := yt.GrabTranscriptWithArgs("dQw4w9WgXcQ", "en", "")
	if err == nil {
		t.Fatal("expected an error")
	}
	rest := err.Error()
	for _, want := range []string{"Tapline: ", "402", i18n.T("youtube_no_vtt_files_found")} {
		if !strings.Contains(rest, want) {
			t.Errorf("REST error %q does not contain %q", rest, want)
		}
	}
	if strings.Contains(rest, "Private video") || strings.Contains(rest, "yt-dlp:") {
		t.Errorf("REST error leaks the yt-dlp detail: %q", rest)
	}

	cli := WithYtDlpDetail(err).Error()
	for _, want := range []string{"Tapline: ", "402", `: yt-dlp: "ERROR: [youtube] abc: Private video.`} {
		if !strings.Contains(cli, want) {
			t.Errorf("CLI error %q does not contain %q", cli, want)
		}
	}
	if strings.Contains(cli, "bot detection") {
		t.Errorf("private video reported as bot detection: %q", cli)
	}
}
