package perplexitysearch

import (
	"encoding/json"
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

type captured struct {
	method, path, rawQuery, auth, contentType, integration string
	body                                                   []byte
}

func withServer(t *testing.T, respond http.HandlerFunc) {
	t.Helper()
	server := httptest.NewServer(respond)
	useURL(t, server.URL)
	t.Cleanup(server.Close)
}

func captureRequest(t *testing.T, respond http.HandlerFunc) <-chan captured {
	t.Helper()
	reqs := make(chan captured, 1)
	withServer(t, func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		select {
		case reqs <- captured{
			method:      r.Method,
			path:        r.URL.Path,
			rawQuery:    r.URL.RawQuery,
			auth:        r.Header.Get("Authorization"),
			contentType: r.Header.Get("Content-Type"),
			integration: r.Header.Get("X-Pplx-Integration"),
			body:        body,
		}:
		default:
			t.Error("unexpected extra request")
		}
		respond(w, r)
	})
	return reqs
}

func useURL(t *testing.T, u string) {
	t.Helper()
	old := baseURL
	baseURL = u
	t.Cleanup(func() { baseURL = old })
}

func newClient(key string) *Client {
	c := NewClient()
	c.ApiKey.Value = key
	return c
}

func TestSearchSendsRequestAndFormatsResults(t *testing.T) {
	reqs := captureRequest(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"req-1","results":[` +
			`{"title":"Go generics","url":"https://go.dev/doc/tutorial/generics","snippet":"  This tutorial introduces generics in Go.\n","date":"2026-10-01","last_updated":"2026-11-15"},` +
			`{"title":"No URL","snippet":"dropped"},` +
			`{"title":"Null dates","url":"https://example.com/null","snippet":"Second result with null date fields.","date":null,"last_updated":null},` +
			`{"title":"Absent dates","url":"https://example.com/absent","snippet":"Third result without date fields."}` +
			`]}`))
	})

	got, err := newClient("secret").Search("golang generics")
	require.NoError(t, err)
	r := <-reqs
	require.Equal(t, http.MethodPost, r.method)
	require.Equal(t, "/search", r.path)
	require.Equal(t, "Bearer secret", r.auth)
	require.Equal(t, "application/json", r.contentType)
	require.Equal(t, "fabric", r.integration)

	require.JSONEq(t, `{"query":"golang generics","max_results":10}`, string(r.body))

	require.Equal(t,
		"## Go generics\nhttps://go.dev/doc/tutorial/generics\n\nThis tutorial introduces generics in Go."+
			"\n\n---\n\n"+
			"## Null dates\nhttps://example.com/null\n\nSecond result with null date fields."+
			"\n\n---\n\n"+
			"## Absent dates\nhttps://example.com/absent\n\nThird result without date fields.",
		got,
	)
}

func TestSearchTrimsKeyAndKeepsKeyOutOfURL(t *testing.T) {
	reqs := captureRequest(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"results":[]}`))
	})

	_, err := newClient("  secret\n").Search("a&b=c")
	require.NoError(t, err)
	r := <-reqs
	require.Equal(t, "Bearer secret", r.auth)
	require.Empty(t, r.rawQuery)
}

func TestNewClientApiKeySetting(t *testing.T) {
	client := NewClient()
	require.Equal(t, "PERPLEXITY_SEARCH_API_KEY", client.ApiKey.EnvVariable)
	require.False(t, client.ApiKey.Required)
}

func TestIsConfiguredRequiresApiKey(t *testing.T) {
	t.Setenv("PERPLEXITY_SEARCH_API_KEY", "")
	require.False(t, newClient("").IsConfigured())
	require.False(t, newClient("   \t\n").IsConfigured())
	require.True(t, newClient("secret").IsConfigured())

	client := NewClient()
	t.Setenv("PERPLEXITY_SEARCH_API_KEY", "from-env")
	require.NoError(t, client.Configure())
	require.True(t, client.IsConfigured())
	require.Equal(t, "from-env", client.ApiKey.Value)
}

func TestSearchReturnsAPIError(t *testing.T) {
	for _, status := range []int{http.StatusBadRequest, http.StatusUnauthorized, http.StatusTooManyRequests, http.StatusInternalServerError} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			withServer(t, func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(status)
				fmt.Fprintf(w, "private-%d Bearer fake-key private query", status)
			})

			_, err := newClient("fake-key").Search("private query")
			require.ErrorContains(t, err, fmt.Sprintf("status %d", status))
			require.NotContains(t, err.Error(), "fake-key")
			require.NotContains(t, err.Error(), "private query")
			require.NotContains(t, err.Error(), fmt.Sprintf("private-%d", status))
		})
	}
}

var redirectCodes = []int{http.StatusFound, http.StatusTemporaryRedirect, http.StatusPermanentRedirect}

func TestSearchRejectsRedirects(t *testing.T) {
	for _, key := range []string{"", "secret"} {
		for _, code := range redirectCodes {
			t.Run(fmt.Sprintf("cross-host/key=%t/%d", key != "", code), func(t *testing.T) {
				var hits atomic.Int32
				other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
					hits.Add(1)
					_, _ = w.Write([]byte(`{"results":[]}`))
				}))
				t.Cleanup(other.Close)
				withServer(t, func(w http.ResponseWriter, r *http.Request) {
					http.Redirect(w, r, other.URL+"/steal?token=private-token", code)
				})

				_, err := newClient(key).Search("private query")
				require.ErrorIs(t, err, searchutil.ErrRedirectRejected)
				require.NotContains(t, err.Error(), "private-token")
				require.Zero(t, hits.Load(), "redirect destination must not be contacted")
			})
		}
	}

	for _, code := range redirectCodes {
		t.Run(fmt.Sprintf("same-host/%d", code), func(t *testing.T) {
			var targetHits atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/search" {
					targetHits.Add(1)
					_, _ = w.Write([]byte(`{"results":[]}`))
					return
				}
				_, _ = io.Copy(io.Discard, r.Body)
				http.Redirect(w, r, "/redirected", code)
			}))
			t.Cleanup(server.Close)
			useURL(t, server.URL)

			_, err := newClient("secret").Search("private query")
			require.ErrorIs(t, err, searchutil.ErrRedirectRejected)
			require.Zero(t, targetHits.Load(), "same-host redirect target must not be contacted")
		})
	}
}

func TestSearchRejectsHTTPSToHTTPDowngrade(t *testing.T) {
	for _, code := range redirectCodes {
		t.Run(fmt.Sprint(code), func(t *testing.T) {
			var hits atomic.Int32
			plain := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
				hits.Add(1)
			}))
			t.Cleanup(plain.Close)
			tlsServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = io.Copy(io.Discard, r.Body)
				http.Redirect(w, r, plain.URL+"/search", code)
			}))
			t.Cleanup(tlsServer.Close)
			useURL(t, tlsServer.URL)
			oldClient := httpClient
			httpClient = searchutil.NewHTTPClient(tlsServer.Client().Transport)
			t.Cleanup(func() { httpClient = oldClient })

			_, err := newClient("secret").Search("private query")
			require.ErrorIs(t, err, searchutil.ErrRedirectRejected)
			require.NotContains(t, err.Error(), "private-token")
			require.Zero(t, hits.Load())
		})
	}
}

func paddedJSON(size int) string {
	const doc = `{"results":[{"title":"t","url":"https://example.com","snippet":"s"}]}`
	return doc + strings.Repeat(" ", size-len(doc))
}

func TestSearchResponseSizeBoundary(t *testing.T) {
	cases := []struct {
		name    string
		body    string
		tooBig  bool
		wantErr bool
	}{
		{"at limit", paddedJSON(searchutil.MaxResponseBytes), false, false},
		{"one byte over", paddedJSON(searchutil.MaxResponseBytes + 1), true, true},
		{"valid prefix then excess bytes", paddedJSON(searchutil.MaxResponseBytes) + "x", true, true},
		{"valid JSON then trailing data", `{"results":[]}garbage`, false, true},
		{"malformed JSON", `not-json`, false, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			withServer(t, func(w http.ResponseWriter, _ *http.Request) {
				_, _ = io.WriteString(w, tc.body)
			})
			got, err := newClient("secret").Search("q")
			if !tc.wantErr {
				require.NoError(t, err)
				require.Contains(t, got, "https://example.com")
				return
			}
			require.Error(t, err)
			if tc.tooBig {
				require.ErrorIs(t, err, searchutil.ErrResponseTooLarge)
			} else {
				require.NotErrorIs(t, err, searchutil.ErrResponseTooLarge)
			}
		})
	}
}

func TestMarkdownLimitsResultsAndFields(t *testing.T) {
	var result searchResponse
	var body strings.Builder
	body.WriteString(`{"results":[{"url":" "}`)
	var want []string
	for i := range 11 {
		prefix := fmt.Sprintf("https://example.com/%d/", i)
		title, link, snippet := strings.Repeat("T", 300), prefix+strings.Repeat("u", 2048-len(prefix)), strings.Repeat("s", 1000)
		fmt.Fprintf(&body, `,{"title":"%sx","url":"%sx","snippet":"%sx"}`, title, link, snippet)
		if i < 10 {
			want = append(want, "## "+title+"…\n"+link+"…\n\n"+snippet+"…")
		}
	}
	body.WriteString("]}")
	require.NoError(t, json.Unmarshal([]byte(body.String()), &result))
	require.Equal(t, strings.Join(want, "\n\n---\n\n"), result.markdown())
}

func TestSearchInvalidURL(t *testing.T) {
	useURL(t, "://bad")
	got, err := newClient("key").Search("q")
	require.ErrorContains(t, err, "failed to create request")
	require.Empty(t, got)
}

func TestSearchUsesURLWhenTitleIsEmpty(t *testing.T) {
	withServer(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"results":[
			{"url":"    https://example.com/missing  ","snippet":"one"},
			{"title":" \u001b\n ","url":"https://example.com/\u001bblank","snippet":"two"},
			{"title":"","url":"\u001b","snippet":"dropped"}
		]}`)
	})

	got, err := newClient("secret").Search("q")
	require.NoError(t, err)
	require.Equal(t, "## https://example.com/missing\nhttps://example.com/missing\n\none"+
		"\n\n---\n\n"+
		"## https://example.com/ blank\nhttps://example.com/ blank\n\ntwo", got)
}

func TestSearchResultsArePrintable(t *testing.T) {
	withServer(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"results":[{"title":"a\u001b]0;x\u0007\nb","url":"https://example.com/\u001b","snippet":"s\u001b[2J"}]}`)
	})

	got, err := newClient("secret").Search("q")
	require.NoError(t, err)
	require.Equal(t, "## a ]0;x  b\nhttps://example.com/\n\ns [2J", got)
}

func TestSearchReturnsNoResultsMessage(t *testing.T) {
	for name, body := range map[string]string{
		"empty":   `{"id":"x","results":[]}`,
		"missing": `{"id":"x"}`,
		"blank":   `{"id":"x","results":[{"title":"Blank URL","url":"\u001b\n ","snippet":"dropped"}]}`,
	} {
		t.Run(name, func(t *testing.T) {
			withServer(t, func(w http.ResponseWriter, _ *http.Request) {
				_, _ = w.Write([]byte(body))
			})

			got, err := newClient("secret").Search("no matches")
			require.NoError(t, err)
			require.Equal(t, "No search results.", got)
		})
	}
}

func TestSearchRejectsNull(t *testing.T) {
	withServer(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, "null") })
	got, err := newClient("key").Search("query")
	require.ErrorContains(t, err, "null")
	require.Empty(t, got)
}
