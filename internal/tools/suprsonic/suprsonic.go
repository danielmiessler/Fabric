package suprsonic

// see https://suprsonic.ai for more information

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/danielmiessler/fabric/internal/i18n"
	"github.com/danielmiessler/fabric/internal/plugins"
)

const (
	defaultBaseURL = "https://suprsonic.ai"
	plansURL       = "https://suprsonic.ai/plans"
	userAgent      = "fabric-youtube-suprsonic"
	// anyLanguage in a list of fallback languages asks for the language spoken in the video.
	anyLanguage = "*"
	// originalLanguage is how Suprsonic names the language spoken in the video.
	originalLanguage = "original"
	// maxResponseBytes bounds a successful response before it is decoded.
	maxResponseBytes = 16 << 20
	// maxErrorBodyBytes bounds an error response before its title and detail are read.
	maxErrorBodyBytes = 64 << 10
	// maxErrorTextBytes bounds how much of a title, detail or language list goes into the error text.
	maxErrorTextBytes = 2 << 10
)

var (
	errResponseTooLarge = fmt.Errorf("Suprsonic: response body exceeds %d bytes", maxResponseBytes)
	errNoSegments       = errors.New("Suprsonic: transcript has no segments")
	errNoCaptions       = errors.New("Suprsonic: this video has no captions")
	// errLanguageUnavailable reports a video without a track in the requested language.
	errLanguageUnavailable = errors.New("language_unavailable")
)

// The client never follows redirects: following one could send the API key to another host.
var httpClient = &http.Client{
	Timeout: 90 * time.Second,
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

	label := "Suprsonic"

	ret = &Client{
		PluginBase: &plugins.PluginBase{
			Name:             i18n.T("suprsonic_label"),
			SetupDescription: i18n.T("suprsonic_setup_description") + " " + i18n.T("optional_marker"),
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

// Subtitles is a subtitle track and the language of the track Suprsonic served.
type Subtitles struct {
	VTT      string
	Language string
}

type infoRequest struct {
	URL          string `json:"url"`
	Captions     string `json:"captions"`
	CaptionTimes bool   `json:"caption_times"`
}

type segment struct {
	Start float64 `json:"start"`
	End   float64 `json:"end"`
	Text  string  `json:"text"`
}

type captions struct {
	Language string    `json:"language"`
	Lines    []segment `json:"lines"`
}

type apiError struct {
	Title  string `json:"title"`
	Detail string `json:"detail"`
	Status int    `json:"status"`
}

type infoResponse struct {
	Success bool `json:"success"`
	Data    struct {
		// Captions is nil when the video has no track in the requested language.
		Captions *captions `json:"captions"`
		// CaptionsLanguages lists the languages of the tracks the video does have, when Captions is nil.
		CaptionsLanguages []string `json:"captions_languages"`
	} `json:"data"`
	Error apiError `json:"error"`
}

// GrabSubtitlesVTT returns the subtitles of videoId as a WebVTT document.
// It asks for language first, then for each of fallbackLanguages in order, where "*" is the
// language spoken in the video. An empty language asks for the spoken language too.
// A request for a language that the video does not have costs a credit when the video has
// captions in other languages, so no request is repeated for a primary language that missed:
// Suprsonic already answers "pt-BR" with any "pt" track.
func (c *Client) GrabSubtitlesVTT(videoId string, language string, fallbackLanguages []string) (ret *Subtitles, err error) {
	asked := make(map[string]bool)
	for _, candidate := range append([]string{language}, fallbackLanguages...) {
		if candidate == "" || candidate == anyLanguage {
			candidate = originalLanguage
		}
		candidate = strings.ReplaceAll(candidate, "_", "-")
		primary, _, _ := strings.Cut(strings.ToLower(candidate), "-")
		if asked[primary] {
			continue
		}
		asked[primary] = true

		var response *infoResponse
		if response, err = c.fetch(infoRequest{URL: "https://www.youtube.com/watch?v=" + videoId, Captions: candidate, CaptionTimes: true}); err != nil {
			return nil, err
		}
		if found := response.Data.Captions; found != nil {
			if len(found.Lines) == 0 {
				return nil, errNoSegments
			}
			return &Subtitles{VTT: segmentsToVTT(found.Lines), Language: found.Language}, nil
		}
		// A video without any captions has none in the next language either.
		if len(response.Data.CaptionsLanguages) == 0 {
			return nil, errNoCaptions
		}
		available := strings.Join(response.Data.CaptionsLanguages, ", ")
		err = fmt.Errorf("Suprsonic: %w: %s", errLanguageUnavailable,
			strconv.Quote(available[:min(len(available), maxErrorTextBytes)]))
	}
	return nil, err
}

func (c *Client) fetch(request infoRequest) (ret *infoResponse, err error) {
	var payload []byte
	if payload, err = json.Marshal(request); err != nil {
		return nil, fmt.Errorf("Suprsonic: "+i18n.T("search_failed_create_request"), err)
	}

	var req *http.Request
	if req, err = http.NewRequest(http.MethodPost, c.BaseURL+"/v1/video/info", bytes.NewReader(payload)); err != nil {
		return nil, fmt.Errorf("Suprsonic: "+i18n.T("search_failed_create_request"), err)
	}
	req.Header.Set("Authorization", "Bearer "+c.ApiKey.Value)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", userAgent)

	var resp *http.Response
	if resp, err = httpClient.Do(req); err != nil {
		return nil, fmt.Errorf("Suprsonic: "+i18n.T("search_failed_execute_request"), err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBodyBytes))
		var decoded infoResponse
		// A body that is not the JSON envelope leaves the error with its status alone.
		_ = json.Unmarshal(body, &decoded)
		return nil, responseError(resp.StatusCode, decoded.Error)
	}

	var body []byte
	if body, err = io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1)); err != nil {
		return nil, fmt.Errorf("Suprsonic: "+i18n.T("search_failed_decode_response"), err)
	}
	if len(body) > maxResponseBytes {
		return nil, errResponseTooLarge
	}
	ret = &infoResponse{}
	if err = json.Unmarshal(body, ret); err != nil {
		return nil, fmt.Errorf("Suprsonic: "+i18n.T("search_failed_decode_response"), err)
	}
	// A request can fail with HTTP 200; the status is then in the error.
	if !ret.Success {
		status := ret.Error.Status
		if status == 0 {
			status = resp.StatusCode
		}
		return nil, responseError(status, ret.Error)
	}
	return
}

// responseError turns a failed request into an error with the detail, else the title, that
// Suprsonic gave. The rest of the response stays out of the error text.
func responseError(status int, failure apiError) error {
	text := failure.Detail
	if text == "" {
		text = failure.Title
	}
	if text == "" {
		text = http.StatusText(status)
	}
	text = strconv.Quote(text[:min(len(text), maxErrorTextBytes)])
	if status == http.StatusPaymentRequired {
		text += " " + plansURL
	}
	return fmt.Errorf("Suprsonic: "+i18n.T("search_api_request_failed"), status, text)
}

// segmentsToVTT writes each segment as one cue with its text on one line, so no text can end a cue early.
func segmentsToVTT(segments []segment) string {
	var vtt strings.Builder
	vtt.WriteString("WEBVTT\n")
	for _, s := range segments {
		fmt.Fprintf(&vtt, "\n%s --> %s\n%s\n", vttTime(s.Start), vttTime(s.End), strings.Join(strings.Fields(s.Text), " "))
	}
	return vtt.String()
}

// vttTime formats seconds as HH:MM:SS.mmm.
func vttTime(seconds float64) string {
	ms := int64(seconds*1000 + 0.5)
	return fmt.Sprintf("%02d:%02d:%02d.%03d", ms/3600000, ms/60000%60, ms/1000%60, ms%1000)
}
