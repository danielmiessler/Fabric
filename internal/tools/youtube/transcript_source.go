package youtube

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/danielmiessler/fabric/internal/i18n"
	debuglog "github.com/danielmiessler/fabric/internal/log"
	"github.com/danielmiessler/fabric/internal/tools/suprsonic"
	"github.com/danielmiessler/fabric/internal/tools/tapline"
	"github.com/danielmiessler/fabric/internal/tools/transcriptfetch"
)

const ytDlpName = "yt-dlp"

// transcriptSource is a hosted service that serves the subtitles of a video over HTTPS.
// It is opt-in: IsConfigured is false until its API key is set.
type transcriptSource interface {
	GetName() string
	IsConfigured() bool
	// grabVTT returns the subtitles of videoId as a WebVTT document and the language of that track.
	// It asks for language first, then for each of fallbackLanguages in order. "*" is any language.
	grabVTT(videoId string, language string, fallbackLanguages []string) (vtt string, trackLanguage string, err error)
}

type taplineSource struct{ *tapline.Client }

func (s taplineSource) grabVTT(videoId string, language string, fallbackLanguages []string) (vtt string, trackLanguage string, err error) {
	var subtitles *tapline.Subtitles
	if subtitles, err = s.GrabSubtitlesVTT(videoId, language, fallbackLanguages); err != nil {
		return
	}
	return subtitles.VTT, subtitles.Language, nil
}

type transcriptFetchSource struct{ *transcriptfetch.Client }

func (s transcriptFetchSource) grabVTT(videoId string, language string, fallbackLanguages []string) (vtt string, trackLanguage string, err error) {
	var subtitles *transcriptfetch.Subtitles
	if subtitles, err = s.GrabSubtitlesVTT(videoId, language, fallbackLanguages); err != nil {
		return
	}
	return subtitles.VTT, subtitles.Language, nil
}

type suprsonicSource struct{ *suprsonic.Client }

func (s suprsonicSource) grabVTT(videoId string, language string, fallbackLanguages []string) (vtt string, trackLanguage string, err error) {
	var subtitles *suprsonic.Subtitles
	if subtitles, err = s.GrabSubtitlesVTT(videoId, language, fallbackLanguages); err != nil {
		return
	}
	return subtitles.VTT, subtitles.Language, nil
}

// configuredTranscriptSources returns the hosted sources whose key is set, in the order Fabric asks them.
func (o *YouTube) configuredTranscriptSources() (ret []transcriptSource) {
	for _, source := range []transcriptSource{taplineSource{o.Tapline}, transcriptFetchSource{o.TranscriptFetch}, suprsonicSource{o.Suprsonic}} {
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

	var vtt, trackLanguage string
	if vtt, trackLanguage, err = source.grabVTT(videoId, language, fallbackLanguages); err != nil {
		return
	}
	if language != "" && primaryLanguage(trackLanguage) != primaryLanguage(language) {
		debuglog.Log(i18n.T("youtube_hosted_language_differs"), source.GetName(), language, trackLanguage)
	}

	tempDir, err := os.MkdirTemp("", "fabric-youtube-")
	if err != nil {
		return "", fmt.Errorf("%s", fmt.Sprintf(i18n.T("youtube_failed_create_temp_dir"), err))
	}
	defer os.RemoveAll(tempDir)

	vttFile := filepath.Join(tempDir, "subtitles.vtt")
	if err = os.WriteFile(vttFile, []byte(vtt), 0600); err != nil {
		return
	}
	return processVTTFileFunc(vttFile)
}

// primaryLanguage returns the language tag up to its first "-" or "_", such as "pt" for "pt-BR" and "fil" for "fil".
func primaryLanguage(language string) string {
	primary, _, _ := strings.Cut(strings.ReplaceAll(language, "_", "-"), "-")
	return primary
}
