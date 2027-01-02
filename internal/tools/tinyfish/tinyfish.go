package tinyfish

// see https://docs.tinyfish.ai for more information

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/danielmiessler/fabric/internal/i18n"
	"github.com/danielmiessler/fabric/internal/plugins"
	"github.com/danielmiessler/fabric/internal/tools/searchutil"
)

var searchURL = "https://api.search.tinyfish.ai/"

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
		link := searchutil.Sanitize(r.URL)
		if strings.TrimSpace(link) == "" {
			continue
		}
		title := strings.TrimSpace(searchutil.Sanitize(r.Title))
		if title == "" {
			title = strings.TrimSpace(link)
		}
		fmt.Fprintf(&sb, "## %s\n%s\n\n%s\n\n",
			searchutil.Truncate(title, titleMaxChars), searchutil.Truncate(link, urlMaxChars), searchutil.Truncate(searchutil.Sanitize(r.Snippet), snippetMaxChars))
		count++
	}
	ret = strings.TrimSpace(sb.String())
	return
}
