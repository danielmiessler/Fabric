package serpapi

// see https://serpapi.com/search-api for more information

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/danielmiessler/fabric/internal/i18n"
	"github.com/danielmiessler/fabric/internal/plugins"
	"github.com/danielmiessler/fabric/internal/tools/searchutil"
)

var searchURL = "https://serpapi.com/search"

const (
	maxResults      = 10
	snippetMaxChars = 8000
)

var httpClient = searchutil.NewHTTPClient(nil)

type Client struct {
	*plugins.PluginBase
	ApiKey *plugins.SetupQuestion
	Engine *plugins.Setting
}

func NewClient() (ret *Client) {

	label := "SerpApi"

	ret = &Client{
		PluginBase: &plugins.PluginBase{
			Name:             label,
			SetupDescription: i18n.T("serpapi_setup_description") + " " + i18n.T("optional_marker"),
			EnvNamePrefix:    plugins.BuildEnvVariablePrefix(label),
		},
	}

	ret.ApiKey = ret.AddSetupQuestion("API Key", false)
	ret.Engine = ret.AddSetting("Engine", false)

	return
}

// IsConfigured reports whether an API key is set; the key is optional during setup.
func (c *Client) IsConfigured() bool {
	return strings.TrimSpace(c.ApiKey.Value) != ""
}

type searchResult struct {
	Title   string `json:"title"`
	Link    string `json:"link"`
	Snippet string `json:"snippet"`
}

type searchResponse struct {
	OrganicResults []searchResult `json:"organic_results"`
	NewsResults    []searchResult `json:"news_results"`
}

// Search returns the top web or news results for query as Markdown. It returns "" when there are no results.
func (c *Client) Search(query string) (ret string, err error) {
	var req *http.Request
	if req, err = http.NewRequest(http.MethodGet, searchURL, nil); err != nil {
		err = fmt.Errorf(i18n.T("search_failed_create_request"), err)
		return
	}
	req.URL.RawQuery = url.Values{
		"api_key": {strings.TrimSpace(c.ApiKey.Value)},
		"engine":  {cmp.Or(strings.TrimSpace(c.Engine.Value), "google")},
		"q":       {query},
	}.Encode()

	body, err := searchutil.Do(httpClient, req)
	if err != nil {
		// SerpApi takes the key only in the query string, and url.Error prints the URL. Keep only its cause.
		if urlErr, ok := errors.AsType[*url.Error](err); ok {
			err = fmt.Errorf(i18n.T("search_failed_execute_request"), urlErr.Err)
		}
		return
	}

	var result searchResponse
	if err = json.Unmarshal(body, &result); err != nil {
		err = fmt.Errorf(i18n.T("search_failed_decode_response"), err)
		return
	}

	var sections []string
	for _, r := range append(result.OrganicResults, result.NewsResults...) {
		if len(sections) == maxResults {
			break
		}
		if s := searchutil.Section(r.Title, r.Link, r.Snippet, snippetMaxChars); s != "" {
			sections = append(sections, s)
		}
	}
	ret = strings.Join(sections, "\n\n---\n\n")
	return
}
