package tinyfish

// see https://docs.tinyfish.ai for more information

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode"

	"github.com/danielmiessler/fabric/internal/i18n"
	"github.com/danielmiessler/fabric/internal/plugins"
)

var searchURL = "https://api.search.tinyfish.ai/"

const (
	maxResults = 10
	// maxResponseBytes bounds a successful response before it is decoded.
	maxResponseBytes = 1 << 20
	// maxErrorBodyBytes bounds how much of an error response is read for diagnostics.
	maxErrorBodyBytes = 2 << 10
	titleMaxChars     = 300
	urlMaxChars       = 2048
	snippetMaxChars   = 1000
)

var (
	errRedirectRejected = errors.New("redirects are not followed")
	errResponseTooLarge = fmt.Errorf("response body exceeds %d bytes", maxResponseBytes)
)

// newHTTPClient never follows redirects: the API does not need them, and
// following one could send X-API-Key or the query to another host or over HTTP.
func newHTTPClient(transport http.RoundTripper) *http.Client {
	return &http.Client{
		Timeout:   30 * time.Second,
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

	label := "TinyFish"

	ret = &Client{
		PluginBase: &plugins.PluginBase{
			Name:             label,
			SetupDescription: i18n.T("tinyfish_setup_description") + " " + i18n.T("optional_marker"),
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

type searchResponse struct {
	Results []struct {
		Title   string `json:"title"`
		URL     string `json:"url"`
		Snippet string `json:"snippet"`
	} `json:"results"`
}

// Search returns the top web results for query as markdown, one section per result.
// It returns an empty string when there are no results, and at most maxResults results.
func (c *Client) Search(query string) (ret string, err error) {
	params := url.Values{}
	params.Set("query", query)

	var req *http.Request
	if req, err = http.NewRequest(http.MethodGet, searchURL+"?"+params.Encode(), nil); err != nil {
		err = fmt.Errorf(i18n.T("search_failed_create_request"), err)
		return
	}
	req.Header.Set("X-API-Key", strings.TrimSpace(c.ApiKey.Value))
	req.Header.Set("X-TF-Client-Name", "fabric")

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

	var sb strings.Builder
	count := 0
	for _, r := range result.Results {
		if count == maxResults {
			break
		}
		link := sanitize(r.URL)
		if strings.TrimSpace(link) == "" {
			continue
		}
		title := strings.TrimSpace(sanitize(r.Title))
		if title == "" {
			title = strings.TrimSpace(link)
		}
		fmt.Fprintf(&sb, "## %s\n%s\n\n%s\n\n",
			truncate(title, titleMaxChars), truncate(link, urlMaxChars), truncate(sanitize(r.Snippet), snippetMaxChars))
		count++
	}
	ret = strings.TrimSpace(sb.String())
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

func sanitize(s string) string {
	return strings.Map(func(r rune) rune {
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
