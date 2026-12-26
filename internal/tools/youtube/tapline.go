package youtube

import (
	"fmt"
	"regexp"
	"time"

	"github.com/danielmiessler/fabric/internal/i18n"
	"github.com/danielmiessler/fabric/internal/tools/tapline"
)

var taplineVideoIdRegex = regexp.MustCompile(`^[a-zA-Z0-9_-]{11}$`)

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
