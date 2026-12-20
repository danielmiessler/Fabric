package youtube

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/danielmiessler/fabric/internal/i18n"
	debuglog "github.com/danielmiessler/fabric/internal/log"
	"github.com/danielmiessler/fabric/internal/tools/tapline"
)

var taplineVideoIdRegex = regexp.MustCompile(`^[a-zA-Z0-9_-]{11}$`)

// grabTranscriptTaplineFirst asks Tapline for the transcript when its key is set, then runs
// tryYtDlp. When both fail, it returns the two errors.
func (o *YouTube) grabTranscriptTaplineFirst(videoId string, language string, processVTTFileFunc func(filename string) (string, error),
	tryYtDlp func() (string, error)) (ret string, err error) {
	if !o.Tapline.IsConfigured() {
		return tryYtDlp()
	}
	var taplineErr error
	if ret, taplineErr = o.tryMethodTapline(videoId, language, processVTTFileFunc); taplineErr == nil {
		return
	}
	debuglog.Log(i18n.T("youtube_tapline_transcript_fallback"), taplineErr)
	if ret, err = tryYtDlp(); err != nil {
		err = errors.Join(taplineErr, err)
	}
	return
}

// tryMethodTapline gets the subtitles of videoId from Tapline as VTT and applies processVTTFileFunc
// to them. It prints a message when Tapline serves a track in a different language.
func (o *YouTube) tryMethodTapline(videoId string, language string, processVTTFileFunc func(filename string) (string, error)) (ret string, err error) {
	var fallbackLanguages []string
	if primary := primaryLanguage(language); primary != language {
		fallbackLanguages = append(fallbackLanguages, primary)
	}
	fallbackLanguages = append(fallbackLanguages, "*")

	var subtitles *tapline.Subtitles
	if subtitles, err = o.Tapline.GrabSubtitlesVTT(videoId, language, fallbackLanguages); err != nil {
		return
	}
	if language != "" && primaryLanguage(subtitles.Language) != primaryLanguage(language) {
		debuglog.Log(i18n.T("youtube_tapline_language_differs"), language, subtitles.Language)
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

// fetchPlaylistVideosViaTapline returns the playlist's videos from Tapline. It skips an entry whose
// video ID is not a YouTube video ID, so no entry can name a file outside the temporary folder.
func (o *YouTube) fetchPlaylistVideosViaTapline(playlistID string) (ret []*VideoMeta, err error) {
	var entries []tapline.PlaylistEntry
	if entries, err = o.Tapline.FetchPlaylist(playlistID); err != nil {
		return
	}
	for _, entry := range entries {
		if taplineVideoIdRegex.MatchString(entry.VideoId) {
			ret = append(ret, &VideoMeta{entry.VideoId, entry.Title, o.normalizeFileName(entry.Title)})
		}
	}
	return
}

// grabMetadataViaTapline returns the metadata in the YouTube API's shape. PublishedAt is RFC 3339
// when Tapline sends a timestamp, and the date alone otherwise. CategoryId stays empty.
func (o *YouTube) grabMetadataViaTapline(videoId string) (metadata *VideoMetadata, err error) {
	var video *tapline.Metadata
	if video, err = o.Tapline.GrabMetadata(videoId); err != nil {
		return nil, fmt.Errorf("%s", fmt.Sprintf(i18n.T("youtube_error_getting_metadata"), err))
	}

	publishedAt := video.UploadDate
	if video.Timestamp != 0 {
		publishedAt = time.Unix(video.Timestamp, 0).UTC().Format(time.RFC3339)
	}

	metadata = &VideoMetadata{
		Id:           video.VideoId,
		Title:        video.Title,
		Description:  video.Description,
		PublishedAt:  publishedAt,
		ChannelId:    video.ChannelId,
		ChannelTitle: video.Channel,
		Tags:         video.Tags,
		ViewCount:    video.ViewCount,
		LikeCount:    video.LikeCount,
	}
	return
}
