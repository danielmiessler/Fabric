package olostep

// see https://docs.olostep.com/features/search for more information

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/danielmiessler/fabric/internal/i18n"
	"github.com/danielmiessler/fabric/internal/plugins"
	"github.com/danielmiessler/fabric/internal/tools/searchutil"
)

var searchURL = "https://api.olostep.com/v1/searches"

const (
	maxResults = 5
	// scrapeTimeoutSeconds bounds the time Olostep reads the result pages.
	// A page that is not ready in time comes back without content.
	scrapeTimeoutSeconds = 25
	// maxResponseBytes is larger than the shared limit because the response holds
	// the Markdown of each page. Olostep keeps inline content under 9 MB.
	maxResponseBytes = 10 << 20
	contentMaxChars  = 20000
)

// httpClient waits longer than the shared default, to give time for the search and the scrape.
var httpClient = func() *http.Client {
	c := searchutil.NewHTTPClient(nil)
	c.Timeout = 60 * time.Second
	return c
}()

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

// Search returns the top web results for query as Markdown, with the content of each page
// that Olostep read in time, else its description. It returns "" when there are no results.
func (c *Client) Search(query string) (ret string, err error) {
	var payload []byte
	if payload, err = json.Marshal(searchRequest{
		Query:         query,
		Limit:         maxResults,
		ScrapeOptions: scrapeOptions{Formats: []string{"markdown"}, Timeout: scrapeTimeoutSeconds},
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

	body, err := searchutil.DoLimit(httpClient, req, maxResponseBytes)
	if err != nil {
		return
	}

	var result searchResponse
	if err = json.Unmarshal(body, &result); err != nil {
		err = fmt.Errorf(i18n.T("search_failed_decode_response"), err)
		return
	}

	// Pages have their own headings, so a rule between results keeps them apart.
	var sections []string
	for _, r := range result.Result.Links {
		if len(sections) == maxResults {
			break
		}
		text := cmp.Or(strings.TrimSpace(r.MarkdownContent), r.Description)
		if s := searchutil.Section(r.Title, r.URL, text, contentMaxChars); s != "" {
			sections = append(sections, s)
		}
	}
	ret = strings.Join(sections, "\n\n---\n\n")
	return
}
