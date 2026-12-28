package suprsonic

// see https://suprsonic.ai for more information

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/danielmiessler/fabric/internal/i18n"
	"github.com/danielmiessler/fabric/internal/plugins"
	"github.com/danielmiessler/fabric/internal/tools/transcriptutil"
)

const (
	defaultBaseURL = "https://suprsonic.ai"
	plansURL       = "https://suprsonic.ai/plans"
	userAgent      = "fabric-youtube-suprsonic"
	// anyLanguage in a list of fallback languages asks for the language spoken in the video.
	anyLanguage = "*"
	// originalLanguage is how Suprsonic names the language spoken in the video.
	originalLanguage = "original"
)

var (
	errNoSegments = errors.New("Suprsonic: transcript has no segments")
	errNoCaptions = errors.New("Suprsonic: this video has no captions")
	// errLanguagesUnknown reports a response without captions that does not list the languages of the video.
	errLanguagesUnknown = errors.New("Suprsonic: the response has no captions and no captions_languages list")
	// errLanguageUnavailable reports a video without a track in the requested language.
	errLanguageUnavailable = errors.New("language_unavailable")
)

var httpClient = transcriptutil.NewHTTPClient(90 * time.Second)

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
		// It is empty when the video has no captions, and nil when the response does not have the list.
		CaptionsLanguages []string `json:"captions_languages"`
		// CaptionsNote tells a person why Captions is nil. Fabric shows it, but does not parse it.
		CaptionsNote string `json:"captions_note"`
	} `json:"data"`
	Error apiError `json:"error"`
}

// GrabSubtitlesVTT returns the subtitles of videoId as a WebVTT document.
// It asks for language first, then for each of fallbackLanguages in order, where "*" is the
// language spoken in the video. An empty language asks for the spoken language too.
// A request for a language that the video does not have costs a credit when the video has
// captions in other languages, so no request is repeated for a primary language that missed:
// Suprsonic already answers "pt-BR" with any "pt" track.
func (c *Client) GrabSubtitlesVTT(videoId string, language string, fallbackLanguages []string) (ret *transcriptutil.Subtitles, err error) {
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
			return &transcriptutil.Subtitles{VTT: transcriptutil.VTT(found.Lines, func(s segment) (float64, float64, string) { return s.Start, s.End, s.Text }), Language: found.Language}, nil
		}
		// Without the list, the video can have captions or not, and another request can cost a credit.
		if response.Data.CaptionsLanguages == nil {
			if note := response.Data.CaptionsNote; note != "" {
				return nil, fmt.Errorf("%w: %s", errLanguagesUnknown, quote(note))
			}
			return nil, errLanguagesUnknown
		}
		// A video without any captions has none in the next language either.
		if len(response.Data.CaptionsLanguages) == 0 {
			return nil, errNoCaptions
		}
		err = fmt.Errorf("Suprsonic: %w: %s", errLanguageUnavailable, quote(strings.Join(response.Data.CaptionsLanguages, ", ")))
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

	ret = &infoResponse{}
	status, errorBody, err := transcriptutil.Fetch("Suprsonic", httpClient, req, ret)
	if err != nil {
		return nil, err
	}
	if status != http.StatusOK {
		// The API reference puts the error in "detail". The envelope puts it in "error".
		var decoded struct {
			Error  apiError `json:"error"`
			Detail apiError `json:"detail"`
		}
		// A body in another format leaves the error with its status alone.
		_ = json.Unmarshal(errorBody, &decoded)
		return nil, responseError(status, cmp.Or(decoded.Error, decoded.Detail))
	}
	// A request can fail with HTTP 200; the status is then in the error.
	if !ret.Success {
		return nil, responseError(cmp.Or(ret.Error.Status, status), ret.Error)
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
	text = quote(text)
	if status == http.StatusPaymentRequired {
		text += " " + plansURL
	}
	return fmt.Errorf("Suprsonic: "+i18n.T("search_api_request_failed"), status, text)
}

// quote bounds and escapes text from a response before it goes into an error.
func quote(text string) string {
	return strconv.Quote(text[:min(len(text), transcriptutil.MaxErrorTextBytes)])
}
