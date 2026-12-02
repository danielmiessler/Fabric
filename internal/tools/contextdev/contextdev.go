package contextdev

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/danielmiessler/fabric/internal/i18n"
	"github.com/danielmiessler/fabric/internal/plugins"
)

var searchURL = "https://api.context.dev/v1/web/search"

var httpClient = &http.Client{
	Timeout:       30 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

type Client struct {
	*plugins.PluginBase
	ApiKey *plugins.SetupQuestion
}

func NewClient() *Client {
	client := &Client{PluginBase: &plugins.PluginBase{
		Name:             i18n.T("contextdev_label"),
		SetupDescription: i18n.T("contextdev_setup_description") + " " + i18n.T("optional_marker"),
		EnvNamePrefix:    plugins.BuildEnvVariablePrefix("Context.dev"),
	}}
	client.ApiKey = client.AddSetupQuestion("API Key", false)
	return client
}

func (c *Client) IsConfigured() bool {
	return strings.TrimSpace(c.ApiKey.Value) != ""
}

type searchResult struct {
	Title       string          `json:"title"`
	URL         string          `json:"url"`
	Description string          `json:"description"`
	Highlights  json.RawMessage `json:"highlights"`
}

func (c *Client) Search(query string) (string, error) {
	query = strings.TrimSpace(query)
	if query == "" || !utf8.ValidString(query) || utf8.RuneCountInString(query) > 500 {
		return "", errors.New(i18n.T("contextdev_invalid_query"))
	}
	if !c.IsConfigured() || strings.ContainsAny(c.ApiKey.Value, "\r\n") {
		return "", fmt.Errorf(i18n.T("search_not_configured"), c.GetName())
	}
	payload, _ := json.Marshal(map[string]any{
		"query":             query,
		"numResults":        5,
		"highlightsOptions": map[string]bool{"enabled": true},
	})
	req, err := http.NewRequest(http.MethodPost, searchURL, bytes.NewReader(payload))
	if err != nil {
		return "", errors.New(i18n.T("contextdev_request_failed"))
	}
	req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(c.ApiKey.Value))
	req.Header.Set("Content-Type", "application/json")
	resp, err := httpClient.Do(req)
	if err != nil {
		return "", errors.New(i18n.T("contextdev_request_failed"))
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf(i18n.T("contextdev_api_failed"), resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 2*1024*1024+1))
	if err != nil {
		return "", errors.New(i18n.T("contextdev_request_failed"))
	}
	if len(data) > 2*1024*1024 {
		return "", errors.New(i18n.T("contextdev_invalid_response"))
	}
	var response struct {
		Results json.RawMessage `json:"results"`
		Partial json.RawMessage `json:"partial"`
	}
	if json.Unmarshal(data, &response) != nil || (len(response.Partial) != 0 && string(response.Partial) != "false") || len(response.Results) == 0 || response.Results[0] != '[' {
		return "", errors.New(i18n.T("contextdev_invalid_response"))
	}
	var results []searchResult
	if json.Unmarshal(response.Results, &results) != nil {
		return "", errors.New(i18n.T("contextdev_invalid_response"))
	}
	sections := make([]string, 0, 5)
	for _, result := range results {
		if !validResultURL(result.URL) {
			return "", errors.New(i18n.T("contextdev_invalid_response"))
		}
		content := ""
		if len(result.Highlights) != 0 && string(result.Highlights) != "null" {
			var highlights struct {
				Code     string          `json:"code"`
				Passages json.RawMessage `json:"highlights"`
			}
			if json.Unmarshal(result.Highlights, &highlights) != nil || highlights.Code == "" {
				return "", errors.New(i18n.T("contextdev_invalid_response"))
			}
			if highlights.Code == "SUCCESS" {
				var values []any
				if len(highlights.Passages) == 0 || highlights.Passages[0] != '[' || json.Unmarshal(highlights.Passages, &values) != nil {
					return "", errors.New(i18n.T("contextdev_invalid_response"))
				}
				passages := make([]string, 0, len(values))
				for _, value := range values {
					passage, ok := value.(string)
					if !ok {
						return "", errors.New(i18n.T("contextdev_invalid_response"))
					}
					passages = append(passages, passage)
				}
				content = strings.TrimSpace(strings.Join(passages, "\n"))
			}
		}
		if content == "" {
			content = strings.TrimSpace(i18n.T("contextdev_highlights_unavailable") + " " + result.Description)
		}
		sections = append(sections, fmt.Sprintf("## %s\n%s\n\n%s", result.Title, result.URL, content))
		if len(sections) == 5 {
			break
		}
	}
	if len(sections) == 0 {
		return i18n.T("contextdev_no_results"), nil
	}
	return strings.Join(sections, "\n\n---\n\n"), nil
}

func validResultURL(raw string) bool {
	page, err := url.Parse(raw)
	if err != nil || page.Hostname() == "" || page.User != nil || strings.Contains(raw, "\\") || strings.IndexFunc(raw, unicode.IsSpace) >= 0 {
		return false
	}
	if scheme := strings.ToLower(page.Scheme); scheme != "http" && scheme != "https" {
		return false
	}
	if strings.HasPrefix(page.Host, "[") {
		address, err := netip.ParseAddr(page.Hostname())
		if err != nil || !address.Is6() {
			return false
		}
	} else if strings.Contains(page.Hostname(), ":") {
		return false
	}
	if page.Port() != "" {
		port, err := strconv.Atoi(page.Port())
		if err != nil || port < 1 || port > 65535 {
			return false
		}
	}
	return true
}
