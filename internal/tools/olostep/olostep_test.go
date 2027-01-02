package olostep

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/danielmiessler/fabric/internal/tools/searchutil"
	"github.com/stretchr/testify/require"
)

func withServer(t *testing.T, handler http.HandlerFunc) {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	old := searchURL
	searchURL = server.URL + "/v1/searches"
	t.Cleanup(func() { searchURL = old })
}

func newClient(key string) *Client {
	c := NewClient()
	c.ApiKey.Value = key
	return c
}

func TestSearchSendsRequestAndFormatsResults(t *testing.T) {
	type request struct {
		method, path, auth, contentType, body string
	}
	reqs := make(chan request, 1)
	withServer(t, func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		reqs <- request{r.Method, r.URL.Path, r.Header.Get("Authorization"), r.Header.Get("Content-Type"), string(body)}
		_, _ = io.WriteString(w, `{"result":{"links":[
			{"title":"Go generics","url":"https://go.dev/doc/tutorial/generics","description":"unused","markdown_content":"# Tutorial\r\n\n\tcode"},
			{"title":"No URL","markdown_content":"dropped"},
			{"title":"Slow page","url":"https://example.com/slow","description":"Fallback description.","markdown_content":" \n "}
		]}}`)
	})

	got, err := newClient("  secret\n").Search("golang generics")
	require.NoError(t, err)
	r := <-reqs
	require.Equal(t, http.MethodPost, r.method)
	require.Equal(t, "/v1/searches", r.path)
	require.Equal(t, "Bearer secret", r.auth)
	require.Equal(t, "application/json", r.contentType)
	require.JSONEq(t, `{"query":"golang generics","limit":5,"scrape_options":{"formats":["markdown"],"timeout":25}}`, r.body)
	require.Equal(t, "## Go generics\nhttps://go.dev/doc/tutorial/generics\n\n# Tutorial\n\n\tcode"+
		"\n\n---\n\n"+
		"## Slow page\nhttps://example.com/slow\n\nFallback description.", got)
}

func TestSearchLimitsResultsAndContent(t *testing.T) {
	var body strings.Builder
	body.WriteString(`{"result":{"links":[`)
	for i := range maxResults + 1 {
		fmt.Fprintf(&body, `{"url":"https://example.com/%d","markdown_content":"%s\u001b[2Jx"},`, i, strings.Repeat("m", contentMaxChars))
	}
	body.WriteString(`{}]}}`)
	withServer(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, body.String()) })

	got, err := newClient("k").Search("q")
	require.NoError(t, err)
	sections := strings.Split(got, "\n\n---\n\n")
	require.Len(t, sections, maxResults)
	require.Equal(t, fmt.Sprintf("## https://example.com/4\nhttps://example.com/4\n\n%s…", strings.Repeat("m", contentMaxChars)), sections[4])
	require.NotContains(t, got, "\u001b")
}

func TestSearchEmptyResults(t *testing.T) {
	for _, body := range []string{`{"result":{"links":[]}}`, `{}`, `null`, `{"result":{"links":[{"url":"\u001b\n"}]}}`} {
		withServer(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, body) })
		got, err := newClient("k").Search("q")
		require.NoError(t, err, body)
		require.Empty(t, got, body)
	}
}

func TestSearchErrorsHideBodyAndKey(t *testing.T) {
	for _, status := range []int{http.StatusUnauthorized, http.StatusPaymentRequired, http.StatusInternalServerError} {
		withServer(t, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(status)
			_, _ = io.WriteString(w, "echo "+r.Header.Get("Authorization"))
		})
		_, err := newClient("secret-key").Search("q")
		require.EqualError(t, err, fmt.Sprintf("API request failed: status %d", status))
	}
}

func TestSearchRejectsRedirects(t *testing.T) {
	var hits atomic.Int32
	other := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { hits.Add(1) }))
	t.Cleanup(other.Close)
	for _, code := range []int{http.StatusFound, http.StatusTemporaryRedirect, http.StatusPermanentRedirect} {
		withServer(t, func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, other.URL+"/steal?token=private-token", code)
		})
		_, err := newClient("secret").Search("q")
		require.ErrorIs(t, err, searchutil.ErrRedirectRejected)
		require.NotContains(t, err.Error(), "private-token")
	}
	require.Zero(t, hits.Load())
}

func TestSearchResponseSize(t *testing.T) {
	padded := func(size int) string {
		const doc = `{"result":{"links":[{"url":"https://example.com"}]}}`
		return doc + strings.Repeat(" ", size-len(doc))
	}
	for _, tc := range []struct {
		name, body   string
		tooBig, fail bool
	}{
		{"above the shared limit", padded(2 * searchutil.MaxResponseBytes), false, false},
		{"at limit", padded(maxResponseBytes), false, false},
		{"one byte over", padded(maxResponseBytes + 1), true, true},
		{"malformed", `{"result":`, false, true},
		{"trailing data", `{}x`, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			withServer(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, tc.body) })
			got, err := newClient("k").Search("q")
			if !tc.fail {
				require.NoError(t, err)
				require.Contains(t, got, "https://example.com")
				return
			}
			require.ErrorContains(t, err, "failed to decode response")
			require.Equal(t, tc.tooBig, errors.Is(err, searchutil.ErrResponseTooLarge))
		})
	}
}

func TestHTTPClientWaitsForScrape(t *testing.T) {
	require.Equal(t, 60*time.Second, httpClient.Timeout)
}

func TestIsConfiguredReadsEnv(t *testing.T) {
	t.Setenv("OLOSTEP_API_KEY", " ")
	c := NewClient()
	require.NoError(t, c.Configure())
	require.False(t, c.IsConfigured())
	t.Setenv("OLOSTEP_API_KEY", "k")
	require.NoError(t, c.Configure())
	require.True(t, c.IsConfigured())
}
