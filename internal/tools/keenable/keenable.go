package keenable

// see https://keenable.ai for more information

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/danielmiessler/fabric/internal/i18n"
	"github.com/danielmiessler/fabric/internal/plugins"
	"github.com/danielmiessler/fabric/internal/tools/searchutil"
)

// The public endpoint works without an API key; the keyed endpoint is used
// when an API key is configured.
var (
	publicSearchURL = "https://api.keenable.ai/v1/search/public"
	keyedSearchURL  = "https://api.keenable.ai/v1/search"
)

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

	label := "Keenable"

	ret = &Client{
		PluginBase: &plugins.PluginBase{
			Name:             label,
			SetupDescription: i18n.T("keenable_setup_description") + " " + i18n.T("optional_marker"),
			EnvNamePrefix:    plugins.BuildEnvVariablePrefix(label),
		},
	}

	ret.ApiKey = ret.AddSetupQuestion("API Key", false)

	return
}

type searchResponse struct {
	Results []struct {
		Title       string `json:"title"`
		URL         string `json:"url"`
		Description string `json:"description"`
		Snippet     string `json:"snippet"`
	} `json:"results"`
}

// Search returns the web results for query as markdown, one section per result.
// It works without an API key via Keenable's public endpoint.
func (c *Client) Search(query string) (ret string, err error) {
	var payload []byte
	if payload, err = json.Marshal(map[string]any{"query": query, "max_results": maxResults}); err != nil {
		err = fmt.Errorf(i18n.T("search_failed_create_request"), err)
		return
	}

	endpoint := publicSearchURL
	apiKey := strings.TrimSpace(c.ApiKey.Value)
	if apiKey != "" {
		endpoint = keyedSearchURL
	}

	var req *http.Request
	if req, err = http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(payload)); err != nil {
		err = fmt.Errorf(i18n.T("search_failed_create_request"), err)
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Keenable-Title", "Fabric")
	if apiKey != "" {
		req.Header.Set("X-API-Key", apiKey)
	}

	body, err := searchutil.Do(httpClient, req)
	if err != nil {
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
		if r.URL == "" {
			continue
		}
		text := r.Description
		if text == "" {
			text = r.Snippet
		}
		fmt.Fprintf(&sb, "## %s\n%s\n\n%s\n\n",
			searchutil.Truncate(r.Title, titleMaxChars), searchutil.Truncate(r.URL, urlMaxChars), searchutil.Truncate(text, snippetMaxChars))
		count++
	}
	ret = strings.TrimSpace(sb.String())
	return
}
