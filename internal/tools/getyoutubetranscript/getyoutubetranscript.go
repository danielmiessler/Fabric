package getyoutubetranscript

// see https://getyoutubetranscript.com/openapi.json for more information

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/danielmiessler/fabric/internal/i18n"
	"github.com/danielmiessler/fabric/internal/plugins"
	"github.com/danielmiessler/fabric/internal/tools/transcriptutil"
)

const (
	defaultBaseURL = "https://getyoutubetranscript.com"
	userAgent      = "fabric-youtube-getyoutubetranscript"
	// anyLanguage asks for the default track of the video.
	anyLanguage = "*"
	// captionsMode is the mode that reads existing captions only. It never charges for audio transcription.
	captionsMode = "native"
)

var errNoSegments = i18n.Error("getyoutubetranscript_no_segments")

var httpClient = transcriptutil.NewHTTPClient(60 * time.Second)

type Client struct {
	*plugins.PluginBase
	ApiKey  *plugins.SetupQuestion
	BaseURL string
}

func NewClient() (ret *Client) {

	label := "GetYouTubeTranscript"

	ret = &Client{
		PluginBase: &plugins.PluginBase{
			Name:             i18n.T("getyoutubetranscript_label"),
			SetupDescription: i18n.T("getyoutubetranscript_setup_description") + " " + i18n.T("optional_marker"),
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

type segment struct {
	Start    float64 `json:"start"`
	Duration float64 `json:"duration"`
	Text     string  `json:"text"`
}

type transcriptResponse struct {
	Data struct {
		// Language is the track the API served. It can differ from the requested language.
		Language string    `json:"language_code"`
		Segments []segment `json:"segments"`
	} `json:"data"`
}

type errorResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// GrabSubtitlesVTT returns the subtitles of videoId as a WebVTT document.
// It sends one request and does not use fallbackLanguages: when the video has no track in language,
// the API answers that request with a track the video does have, for the same single credit.
// An empty language, or "*", asks for the default track.
func (c *Client) GrabSubtitlesVTT(videoId string, language string, _ []string) (ret *transcriptutil.Subtitles, err error) {
	query := url.Values{"v": {videoId}, "timestamps": {"true"}, "mode": {captionsMode}}
	if language != "" && language != anyLanguage {
		query.Set("language", strings.ReplaceAll(language, "_", "-"))
	}

	var response *transcriptResponse
	if response, err = c.fetch(query); err != nil {
		return nil, err
	}
	if len(response.Data.Segments) == 0 {
		return nil, errNoSegments
	}
	return &transcriptutil.Subtitles{VTT: transcriptutil.VTT(response.Data.Segments, func(s segment) (float64, float64, string) {
		return s.Start, s.Start + s.Duration, s.Text
	}), Language: response.Data.Language}, nil
}

func (c *Client) fetch(query url.Values) (ret *transcriptResponse, err error) {
	var req *http.Request
	if req, err = http.NewRequest(http.MethodGet, c.BaseURL+"/api/v1/transcript?"+query.Encode(), nil); err != nil {
		return nil, fmt.Errorf("GetYouTubeTranscript: "+i18n.T("search_failed_create_request"), err)
	}
	req.Header.Set("Authorization", "Bearer "+c.ApiKey.Value)
	req.Header.Set("User-Agent", userAgent)

	ret = &transcriptResponse{}
	status, errorBody, err := transcriptutil.Fetch("GetYouTubeTranscript", httpClient, req, ret)
	if err == nil && status != http.StatusOK {
		err = responseError(status, errorBody)
	}
	if err != nil {
		return nil, err
	}
	return
}

// responseError turns a response without a transcript into an error with the code of the API and the first
// sentence of its message, or with the start of the body when it is in another format.
// The first sentence says what failed; the ones after it link to pages of the account.
func responseError(status int, body []byte) error {
	text := string(body)
	var decoded errorResponse
	if json.Unmarshal(body, &decoded) == nil && decoded.Code != "" {
		message, _, _ := strings.Cut(decoded.Message, ". ")
		text = decoded.Code + ": " + message
	}
	return fmt.Errorf("GetYouTubeTranscript: "+i18n.T("search_api_request_failed"), status, transcriptutil.Quote(text))
}
