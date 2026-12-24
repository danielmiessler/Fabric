package tapline

// see https://api.tapline.sh/openapi.json for more information

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/danielmiessler/fabric/internal/i18n"
	"github.com/danielmiessler/fabric/internal/plugins"
)

const (
	defaultBaseURL = "https://api.tapline.sh"
	userAgent      = "fabric-youtube-tapline"
	// maxResponseBytes bounds a successful response before it is decoded.
	maxResponseBytes = 16 << 20
	// maxErrorBodyBytes bounds how much of an error response goes into the error text.
	maxErrorBodyBytes = 2 << 10
	// maxPlaylistPages stops a cursor walk that does not end; 200 pages hold about 20,000 videos.
	maxPlaylistPages = 200
)

var (
	errResponseTooLarge     = fmt.Errorf("Tapline: response body exceeds %d bytes", maxResponseBytes)
	errEmptyMetadata        = errors.New("Tapline: metadata response has no video_id or title")
	errPlaylistCursorRepeat = errors.New("Tapline: playlist cursor did not change")
	errPlaylistTooManyPages = fmt.Errorf("Tapline: playlist has more than %d pages", maxPlaylistPages)
	errPlaylistDepthLimit   = errors.New("Tapline: playlist stopped at its depth limit before the last video")
)

// The client never follows redirects: following one could send X-API-Key to another host.
var httpClient = &http.Client{
	Timeout: 60 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	},
}

type Client struct {
	*plugins.PluginBase
	ApiKey  *plugins.SetupQuestion
	BaseURL string
}

func NewClient() (ret *Client) {

	label := "Tapline"

	ret = &Client{
		PluginBase: &plugins.PluginBase{
			Name:             i18n.T("tapline_label"),
			SetupDescription: i18n.T("tapline_setup_description") + " " + i18n.T("optional_marker"),
			EnvNamePrefix:    plugins.BuildEnvVariablePrefix(label),
		},
		BaseURL: defaultBaseURL,
	}

	ret.ApiKey = ret.AddSetupQuestion("API Key", false)

	return
}

// IsConfigured reports whether an API key is set; the key is optional during setup.
func (c *Client) IsConfigured() bool {
	return c != nil && c.ApiKey.Value != ""
}

// Subtitles is a subtitle track and the language of the track Tapline served.
type Subtitles struct {
	VTT      string `json:"transcript"`
	Language string `json:"language"`
}

// Metadata holds the video fields that Fabric reads from the metadata endpoint.
type Metadata struct {
	VideoId     string   `json:"video_id"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	UploadDate  string   `json:"upload_date"`
	Timestamp   int64    `json:"timestamp"`
	ChannelId   string   `json:"channel_id"`
	Channel     string   `json:"channel"`
	Tags        []string `json:"tags"`
	ViewCount   uint64   `json:"view_count"`
	LikeCount   uint64   `json:"like_count"`
}

type commentsResponse struct {
	Threads []struct {
		Comment struct {
			Text string `json:"text"`
		} `json:"comment"`
	} `json:"threads"`
}

// PlaylistEntry is one video of a playlist.
type PlaylistEntry struct {
	VideoId string `json:"video_id"`
	Title   string `json:"title"`
}

type playlistPage struct {
	Entries    []PlaylistEntry `json:"entries"`
	Pagination struct {
		NextCursor string `json:"next_cursor"`
		Completion string `json:"completion"`
	} `json:"pagination"`
}

// GrabSubtitlesVTT returns the subtitles of videoId as a WebVTT document.
// It asks for language first, then for each of fallbackLanguages in order.
// An empty language asks for the endpoint's default, English.
func (c *Client) GrabSubtitlesVTT(videoId string, language string, fallbackLanguages []string) (ret *Subtitles, err error) {
	params := url.Values{}
	params.Set("subtitle_format", "vtt")
	if language != "" {
		params.Set("language", language)
	}
	if len(fallbackLanguages) > 0 {
		params.Set("fallback_languages", strings.Join(fallbackLanguages, ","))
	}

	ret = &Subtitles{}
	if err = c.getJSON("/v1/youtube/videos/"+url.PathEscape(videoId)+"/subtitles", params, ret); err != nil {
		return nil, err
	}
	return
}

// GrabMetadata returns the metadata of videoId.
func (c *Client) GrabMetadata(videoId string) (ret *Metadata, err error) {
	ret = &Metadata{}
	if err = c.getJSON("/v1/youtube/videos/"+url.PathEscape(videoId)+"/metadata", nil, ret); err != nil {
		return nil, err
	}
	if ret.VideoId == "" || ret.Title == "" {
		return nil, errEmptyMetadata
	}
	return
}

// GrabComments returns the text of the first page of top-level comments on videoId, about 20, without replies.
func (c *Client) GrabComments(videoId string) (ret []string, err error) {
	var response commentsResponse
	if err = c.getJSON("/v1/youtube/videos/"+url.PathEscape(videoId)+"/comments", nil, &response); err != nil {
		return
	}
	for _, thread := range response.Threads {
		if thread.Comment.Text != "" {
			ret = append(ret, thread.Comment.Text)
		}
	}
	return
}

// FetchPlaylist returns every video of playlistId, one page of about 100 videos per request.
// It returns an error when the walk cannot reach the last video: a repeated cursor, more than
// maxPlaylistPages pages, or the endpoint's depth limit.
func (c *Client) FetchPlaylist(playlistId string) (ret []PlaylistEntry, err error) {
	params := url.Values{}
	for range maxPlaylistPages {
		var page playlistPage
		if err = c.getJSON("/v1/youtube/playlist/"+url.PathEscape(playlistId), params, &page); err != nil {
			return nil, err
		}
		ret = append(ret, page.Entries...)
		switch {
		case page.Pagination.Completion == "depth_limit":
			return nil, errPlaylistDepthLimit
		case page.Pagination.NextCursor == "" || len(page.Entries) == 0:
			return
		case page.Pagination.NextCursor == params.Get("cursor"):
			return nil, errPlaylistCursorRepeat
		}
		params.Set("cursor", page.Pagination.NextCursor)
	}
	return nil, errPlaylistTooManyPages
}

func (c *Client) getJSON(path string, params url.Values, target any) (err error) {
	requestURL := c.BaseURL + path
	if len(params) > 0 {
		requestURL += "?" + params.Encode()
	}

	var req *http.Request
	if req, err = http.NewRequest(http.MethodGet, requestURL, nil); err != nil {
		err = fmt.Errorf("Tapline: "+i18n.T("search_failed_create_request"), err)
		return
	}
	req.Header.Set("X-API-Key", c.ApiKey.Value)
	req.Header.Set("User-Agent", userAgent)

	var resp *http.Response
	if resp, err = httpClient.Do(req); err != nil {
		err = fmt.Errorf("Tapline: "+i18n.T("search_failed_execute_request"), err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBodyBytes))
		err = fmt.Errorf("Tapline: "+i18n.T("search_api_request_failed"), resp.StatusCode, strconv.Quote(string(body)))
		return
	}

	var body []byte
	if body, err = io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1)); err != nil {
		err = fmt.Errorf("Tapline: "+i18n.T("search_failed_decode_response"), err)
		return
	}
	if len(body) > maxResponseBytes {
		return errResponseTooLarge
	}
	if err = json.Unmarshal(body, target); err != nil {
		err = fmt.Errorf("Tapline: "+i18n.T("search_failed_decode_response"), err)
	}
	return
}
