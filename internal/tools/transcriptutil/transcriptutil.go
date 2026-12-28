// Package transcriptutil holds the HTTP and WebVTT code that the transcript APIs share.
package transcriptutil

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/danielmiessler/fabric/internal/i18n"
)

const (
	// MaxResponseBytes bounds a successful response before it is decoded.
	MaxResponseBytes = 16 << 20
	// maxErrorBodyBytes bounds an error response before it is read.
	maxErrorBodyBytes = 64 << 10
	// MaxErrorTextBytes bounds how much of an error response goes into the error text.
	MaxErrorTextBytes = 2 << 10
)

// ErrResponseTooLarge reports a response body above MaxResponseBytes.
var ErrResponseTooLarge responseTooLarge

// responseTooLarge is the type of ErrResponseTooLarge. Its text follows the locale when it is read.
type responseTooLarge struct{}

func (responseTooLarge) Error() string {
	return fmt.Sprintf(i18n.T("response_body_too_large"), MaxResponseBytes)
}

// Subtitles is a subtitle track and the language of the track the API served.
// The JSON names are those of the Tapline response.
type Subtitles struct {
	VTT      string `json:"transcript"`
	Language string `json:"language"`
}

// NewHTTPClient returns a client that never follows redirects: following one could send the API key
// to another host. The redirect comes back as the response.
func NewHTTPClient(timeout time.Duration) *http.Client {
	return &http.Client{
		Timeout: timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}

// Fetch sends req with client. It decodes an HTTP 200 body into target. For another status, it returns
// the status and the start of the body, and no error. Each error starts with name.
func Fetch(name string, client *http.Client, req *http.Request, target any) (status int, errorBody []byte, err error) {
	resp, err := client.Do(req)
	if err != nil {
		return 0, nil, fmt.Errorf(name+": "+i18n.T("search_failed_execute_request"), err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		errorBody, _ = io.ReadAll(io.LimitReader(resp.Body, maxErrorBodyBytes))
		return resp.StatusCode, errorBody, nil
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, MaxResponseBytes+1))
	if err == nil && len(body) > MaxResponseBytes {
		return 0, nil, fmt.Errorf("%s: %w", name, ErrResponseTooLarge)
	}
	if err == nil {
		err = json.Unmarshal(body, target)
	}
	if err != nil {
		return 0, nil, fmt.Errorf(name+": "+i18n.T("search_failed_decode_response"), err)
	}
	return resp.StatusCode, nil, nil
}

// Quote bounds and escapes text from outside Fabric before it goes into an error or the log.
func Quote(text string) string {
	return strconv.Quote(text[:min(len(text), MaxErrorTextBytes)])
}

// escapeVTT escapes "<" and ">", because the VTT reader removes tags and reads "-->" as a cue time.
// It does not escape "&", because the text of an API can already contain entities.
var escapeVTT = strings.NewReplacer("<", "&lt;", ">", "&gt;")

// VTT writes each segment as one cue with its text on one line, so no text can end a cue early.
// cue gives the start and end, in seconds, and the text of a segment.
func VTT[S any](segments []S, cue func(S) (start, end float64, text string)) string {
	var vtt strings.Builder
	vtt.WriteString("WEBVTT\n")
	for _, s := range segments {
		start, end, text := cue(s)
		fmt.Fprintf(&vtt, "\n%s --> %s\n%s\n", vttTime(start), vttTime(end), escapeVTT.Replace(strings.Join(strings.Fields(text), " ")))
	}
	return vtt.String()
}

// vttTime formats seconds as HH:MM:SS.mmm.
func vttTime(seconds float64) string {
	ms := int64(seconds*1000 + 0.5)
	return fmt.Sprintf("%02d:%02d:%02d.%03d", ms/3600000, ms/60000%60, ms/1000%60, ms%1000)
}
