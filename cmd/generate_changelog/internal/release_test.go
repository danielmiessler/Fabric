package internal

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/go-github/v94/github"
	"github.com/stretchr/testify/require"
)

// The update must send only the release body, so that GitHub keeps all other
// release fields.
func TestUpdateReleaseForRepoSendsOnlyBody(t *testing.T) {
	var patched string
	mux := http.NewServeMux()
	mux.HandleFunc("GET /repos/o/r/releases/tags/v1.0.0", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"id":7,"tag_name":"v1.0.0","body":"old"}`)
	})
	mux.HandleFunc("PATCH /repos/o/r/releases/7", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		patched = string(body)
		_, _ = io.WriteString(w, `{"id":7}`)
	})
	server := httptest.NewServer(mux)
	defer server.Close()

	baseURL := server.URL + "/"
	client, err := github.NewClient(github.WithURLs(&baseURL, nil))
	require.NoError(t, err)

	rm := &ReleaseManager{}
	require.NoError(t, rm.updateReleaseForRepo(context.Background(), client, "o", "r", "v1.0.0", "new"))
	require.JSONEq(t, `{"body":"new"}`, patched)
}
