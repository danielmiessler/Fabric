package transcriptfetch

// see https://transcriptfetch.com/api/v2/openapi.json for more information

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
	defaultBaseURL = "https://transcriptfetch.com"
	userAgent      = "fabric-youtube-transcriptfetch"
	// anyLanguage in a list of fallback languages asks for the language spoken in the video.
	anyLanguage = "*"
	// maxResponseBytes bounds a successful response before it is decoded.
	maxResponseBytes = 16 << 20
	// maxErrorBodyBytes bounds an error response before its code is read.
	maxErrorBodyBytes = 64 << 10
	// maxErrorTextBytes bounds how much of an error response goes into the error text.
	maxErrorTextBytes = 2 << 10
)

var (
	errResponseTooLarge = fmt.Errorf("TranscriptFetch: response body exceeds %d bytes", maxResponseBytes)
	errNoSegments       = errors.New("TranscriptFetch: transcript has no segments")
	// errLanguageUnavailable reports a video without a track in the requested language.
	errLanguageUnavailable = errors.New("language_unavailable")
)

// The client never follows redirects: following one could send the API key to another host.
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

	label := "TranscriptFetch"

	ret = &Client{
		PluginBase: &plugins.PluginBase{
			Name:             i18n.T("transcriptfetch_label"),
			SetupDescription: i18n.T("transcriptfetch_setup_description") + " " + i18n.T("optional_marker"),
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

// Subtitles is a subtitle track and the language of the track TranscriptFetch served.
type Subtitles struct {
	VTT      string
	Language string
}

type transcriptRequest struct {
	Video string `json:"video"`
	// Mode is always "captions", the one mode that never charges for audio transcription.
	Mode     string `json:"mode"`
	Language string `json:"language,omitempty"`
}

type segment struct {
	Start    float64 `json:"start"`
	Duration float64 `json:"duration"`
	Text     string  `json:"text"`
}

type transcriptResponse struct {
	Data struct {
		Language string    `json:"language"`
		Segments []segment `json:"segments"`
	} `json:"data"`
}

type errorResponse struct {
	Error struct {
		Code string `json:"code"`
	} `json:"error"`
}

// GrabSubtitlesVTT returns the subtitles of videoId as a WebVTT document.
// It asks for language first, then for each of fallbackLanguages in order, where "*" is the
// language spoken in the video. An empty language asks for the spoken language too.
// A request for a language that the video does not have is free.
func (c *Client) GrabSubtitlesVTT(videoId string, language string, fallbackLanguages []string) (ret *Subtitles, err error) {
	asked := make(map[string]bool)
	for _, candidate := range append([]string{language}, fallbackLanguages...) {
		if candidate == anyLanguage {
			candidate = ""
		}
		// "" and "*" both ask for the spoken language, so one request is enough for both.
		if asked[candidate] {
			continue
		}
		asked[candidate] = true
		var response *transcriptResponse
		if response, err = c.fetch(transcriptRequest{Video: videoId, Mode: "captions", Language: candidate}); err == nil {
			if len(response.Data.Segments) == 0 {
				return nil, errNoSegments
			}
			return &Subtitles{VTT: segmentsToVTT(response.Data.Segments), Language: response.Data.Language}, nil
		}
		if !errors.Is(err, errLanguageUnavailable) {
			return nil, err
		}
	}
	return nil, err
}

func (c *Client) fetch(request transcriptRequest) (ret *transcriptResponse, err error) {
	var payload []byte
	if payload, err = json.Marshal(request); err != nil {
		return nil, fmt.Errorf("TranscriptFetch: "+i18n.T("search_failed_create_request"), err)
	}

	var req *http.Request
	if req, err = http.NewRequest(http.MethodPost, c.BaseURL+"/api/v2/transcripts/video", bytes.NewReader(payload)); err != nil {
		return nil, fmt.Errorf("TranscriptFetch: "+i18n.T("search_failed_create_request"), err)
	}
	req.Header.Set("Authorization", "Bearer "+c.ApiKey.Value)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", userAgent)

	var resp *http.Response
	if resp, err = httpClient.Do(req); err != nil {
		return nil, fmt.Errorf("TranscriptFetch: "+i18n.T("search_failed_execute_request"), err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, responseError(resp)
	}

	var body []byte
	if body, err = io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1)); err != nil {
		return nil, fmt.Errorf("TranscriptFetch: "+i18n.T("search_failed_decode_response"), err)
	}
	if len(body) > maxResponseBytes {
		return nil, errResponseTooLarge
	}
	ret = &transcriptResponse{}
	if err = json.Unmarshal(body, ret); err != nil {
		return nil, fmt.Errorf("TranscriptFetch: "+i18n.T("search_failed_decode_response"), err)
	}
	return
}

// responseError turns a response without a transcript into an error. It wraps
// errLanguageUnavailable when the video has no track in the requested language.
func responseError(resp *http.Response) (err error) {
	body, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBodyBytes))
	text := body[:min(len(body), maxErrorTextBytes)]
	err = fmt.Errorf("TranscriptFetch: "+i18n.T("search_api_request_failed"), resp.StatusCode, strconv.Quote(string(text)))

	var decoded errorResponse
	if json.Unmarshal(body, &decoded) == nil && decoded.Error.Code == errLanguageUnavailable.Error() {
		err = fmt.Errorf("%w: %w", err, errLanguageUnavailable)
	}
	return
}

// segmentsToVTT writes each segment as one cue with its text on one line, so no text can end a cue early.
func segmentsToVTT(segments []segment) string {
	var vtt strings.Builder
	vtt.WriteString("WEBVTT\n")
	for _, s := range segments {
		fmt.Fprintf(&vtt, "\n%s --> %s\n%s\n", vttTime(s.Start), vttTime(s.Start+s.Duration), strings.Join(strings.Fields(s.Text), " "))
	}
	return vtt.String()
}

// vttTime formats seconds as HH:MM:SS.mmm.
func vttTime(seconds float64) string {
	ms := int64(seconds*1000 + 0.5)
	return fmt.Sprintf("%02d:%02d:%02d.%03d", ms/3600000, ms/60000%60, ms/1000%60, ms%1000)
}
