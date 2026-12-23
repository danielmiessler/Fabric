package searchutil

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode"

	"github.com/danielmiessler/fabric/internal/i18n"
)

const MaxResponseBytes = 1 << 20

var (
	ErrResponseTooLarge = fmt.Errorf("response body exceeds %d bytes", MaxResponseBytes)
	ErrRedirectRejected = errors.New("redirects are not followed")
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
	body, err := io.ReadAll(io.LimitReader(resp.Body, MaxResponseBytes+1))
	if err != nil {
		err = fmt.Errorf("reading response body: %w", err)
	} else if len(body) > MaxResponseBytes {
		err = ErrResponseTooLarge
	}
	if err != nil {
		return nil, fmt.Errorf(i18n.T("search_failed_decode_response"), err)
	}
	return body, nil
}

func Sanitize(s string) string {
	return strings.Map(func(r rune) rune {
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
