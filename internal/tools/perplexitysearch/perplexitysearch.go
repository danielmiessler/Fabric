package perplexitysearch

// See https://docs.perplexity.ai/api-reference/search-post for API documentation.

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/danielmiessler/fabric/internal/i18n"
	"github.com/danielmiessler/fabric/internal/plugins"
	"github.com/danielmiessler/fabric/internal/tools/searchutil"
)

var baseURL = "https://api.perplexity.ai"

const (
	maxResults      = 10
	titleMaxChars   = 300
	urlMaxChars     = 2048
	snippetMaxChars = 1000
)

var httpClient = searchutil.NewHTTPClient(nil)

type Client struct {
	*plugins.PluginBase
	ApiKey *plugins.SetupQuestion
}

func NewClient() (ret *Client) {
	label := "Perplexity Search"

	ret = &Client{
		PluginBase: &plugins.PluginBase{
			Name:             label,
			SetupDescription: i18n.T("perplexity_setup_description") + " " + i18n.T("optional_marker"),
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

type searchRequest struct {
	Query      string `json:"query"`
	MaxResults int    `json:"max_results"`
}

type searchResponse struct {
	Results []struct {
		Title   string `json:"title"`
		URL     string `json:"url"`
		Snippet string `json:"snippet"`
	} `json:"results"`
}

// Search returns up to ten results as Markdown.
// Check IsConfigured and supply a nonblank query before calling Search.
func (c *Client) Search(query string) (ret string, err error) {
	var payload []byte
	if payload, err = json.Marshal(searchRequest{
		Query:      query,
		MaxResults: maxResults,
	}); err != nil {
		err = fmt.Errorf(i18n.T("search_failed_create_request"), err)
		return
	}

	var req *http.Request
	if req, err = http.NewRequest(http.MethodPost, baseURL+"/search", bytes.NewReader(payload)); err != nil {
		err = fmt.Errorf(i18n.T("search_failed_create_request"), err)
		return
	}
	req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(c.ApiKey.Value))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Pplx-Integration", "fabric")

	body, err := searchutil.Do(httpClient, req)
	if err != nil {
		return
	}

	var result *searchResponse
	if err = json.Unmarshal(body, &result); err == nil && result == nil {
		err = errors.New(i18n.T("perplexity_expected_search_response"))
	}
	if err != nil {
		err = fmt.Errorf(i18n.T("search_failed_decode_response"), err)
		return
	}

	return result.markdown(), nil
}

func (result *searchResponse) markdown() string {
	sections := make([]string, 0, min(len(result.Results), maxResults))
	for _, r := range result.Results {
		if len(sections) == maxResults {
			break
		}
		link := strings.TrimSpace(searchutil.Sanitize(r.URL))
		if link == "" {
			continue
		}
		title := strings.TrimSpace(searchutil.Sanitize(r.Title))
		if title == "" {
			title = link
		}
		snippet := strings.TrimSpace(searchutil.Sanitize(r.Snippet))
		sections = append(sections, fmt.Sprintf("## %s\n%s\n\n%s",
			searchutil.Truncate(title, titleMaxChars), searchutil.Truncate(link, urlMaxChars), searchutil.Truncate(snippet, snippetMaxChars)))
	}
	if len(sections) == 0 {
		sections = append(sections, "No search results.")
	}
	return strings.Join(sections, "\n\n---\n\n")
}
