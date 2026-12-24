package exa

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/danielmiessler/fabric/internal/tools/searchutil"
	"github.com/stretchr/testify/require"
)

func withServer(t *testing.T, handler http.HandlerFunc) {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	old := searchURL
	searchURL = server.URL + "/search"
	t.Cleanup(func() { searchURL = old })
}

func newClient(key string) *Client {
	c := NewClient()
	c.ApiKey.Value = key
	return c
}

func TestSearchSendsRequestAndFormatsResults(t *testing.T) {
	type request struct {
		method, path, key, contentType, integration, body string
	}
	reqs := make(chan request, 1)
	withServer(t, func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		reqs <- request{r.Method, r.URL.Path, r.Header.Get("x-api-key"), r.Header.Get("Content-Type"), r.Header.Get("x-exa-integration"), string(body)}
		_, _ = io.WriteString(w, `{"results":[
			{"title":"Go generics","url":"https://go.dev/doc/tutorial/generics","highlights":["First passage.","## Second\npassage"]},
			{"title":"No URL","highlights":["dropped"]},
			{"title":"","url":"https://example.com/none"}
		]}`)
	})

	got, err := newClient("  secret\n").Search("golang generics")
	require.NoError(t, err)
	r := <-reqs
	require.Equal(t, http.MethodPost, r.method)
	require.Equal(t, "/search", r.path)
	require.Equal(t, "secret", r.key)
	require.Equal(t, "application/json", r.contentType)
	require.Equal(t, "fabric", r.integration)
	require.JSONEq(t, `{"query":"golang generics","type":"auto","contents":{"highlights":true}}`, r.body)
	require.Equal(t, "## Go generics\nhttps://go.dev/doc/tutorial/generics\n\nFirst passage.\n\n## Second\npassage"+
		"\n\n---\n\n"+
		"## https://example.com/none\nhttps://example.com/none", got)
}

func TestSearchLimitsResultsAndText(t *testing.T) {
	var body strings.Builder
	body.WriteString(`{"results":[`)
	for i := range maxResults + 1 {
		fmt.Fprintf(&body, `{"url":"https://example.com/%d","highlights":["%s","\u001b[2Jx"]},`, i, strings.Repeat("h", highlightsMaxChars))
	}
	body.WriteString(`{}]}`)
	withServer(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, body.String()) })

	got, err := newClient("k").Search("q")
	require.NoError(t, err)
	sections := strings.Split(got, "\n\n---\n\n")
	require.Len(t, sections, maxResults)
	require.Equal(t, fmt.Sprintf("## https://example.com/9\nhttps://example.com/9\n\n%s…", strings.Repeat("h", highlightsMaxChars)), sections[9])
	require.NotContains(t, got, "\u001b")
}

func TestSearchEmptyResults(t *testing.T) {
	for _, body := range []string{`{"results":[]}`, `{}`, `null`, `{"results":[{"url":"\u001b\n"}]}`} {
		withServer(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, body) })
		got, err := newClient("k").Search("q")
		require.NoError(t, err, body)
		require.Empty(t, got, body)
	}
}

func TestSearchErrorsHideBodyAndKey(t *testing.T) {
	for _, status := range []int{http.StatusUnauthorized, http.StatusTooManyRequests, http.StatusInternalServerError} {
		withServer(t, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(status)
			_, _ = io.WriteString(w, "echo "+r.Header.Get("x-api-key"))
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
		const doc = `{"results":[{"url":"https://example.com"}]}`
		return doc + strings.Repeat(" ", size-len(doc))
	}
	for _, tc := range []struct {
		name, body   string
		tooBig, fail bool
	}{
		{"at limit", padded(searchutil.MaxResponseBytes), false, false},
		{"one byte over", padded(searchutil.MaxResponseBytes + 1), true, true},
		{"malformed", `{"results":`, false, true},
		{"trailing data", `{"results":[]}x`, false, true},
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

func TestIsConfiguredReadsEnv(t *testing.T) {
	t.Setenv("EXA_API_KEY", " ")
	c := NewClient()
	require.NoError(t, c.Configure())
	require.False(t, c.IsConfigured())
	t.Setenv("EXA_API_KEY", "k")
	require.NoError(t, c.Configure())
	require.True(t, c.IsConfigured())
}
