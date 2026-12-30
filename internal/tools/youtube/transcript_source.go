package youtube

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/danielmiessler/fabric/internal/i18n"
	debuglog "github.com/danielmiessler/fabric/internal/log"
	"github.com/danielmiessler/fabric/internal/tools/transcriptutil"
)

const ytDlpName = "yt-dlp"

// transcriptSource is a hosted service that serves the subtitles of a video over HTTPS.
// It is opt-in: IsConfigured is false until its API key is set.
type transcriptSource interface {
	GetName() string
	IsConfigured() bool
	// GrabSubtitlesVTT returns the subtitles of videoId as a WebVTT document and the language of that track.
	// It asks for language first, then for each of fallbackLanguages in order. A source can skip a language
	// that an earlier request included. An empty language is the default of the source.
	// "*" is the language spoken in the video if the source can select it, else any language.
	GrabSubtitlesVTT(videoId string, language string, fallbackLanguages []string) (*transcriptutil.Subtitles, error)
}

// configuredTranscriptSources returns the hosted sources whose key is set, in the order Fabric asks them.
func (o *YouTube) configuredTranscriptSources() (ret []transcriptSource) {
	for _, source := range []transcriptSource{o.Tapline, o.TranscriptFetch, o.Suprsonic, o.GetYouTubeTranscript} {
		if source.IsConfigured() {
			ret = append(ret, source)
		}
	}
	return
}

// grabTranscriptHostedFirst asks each configured hosted source for the transcript, then runs
// tryYtDlp. When all of them fail, it returns all the errors.
func (o *YouTube) grabTranscriptHostedFirst(videoId string, language string, processVTTFileFunc func(filename string) (string, error),
	tryYtDlp func() (string, error)) (ret string, err error) {
	sources := o.configuredTranscriptSources()
	var sourceErrs []error
	for i, source := range sources {
		var sourceErr error
		if ret, sourceErr = o.tryMethodHosted(source, videoId, language, processVTTFileFunc); sourceErr == nil {
			return
		}
		next := ytDlpName
		if i+1 < len(sources) {
			next = sources[i+1].GetName()
		}
		debuglog.Log(i18n.T("youtube_hosted_transcript_fallback"), source.GetName(), next, sourceErr)
		sourceErrs = append(sourceErrs, sourceErr)
	}
	if ret, err = tryYtDlp(); err != nil && len(sourceErrs) > 0 {
		err = errors.Join(append(sourceErrs, err)...)
	}
	return
}

// tryMethodHosted gets the subtitles of videoId from source as VTT and applies processVTTFileFunc
// to them. It prints a message when source serves a track in a different language.
func (o *YouTube) tryMethodHosted(source transcriptSource, videoId string, language string, processVTTFileFunc func(filename string) (string, error)) (ret string, err error) {
	var fallbackLanguages []string
	if primary := primaryLanguage(language); primary != language {
		fallbackLanguages = append(fallbackLanguages, primary)
	}
	fallbackLanguages = append(fallbackLanguages, "*")

	subtitles, err := source.GrabSubtitlesVTT(videoId, language, fallbackLanguages)
	if err != nil {
		return
	}
	if language != "" && primaryLanguage(subtitles.Language) != primaryLanguage(language) {
		debuglog.Log(i18n.T("youtube_hosted_language_differs"), source.GetName(), transcriptutil.Quote(language), transcriptutil.Quote(subtitles.Language))
	}

	tempDir, err := os.MkdirTemp("", "fabric-youtube-")
	if err != nil {
		return "", fmt.Errorf("%s", fmt.Sprintf(i18n.T("youtube_failed_create_temp_dir"), err))
	}
	defer os.RemoveAll(tempDir)

	vttFile := filepath.Join(tempDir, "subtitles.vtt")
	if err = os.WriteFile(vttFile, []byte(subtitles.VTT), 0600); err != nil {
		return
	}
	return processVTTFileFunc(vttFile)
}

// primaryLanguage returns the language tag up to its first "-" or "_", such as "pt" for "pt-BR" and "fil" for "fil".
func primaryLanguage(language string) string {
	primary, _, _ := strings.Cut(strings.ReplaceAll(language, "_", "-"), "-")
	return primary
}
