package searchutil

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode"

	"github.com/danielmiessler/fabric/internal/i18n"
)

const (
	MaxResponseBytes = 1 << 20
	titleMaxChars    = 300
	urlMaxChars      = 2048
)

var (
	ErrResponseTooLarge = i18n.Error("search_response_too_large")
	ErrRedirectRejected = i18n.Error("search_redirect_rejected")
)

// NewHTTPClient blocks redirects to keep credentials and queries on the original host.
func NewHTTPClient(transport http.RoundTripper) *http.Client {
	return &http.Client{
		Timeout:   30 * time.Second,
		Transport: transport,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return ErrRedirectRejected
		},
	}
}

// Do returns a bounded response. Error bodies and redirect URLs can contain secrets.
func Do(client *http.Client, req *http.Request) ([]byte, error) {
	return DoLimit(client, req, MaxResponseBytes)
}

// DoLimit is Do with a different size limit for the response body.
func DoLimit(client *http.Client, req *http.Request, limit int) ([]byte, error) {
	resp, err := client.Do(req)
	if err != nil {
		if errors.Is(err, ErrRedirectRejected) {
			err = ErrRedirectRejected
		}
		return nil, fmt.Errorf(i18n.T("search_failed_execute_request"), err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf(i18n.T("search_api_request_failed_status"), resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, int64(limit)+1))
	if err != nil {
		err = fmt.Errorf(i18n.T("search_failed_read_response_body"), err)
	} else if len(body) > limit {
		err = fmt.Errorf(i18n.T("search_response_too_large_limit"), ErrResponseTooLarge, limit)
	}
	if err != nil {
		return nil, fmt.Errorf(i18n.T("search_failed_decode_response"), err)
	}
	return body, nil
}

func Sanitize(s string) string {
	return sanitize(s, "")
}

// sanitize replaces control characters and invalid UTF-8 with spaces, but keeps the runes in keep.
func sanitize(s, keep string) string {
	return strings.Map(func(r rune) rune {
		if strings.ContainsRune(keep, r) {
			return r
		}
		if r == unicode.ReplacementChar || unicode.IsControl(r) {
			return ' '
		}
		return r
	}, strings.ToValidUTF8(s, " "))
}

func Truncate(s string, max int) string {
	if runes := []rune(s); len(runes) > max {
		return string(runes[:max]) + "…"
	}
	return s
}

// Section formats one result as Markdown: title, URL, then text. It returns "" when the URL is blank,
// and uses the URL as the title when the title is blank. The text keeps its line breaks and tabs.
func Section(title, link, text string, textMaxChars int) string {
	link = strings.TrimSpace(Sanitize(link))
	if link == "" {
		return ""
	}
	title = cmp.Or(strings.TrimSpace(Sanitize(title)), link)
	text = strings.TrimSpace(sanitize(strings.ReplaceAll(text, "\r\n", "\n"), "\n\t"))
	return strings.TrimSpace(fmt.Sprintf("## %s\n%s\n\n%s",
		Truncate(title, titleMaxChars), Truncate(link, urlMaxChars), Truncate(text, textMaxChars)))
}
