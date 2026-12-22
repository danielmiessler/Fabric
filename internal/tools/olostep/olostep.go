package olostep

// see https://docs.olostep.com/features/search for more information

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
	"unicode"

	"github.com/danielmiessler/fabric/internal/i18n"
	"github.com/danielmiessler/fabric/internal/plugins"
)

var searchURL = "https://api.olostep.com/v1/searches"

const (
	maxResults = 5
	// scrapeTimeoutSeconds bounds the time Olostep spends reading the result pages.
	// Pages that are not ready in time come back without content.
	scrapeTimeoutSeconds = 25
	// maxResponseBytes bounds a successful response before it is decoded. The response
	// carries the Markdown of every result page, and Olostep keeps the inline content under 9 MB.
	maxResponseBytes = 10 << 20
	// maxErrorBodyBytes bounds how much of an error response is read for diagnostics.
	maxErrorBodyBytes = 2 << 10
	titleMaxChars     = 300
	urlMaxChars       = 2048
	contentMaxChars   = 20000
)

var (
	errRedirectRejected = errors.New("redirects are not followed")
	errResponseTooLarge = fmt.Errorf("response body exceeds %d bytes", maxResponseBytes)
)

// newHTTPClient never follows redirects: the API does not need them, and
// following one could send the Authorization header or the query to another host or over HTTP.
// The timeout leaves room for the search and for the scrape phase that Olostep bounds itself.
func newHTTPClient(transport http.RoundTripper) *http.Client {
	return &http.Client{
		Timeout:   60 * time.Second,
		Transport: transport,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return errRedirectRejected
		},
	}
}

var httpClient = newHTTPClient(nil)

type Client struct {
	*plugins.PluginBase
	ApiKey *plugins.SetupQuestion
}

func NewClient() (ret *Client) {

	label := "Olostep"

	ret = &Client{
		PluginBase: &plugins.PluginBase{
			Name:             label,
			SetupDescription: i18n.T("olostep_setup_description") + " " + i18n.T("optional_marker"),
			EnvNamePrefix:    plugins.BuildEnvVariablePrefix(label),
		},
	}

	ret.ApiKey = ret.AddSetupQuestion("API Key", false)

	return
}

// IsConfigured reports whether an API key is set; the key is optional during setup.
func (c *Client) IsConfigured() bool {
	return strings.TrimSpace(c.ApiKey.Value) != ""
}

type scrapeOptions struct {
	Formats []string `json:"formats"`
	Timeout int      `json:"timeout"`
}

type searchRequest struct {
	Query         string        `json:"query"`
	Limit         int           `json:"limit"`
	ScrapeOptions scrapeOptions `json:"scrape_options"`
}

type searchResponse struct {
	Result struct {
		Links []struct {
			URL             string `json:"url"`
			Title           string `json:"title"`
			Description     string `json:"description"`
			MarkdownContent string `json:"markdown_content"`
		} `json:"links"`
	} `json:"result"`
}

// Search returns the top web results for query as markdown, one section per result,
// with the page content of each result when Olostep could read the page in time.
// It returns an empty string when there are no results, and at most maxResults results.
func (c *Client) Search(query string) (ret string, err error) {
	var payload []byte
	if payload, err = json.Marshal(searchRequest{
		Query: query,
		Limit: maxResults,
		ScrapeOptions: scrapeOptions{
			Formats: []string{"markdown"},
			Timeout: scrapeTimeoutSeconds,
		},
	}); err != nil {
		err = fmt.Errorf(i18n.T("search_failed_create_request"), err)
		return
	}

	var req *http.Request
	if req, err = http.NewRequest(http.MethodPost, searchURL, bytes.NewReader(payload)); err != nil {
		err = fmt.Errorf(i18n.T("search_failed_create_request"), err)
		return
	}
	req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(c.ApiKey.Value))
	req.Header.Set("Content-Type", "application/json")

	var resp *http.Response
	if resp, err = httpClient.Do(req); err != nil {
		err = fmt.Errorf(i18n.T("search_failed_execute_request"), err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		err = fmt.Errorf(i18n.T("search_api_request_failed"), resp.StatusCode, readDiagnostic(resp.Body))
		return
	}

	var body []byte
	if body, err = readLimited(resp.Body, maxResponseBytes); err != nil {
		err = fmt.Errorf(i18n.T("search_failed_decode_response"), err)
		return
	}

	var result searchResponse
	if err = json.Unmarshal(body, &result); err != nil {
		err = fmt.Errorf(i18n.T("search_failed_decode_response"), err)
		return
	}

	// Pages bring their own headings, so a rule between results keeps them apart.
	sections := make([]string, 0, min(len(result.Result.Links), maxResults))
	for _, r := range result.Result.Links {
		if len(sections) == maxResults {
			break
		}
		link := strings.TrimSpace(sanitize(r.URL))
		if link == "" {
			continue
		}
		title := strings.TrimSpace(sanitize(r.Title))
		if title == "" {
			title = link
		}
		content := strings.TrimSpace(sanitizeContent(r.MarkdownContent))
		if content == "" {
			content = strings.TrimSpace(sanitize(r.Description))
		}
		sections = append(sections, fmt.Sprintf("## %s\n%s\n\n%s",
			truncate(title, titleMaxChars), truncate(link, urlMaxChars), truncate(content, contentMaxChars)))
	}
	ret = strings.Join(sections, "\n\n---\n\n")
	return
}

// readLimited reads at most limit bytes and reports errResponseTooLarge when the
// body is longer, even if the first limit bytes are valid JSON.
func readLimited(r io.Reader, limit int64) ([]byte, error) {
	body, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, fmt.Errorf("reading response body: %w", err)
	}
	if int64(len(body)) > limit {
		return nil, errResponseTooLarge
	}
	return body, nil
}

// readDiagnostic returns a bounded, printable excerpt of an error response.
func readDiagnostic(r io.Reader) string {
	body, err := io.ReadAll(io.LimitReader(r, maxErrorBodyBytes+1))
	truncated := len(body) > maxErrorBodyBytes
	if truncated {
		body = body[:maxErrorBodyBytes]
	}
	text := sanitize(string(body))
	if truncated {
		text += " …(truncated)"
	}
	if err != nil {
		text += fmt.Sprintf(" (reading response body: %v)", err)
	}
	return text
}

// sanitize replaces control characters and invalid UTF-8 with spaces, so a single-line
// field cannot send escape sequences to the terminal or add lines to the markdown.
func sanitize(s string) string {
	return strings.Map(func(r rune) rune {
		if r == unicode.ReplacementChar || (unicode.IsControl(r) && r != ' ') {
			return ' '
		}
		return r
	}, strings.ToValidUTF8(s, " "))
}

// sanitizeContent is sanitize for page Markdown: it keeps newlines and tabs.
func sanitizeContent(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.Map(func(r rune) rune {
		if r == '\n' || r == '\t' {
			return r
		}
		if r == unicode.ReplacementChar || (unicode.IsControl(r) && r != ' ') {
			return ' '
		}
		return r
	}, strings.ToValidUTF8(s, " "))
}

func truncate(s string, max int) string {
	if runes := []rune(s); len(runes) > max {
		return string(runes[:max]) + "…"
	}
	return s
}
