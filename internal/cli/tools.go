package cli

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/danielmiessler/fabric/internal/core"
	"github.com/danielmiessler/fabric/internal/i18n"
	"github.com/danielmiessler/fabric/internal/tools/youtube"
)

// handleToolProcessing runs the YouTube, web scrape, search, and Spotify tools and collects their output.
// When the run is not a chat request, it writes the tool output and reports handled=true.
func handleToolProcessing(currentFlags *Flags, registry *core.PluginRegistry) (messageTools string, handled bool, err error) {
	if currentFlags.YouTube != "" {
		if !registry.YouTube.IsConfigured() {
			err = errors.New(i18n.T("youtube_not_configured"))
			return
		}

		var videoId string
		var playlistId string
		if videoId, playlistId, err = registry.YouTube.GetVideoOrPlaylistId(currentFlags.YouTube); err != nil {
			return
		} else if (videoId == "" || currentFlags.YouTubePlaylist) && playlistId != "" {
			if currentFlags.Output != "" && !currentFlags.IsChatRequest() {
				err = registry.YouTube.FetchAndSavePlaylist(playlistId, currentFlags.Output)
				handled = true
			} else {
				var videos []*youtube.VideoMeta
				if videos, err = registry.YouTube.FetchPlaylistVideos(playlistId); err != nil {
					err = fmt.Errorf(i18n.T("error_fetching_playlist_videos"), err)
					return
				}

				if len(videos) == 0 {
					if currentFlags.IsChatRequest() {
						err = fmt.Errorf(i18n.T("youtube_playlist_no_videos"), playlistId)
						return
					}
					handled = true
					return
				}

				var skipped []error
				for _, video := range videos {
					message, videoErr := processYoutubeVideo(currentFlags, registry, video.Id)
					if videoErr != nil {
						videoErr = fmt.Errorf(i18n.T("youtube_playlist_video_failed"), video.Id, video.Title, videoErr)
						if !currentFlags.YouTubePlaylistSkipErrors {
							return messageTools, false, videoErr
						}
						skipped = append(skipped, videoErr)
						continue
					}

					if !currentFlags.IsChatRequest() {
						if err = WriteOutput(message, fmt.Sprintf("%v.md", video.TitleNormalized)); err != nil {
							return
						}
					} else {
						if video.Title != "" {
							message = fmt.Sprintf("# %s\n\n%s", video.Title, message)
						}
						messageTools = AppendMessage(messageTools, message)
					}
				}
				if len(skipped) > 0 {
					report := fmt.Errorf(i18n.T("youtube_playlist_skipped"), len(skipped), len(videos), errors.Join(skipped...))
					if len(skipped) == len(videos) {
						return "", false, report
					}
					fmt.Fprintln(os.Stderr, report)
				}
				handled = !currentFlags.IsChatRequest()
			}
			return
		}

		if messageTools, err = processYoutubeVideo(currentFlags, registry, videoId); err != nil {
			return
		}
		if !currentFlags.IsChatRequest() {
			err = currentFlags.WriteOutput(messageTools)
			handled = true
			return
		}
	}

	if currentFlags.ScrapeURL != "" || currentFlags.ScrapeQuestion != "" {
		if !registry.Jina.IsConfigured() {
			err = errors.New(i18n.T("scraping_not_configured"))
			return
		}
		if currentFlags.ScrapeURL != "" {
			var website string
			if website, err = registry.Jina.ScrapeURL(currentFlags.ScrapeURL); err != nil {
				return
			}
			messageTools = AppendMessage(messageTools, website)
		}

		if currentFlags.ScrapeQuestion != "" {
			var website string
			if website, err = registry.Jina.ScrapeQuestion(currentFlags.ScrapeQuestion); err != nil {
				return
			}

			messageTools = AppendMessage(messageTools, website)
		}

		if !currentFlags.IsChatRequest() {
			err = currentFlags.WriteOutput(messageTools)
			handled = true
			return
		}
	}

	type searchTool struct {
		query  string
		plugin interface {
			IsConfigured() bool
			GetName() string
			Search(string) (string, error)
		}
	}

	for _, tool := range []searchTool{
		{currentFlags.SerplySearch, registry.Serply},
		{currentFlags.FirecrawlSearch, registry.Firecrawl},
		{currentFlags.ParallelSearch, registry.Parallel},
		{currentFlags.SearchApiSearch, registry.SearchApi},
		{currentFlags.SerpApiSearch, registry.SerpApi},
		{currentFlags.SofyaSearch, registry.Sofya},
		{currentFlags.SpecStreamSearch, registry.SpecStream},
		{currentFlags.ContextDevSearch, registry.ContextDev},
		{currentFlags.TinyFishSearch, registry.TinyFish},
		{currentFlags.PerplexitySearch, registry.Perplexity},
		{currentFlags.ExaSearch, registry.Exa},
		{currentFlags.OlostepSearch, registry.Olostep},
		{currentFlags.KeenableSearch, registry.Keenable},
	} {
		if strings.TrimSpace(tool.query) == "" {
			continue
		}
		if !tool.plugin.IsConfigured() {
			err = fmt.Errorf(i18n.T("search_not_configured"), tool.plugin.GetName())
			return
		}
		var results string
		if results, err = tool.plugin.Search(tool.query); err != nil {
			return
		}
		messageTools = AppendMessage(messageTools, results)

		if !currentFlags.IsChatRequest() {
			err = currentFlags.WriteOutput(messageTools)
			handled = true
			return
		}
	}

	if currentFlags.Spotify != "" {
		if !registry.Spotify.IsConfigured() {
			err = errors.New(i18n.T("spotify_not_configured"))
			return
		}

		var metadata any
		if metadata, err = registry.Spotify.GrabMetadataForURL(currentFlags.Spotify); err != nil {
			return
		}

		formattedMetadata := registry.Spotify.FormatMetadataAsText(metadata)
		messageTools = AppendMessage(messageTools, formattedMetadata)

		if !currentFlags.IsChatRequest() {
			err = currentFlags.WriteOutput(messageTools)
			handled = true
			return
		}
	}

	return
}
