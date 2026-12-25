package serpapi

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/danielmiessler/fabric/internal/tools/searchutil"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestServer(t *testing.T, handler http.HandlerFunc) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	old := searchURL
	searchURL = server.URL + "/search"
	t.Cleanup(func() { searchURL = old })
	return server
}

func TestSearch(t *testing.T) {
	for _, tc := range []struct {
		name, engine, wantEngine, body, want string
	}{
		{"default engine", "", "google",
			`{"organic_results":[{"title":"Go","link":"https://go.dev","snippet":"Text"},{"title":"No link"}]}`,
			"## Go\nhttps://go.dev\n\nText"},
		{"news engine", " google_news ", "google_news",
			`{"news_results":[{"title":"A","link":"https://example.com/a"},{"title":"B","link":"https://example.com/b"}]}`,
			"## A\nhttps://example.com/a\n\n---\n\n## B\nhttps://example.com/b"},
		{"no results", "", "google",
			`{"search_metadata":{"status":"Success"},"error":"Google hasn't returned any results for this query."}`, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("SERPAPI_API_KEY", " secret-key ")
			t.Setenv("SERPAPI_ENGINE", tc.engine)
			client := NewClient()
			require.NoError(t, client.Configure())
			newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, url.Values{"api_key": {"secret-key"}, "engine": {tc.wantEngine}, "q": {"C++ & Go"}}, r.URL.Query())
				_, _ = io.WriteString(w, tc.body)
			})

			got, err := client.Search("C++ & Go")
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}

func TestSearchErrorsAndRedirectsHideKey(t *testing.T) {
	newTestServer(t, nil).Close()
	client := NewClient()
	client.ApiKey.Value = "secret-key"

	_, err := client.Search("q")
	require.ErrorContains(t, err, "failed to execute request")
	require.NotContains(t, err.Error(), "secret-key")
	_, hasURLErr := errors.AsType[*url.Error](err)
	require.False(t, hasURLErr)

	newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/other?"+r.URL.RawQuery, http.StatusTemporaryRedirect)
	})
	_, err = client.Search("q")
	require.ErrorIs(t, err, searchutil.ErrRedirectRejected)
	require.NotContains(t, err.Error(), "secret-key")
}
