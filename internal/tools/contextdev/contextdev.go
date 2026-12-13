package contextdev

// see https://docs.context.dev for more information

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/danielmiessler/fabric/internal/i18n"
	"github.com/danielmiessler/fabric/internal/plugins"
)

var searchURL = "https://api.context.dev/v1/web/search"

var httpClient = &http.Client{Timeout: 30 * time.Second}

type Client struct {
	*plugins.PluginBase
	ApiKey *plugins.SetupQuestion
}

func NewClient() (ret *Client) {

	label := "Context.dev"

	ret = &Client{
		PluginBase: &plugins.PluginBase{
			Name:             label,
			SetupDescription: i18n.T("contextdev_setup_description") + " " + i18n.T("optional_marker"),
			EnvNamePrefix:    plugins.BuildEnvVariablePrefix(label),
		},
	}

	ret.ApiKey = ret.AddSetupQuestion("API Key", false)

	return
}

// IsConfigured reports whether an API key is set; the key is optional during setup.
func (c *Client) IsConfigured() bool {
	return c.ApiKey.Value != ""
}

type searchResponse struct {
	Results []struct {
		Title       string `json:"title"`
		URL         string `json:"url"`
		Description string `json:"description"`
		Highlights  struct {
			Highlights []string `json:"highlights"`
		} `json:"highlights"`
	} `json:"results"`
}

// Search returns the top web results for query as markdown, one section per result,
// with the passages of each page closest to the query when Context.dev found them.
func (c *Client) Search(query string) (ret string, err error) {
	body := map[string]any{
		"query":             query,
		"numResults":        5,
		"highlightsOptions": map[string]bool{"enabled": true},
	}

	payload, _ := json.Marshal(body)

	var req *http.Request
	if req, err = http.NewRequest(http.MethodPost, searchURL, bytes.NewReader(payload)); err != nil {
		err = fmt.Errorf(i18n.T("search_failed_create_request"), err)
		return
	}
	req.Header.Set("Authorization", "Bearer "+c.ApiKey.Value)
	req.Header.Set("Content-Type", "application/json")

	var resp *http.Response
	if resp, err = httpClient.Do(req); err != nil {
		err = fmt.Errorf(i18n.T("search_failed_execute_request"), err)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		err = fmt.Errorf(i18n.T("search_api_request_failed"), resp.StatusCode, string(respBody))
		return
	}

	var result searchResponse
	if err = json.NewDecoder(resp.Body).Decode(&result); err != nil {
		err = fmt.Errorf(i18n.T("search_failed_decode_response"), err)
		return
	}

	// Passages can carry their own headings, so a rule between results keeps them apart.
	sections := make([]string, 0, len(result.Results))
	for _, r := range result.Results {
		content := strings.TrimSpace(strings.Join(r.Highlights.Highlights, "\n\n"))
		if content == "" {
			content = strings.TrimSpace(r.Description)
		}
		sections = append(sections, fmt.Sprintf("## %s\n%s\n\n%s", r.Title, r.URL, content))
	}
	ret = strings.Join(sections, "\n\n---\n\n")
	return
}
