package exa

// see https://exa.ai/docs/reference/search for more information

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

var searchURL = "https://api.exa.ai/search"

const (
	maxResults         = 10
	highlightsMaxChars = 20000
)

var httpClient = searchutil.NewHTTPClient(nil)

type Client struct {
	*plugins.PluginBase
	ApiKey *plugins.SetupQuestion
}

func NewClient() (ret *Client) {

	label := "Exa"

	ret = &Client{
		PluginBase: &plugins.PluginBase{
			Name:             label,
			SetupDescription: i18n.T("exa_setup_description") + " " + i18n.T("optional_marker"),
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
		Title      string   `json:"title"`
		URL        string   `json:"url"`
		Highlights []string `json:"highlights"`
	} `json:"results"`
}

// Search returns the top web results for query as Markdown, with the passages that Exa
// picked from each page. It returns "" when there are no results.
func (c *Client) Search(query string) (ret string, err error) {
	var payload []byte
	if payload, err = json.Marshal(map[string]any{
		"query":    query,
		"type":     "auto",
		"contents": map[string]bool{"highlights": true},
	}); err != nil {
		err = fmt.Errorf(i18n.T("search_failed_create_request"), err)
		return
	}

	var req *http.Request
	if req, err = http.NewRequest(http.MethodPost, searchURL, bytes.NewReader(payload)); err != nil {
		err = fmt.Errorf(i18n.T("search_failed_create_request"), err)
		return
	}
	req.Header.Set("x-api-key", strings.TrimSpace(c.ApiKey.Value))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-exa-integration", "fabric")

	body, err := searchutil.Do(httpClient, req)
	if err != nil {
		return
	}

	var result searchResponse
	if err = json.Unmarshal(body, &result); err != nil {
		err = fmt.Errorf(i18n.T("search_failed_decode_response"), err)
		return
	}

	// Passages can have their own headings, so a rule between results keeps them apart.
	var sections []string
	for _, r := range result.Results {
		if len(sections) == maxResults {
			break
		}
		if s := searchutil.Section(r.Title, r.URL, strings.Join(r.Highlights, "\n\n"), highlightsMaxChars); s != "" {
			sections = append(sections, s)
		}
	}
	ret = strings.Join(sections, "\n\n---\n\n")
	return
}
