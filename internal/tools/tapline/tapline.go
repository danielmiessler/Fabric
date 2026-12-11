package tapline

// see https://api.tapline.sh/openapi.json for more information

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/danielmiessler/fabric/internal/i18n"
	"github.com/danielmiessler/fabric/internal/plugins"
)

var baseURL = "https://api.tapline.sh"

var httpClient = &http.Client{Timeout: 60 * time.Second}

const userAgent = "fabric-youtube-tapline"

type Client struct {
	*plugins.PluginBase
	ApiKey *plugins.SetupQuestion
}

func NewClient() (ret *Client) {

	label := "Tapline"

	ret = &Client{
		PluginBase: &plugins.PluginBase{
			Name:             i18n.T("tapline_label"),
			SetupDescription: i18n.T("tapline_setup_description") + " " + i18n.T("optional_marker"),
			EnvNamePrefix:    plugins.BuildEnvVariablePrefix(label),
		},
	}

	ret.ApiKey = ret.AddSetupQuestion("API Key", false)

	return
}

// IsConfigured reports whether an API key is set; the key is optional during setup.
func (c *Client) IsConfigured() bool {
	return c.ApiKey.Value != ""
}

type subtitlesResponse struct {
	Transcript string `json:"transcript"`
}

// Metadata holds the video fields that Fabric reads from the metadata endpoint.
type Metadata struct {
	VideoId     string   `json:"video_id"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	UploadDate  string   `json:"upload_date"`
	Timestamp   int64    `json:"timestamp"`
	Categories  []string `json:"categories"`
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
	} `json:"pagination"`
}

// GrabSubtitlesVTT returns the subtitles of videoId as a WebVTT document.
// It asks for language first, then for each of fallbackLanguages in order.
func (c *Client) GrabSubtitlesVTT(videoId string, language string, fallbackLanguages []string) (ret string, err error) {
	params := url.Values{}
	params.Set("subtitle_format", "vtt")
	if language != "" {
		params.Set("language", language)
	}
	for _, fallbackLanguage := range fallbackLanguages {
		params.Add("fallback_languages", fallbackLanguage)
	}

	var response subtitlesResponse
	if err = c.getJSON("/v1/youtube/videos/"+url.PathEscape(videoId)+"/subtitles", params, &response); err != nil {
		return
	}
	ret = response.Transcript
	return
}

// GrabMetadata returns the metadata of videoId.
func (c *Client) GrabMetadata(videoId string) (ret *Metadata, err error) {
	ret = &Metadata{}
	err = c.getJSON("/v1/youtube/videos/"+url.PathEscape(videoId)+"/metadata", nil, ret)
	return
}

// GrabComments returns the text of the first page of top-level comments on videoId.
func (c *Client) GrabComments(videoId string) (ret []string, err error) {
	var response commentsResponse
	if err = c.getJSON("/v1/youtube/videos/"+url.PathEscape(videoId)+"/comments", nil, &response); err != nil {
		return
	}
	for _, thread := range response.Threads {
		ret = append(ret, thread.Comment.Text)
	}
	return
}

// FetchPlaylist returns every video of playlistId, one page of about 100 videos per request.
func (c *Client) FetchPlaylist(playlistId string) (ret []PlaylistEntry, err error) {
	params := url.Values{}
	for {
		var page playlistPage
		if err = c.getJSON("/v1/youtube/playlist/"+url.PathEscape(playlistId), params, &page); err != nil {
			return nil, err
		}
		ret = append(ret, page.Entries...)
		if page.Pagination.NextCursor == "" {
			return
		}
		params.Set("cursor", page.Pagination.NextCursor)
	}
}

func (c *Client) getJSON(path string, params url.Values, target any) (err error) {
	requestURL := baseURL + path
	if len(params) > 0 {
		requestURL += "?" + params.Encode()
	}

	var req *http.Request
	if req, err = http.NewRequest(http.MethodGet, requestURL, nil); err != nil {
		err = fmt.Errorf(i18n.T("tapline_failed_create_request"), err)
		return
	}
	req.Header.Set("X-API-Key", c.ApiKey.Value)
	req.Header.Set("User-Agent", userAgent)

	var resp *http.Response
	if resp, err = httpClient.Do(req); err != nil {
		err = fmt.Errorf(i18n.T("tapline_failed_execute_request"), err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		err = fmt.Errorf(i18n.T("tapline_api_request_failed"), resp.StatusCode, string(body))
		return
	}

	if err = json.NewDecoder(resp.Body).Decode(target); err != nil {
		err = fmt.Errorf(i18n.T("tapline_failed_decode_response"), err)
	}
	return
}
