package contextdev

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func newTestServer(t *testing.T, handler http.HandlerFunc) {
	server := httptest.NewServer(handler)
	oldURL := searchURL
	searchURL = server.URL
	t.Cleanup(func() {
		searchURL = oldURL
		server.Close()
	})
}

func TestSearchSendsKeyAndFormatsHighlights(t *testing.T) {
	newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, http.MethodPost, r.Method)
		require.Equal(t, "Bearer secret", r.Header.Get("Authorization"))
		var body struct {
			Query      string `json:"query"`
			NumResults int    `json:"numResults"`
			Highlights struct {
				Enabled bool `json:"enabled"`
			} `json:"highlightsOptions"`
		}
		require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		require.Equal(t, "golang generics", body.Query)
		require.Equal(t, 5, body.NumResults)
		require.True(t, body.Highlights.Enabled)

		_, _ = w.Write([]byte(`{"results":[` +
			`{"title":"Go generics","url":"https://go.dev/doc/tutorial/generics","description":"summary","highlights":{"code":"SUCCESS","highlights":["first passage","second passage"]}},` +
			`{"title":"Fallback","url":"https://example.com","description":"description only","highlights":{"code":"TIMEOUT"}}` +
			`]}`))
	})

	client := NewClient()
	client.ApiKey.Value = "secret"

	got, err := client.Search("golang generics")
	require.NoError(t, err)
	require.Equal(t, "## Go generics\nhttps://go.dev/doc/tutorial/generics\n\nfirst passage\n\nsecond passage"+
		"\n\n---\n\n"+
		"## Fallback\nhttps://example.com\n\ndescription only", got)
}

func TestSearchReturnsAPIError(t *testing.T) {
	newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":"Invalid API key"}`))
	})

	client := NewClient()
	client.ApiKey.Value = "bad"

	_, err := client.Search("anything")
	require.ErrorContains(t, err, "Invalid API key")
}

func TestIsConfiguredRequiresApiKey(t *testing.T) {
	client := NewClient()
	require.False(t, client.IsConfigured())

	client.ApiKey.Value = "secret"
	require.True(t, client.IsConfigured())
	require.Equal(t, "CONTEXT_DEV_API_KEY", client.ApiKey.EnvVariable)
}
