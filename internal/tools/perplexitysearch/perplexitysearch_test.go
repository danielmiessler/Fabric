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

	"github.com/stretchr/testify/require"
)

type captured struct {
	method, path, rawQuery, auth, contentType, integration string
	body                                                   []byte
}

// withServer points baseURL at a test server. The handler records the request
// and writes the response; assertions run in the test goroutine.
func withServer(t *testing.T, respond func(w http.ResponseWriter, r *http.Request)) <-chan captured {
	t.Helper()
	reqs := make(chan captured, 4)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		reqs <- captured{
			method:      r.Method,
			path:        r.URL.Path,
			rawQuery:    r.URL.RawQuery,
			auth:        r.Header.Get("Authorization"),
			contentType: r.Header.Get("Content-Type"),
			integration: r.Header.Get("X-Pplx-Integration"),
			body:        body,
		}
		respond(w, r)
	}))
	useURL(t, server.URL)
	t.Cleanup(server.Close)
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
	reqs := withServer(t, func(w http.ResponseWriter, _ *http.Request) {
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

	var body searchRequest
	require.NoError(t, json.Unmarshal(r.body, &body))
	require.Equal(t, "golang generics", body.Query)
	require.Equal(t, 10, body.MaxResults)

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
	reqs := withServer(t, func(w http.ResponseWriter, _ *http.Request) {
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
				_, _ = w.Write([]byte(`{"error":{"message":"Invalid API key"}}`))
			})

			_, err := newClient("bad").Search("anything")
			require.ErrorContains(t, err, fmt.Sprintf("status %d", status))
			require.ErrorContains(t, err, "Invalid API key")
		})
	}
}

func TestSearchRejectsRedirects(t *testing.T) {
	for _, key := range []string{"", "secret"} {
		for _, code := range []int{http.StatusFound, http.StatusTemporaryRedirect, http.StatusPermanentRedirect} {
			t.Run(fmt.Sprintf("cross-host/key=%t/%d", key != "", code), func(t *testing.T) {
				var hits atomic.Int32
				var leakedAuth, leakedBody atomic.Value
				other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					hits.Add(1)
					body, _ := io.ReadAll(r.Body)
					leakedAuth.Store(r.Header.Get("Authorization"))
					leakedBody.Store(string(body))
					_, _ = w.Write([]byte(`{"results":[]}`))
				}))
				t.Cleanup(other.Close)
				withServer(t, func(w http.ResponseWriter, r *http.Request) {
					http.Redirect(w, r, other.URL+"/steal", code)
				})

				_, err := newClient(key).Search("private query")
				require.ErrorIs(t, err, errRedirectRejected)
				require.Zero(t, hits.Load(), "redirect destination must not be contacted")
				require.Nil(t, leakedAuth.Load(), "Authorization header must not reach redirect target")
				require.Nil(t, leakedBody.Load(), "POST body must not reach redirect target")
			})
		}
	}

	for _, code := range []int{http.StatusFound, http.StatusTemporaryRedirect, http.StatusPermanentRedirect} {
		t.Run(fmt.Sprintf("same-host/%d", code), func(t *testing.T) {
			var targetHits atomic.Int32
			var leakedAuth, leakedBody atomic.Value
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/search" {
					targetHits.Add(1)
					body, _ := io.ReadAll(r.Body)
					leakedAuth.Store(r.Header.Get("Authorization"))
					leakedBody.Store(string(body))
					_, _ = w.Write([]byte(`{"results":[]}`))
					return
				}
				_, _ = io.Copy(io.Discard, r.Body)
				http.Redirect(w, r, "/redirected", code)
			}))
			t.Cleanup(server.Close)
			useURL(t, server.URL)

			_, err := newClient("secret").Search("private query")
			require.ErrorIs(t, err, errRedirectRejected)
			require.Zero(t, targetHits.Load(), "same-host redirect target must not be contacted")
			require.Nil(t, leakedAuth.Load())
			require.Nil(t, leakedBody.Load())
		})
	}
}

func TestSearchRejectsHTTPSToHTTPDowngrade(t *testing.T) {
	for _, code := range []int{http.StatusFound, http.StatusTemporaryRedirect, http.StatusPermanentRedirect} {
		t.Run(fmt.Sprint(code), func(t *testing.T) {
			var hits atomic.Int32
			var leakedAuth, leakedBody atomic.Value
			plain := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				hits.Add(1)
				body, _ := io.ReadAll(r.Body)
				leakedAuth.Store(r.Header.Get("Authorization"))
				leakedBody.Store(string(body))
			}))
			t.Cleanup(plain.Close)
			tlsServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = io.Copy(io.Discard, r.Body)
				http.Redirect(w, r, plain.URL+"/search", code)
			}))
			t.Cleanup(tlsServer.Close)
			useURL(t, tlsServer.URL)
			oldClient := httpClient
			httpClient = newHTTPClient(tlsServer.Client().Transport)
			t.Cleanup(func() { httpClient = oldClient })

			_, err := newClient("secret").Search("private query")
			require.ErrorIs(t, err, errRedirectRejected)
			require.Zero(t, hits.Load())
			require.Nil(t, leakedAuth.Load())
			require.Nil(t, leakedBody.Load())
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
		{"at limit", paddedJSON(maxResponseBytes), false, false},
		{"one byte over", paddedJSON(maxResponseBytes + 1), true, true},
		{"valid prefix then excess bytes", paddedJSON(maxResponseBytes) + "x", true, true},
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
				require.ErrorIs(t, err, errResponseTooLarge)
			} else {
				require.NotErrorIs(t, err, errResponseTooLarge)
			}
		})
	}
}

func TestSearchErrorDiagnosticIsBounded(t *testing.T) {
	for _, size := range []int{maxErrorBodyBytes, maxErrorBodyBytes + 1, 10 * maxResponseBytes} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			withServer(t, func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusBadGateway)
				_, _ = io.WriteString(w, strings.Repeat("e", size))
			})
			_, err := newClient("secret").Search("q")
			require.ErrorContains(t, err, "status 502")
			msg := err.Error()
			require.Less(t, len(msg), maxErrorBodyBytes+200)
			require.Equal(t, size > maxErrorBodyBytes, strings.Contains(msg, "(truncated)"))
		})
	}
}

func TestSearchErrorDiagnosticIsPrintable(t *testing.T) {
	withServer(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte("bad\x1b[31m\nrequest\xff"))
	})
	_, err := newClient("secret").Search("q")
	require.ErrorContains(t, err, "status 400")
	require.NotContains(t, err.Error(), "\x1b")
	require.NotContains(t, err.Error(), "\n")
}

func TestSearchPreservesBodyReadFailures(t *testing.T) {
	for _, status := range []int{http.StatusOK, http.StatusInternalServerError} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			withServer(t, func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Content-Length", "1000")
				w.WriteHeader(status)
				_, _ = w.Write([]byte(`{"results":`))
				conn, _, err := http.NewResponseController(w).Hijack()
				if err == nil {
					_ = conn.Close()
				}
			})
			_, err := newClient("secret").Search("q")
			require.ErrorContains(t, err, "reading response body")
			require.NotErrorIs(t, err, errResponseTooLarge)
			if status != http.StatusOK {
				require.ErrorContains(t, err, "status 500")
			}
		})
	}
}

func TestSearchLimitsResultsAndFields(t *testing.T) {
	var sb strings.Builder
	sb.WriteString(`{"results":[`)
	for i := range maxResults + 1 {
		if i > 0 {
			sb.WriteString(",")
		}
		urlSuffix := strings.Repeat("u", urlMaxChars+1)
		fmt.Fprintf(&sb, `{"title":%q,"url":"https://example.com/%d/%s","snippet":%q}`,
			strings.Repeat("T", titleMaxChars+1), i, urlSuffix, strings.Repeat("s", snippetMaxChars+1))
	}
	sb.WriteString(`]}`)
	withServer(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, sb.String())
	})

	got, err := newClient("secret").Search("q")
	require.NoError(t, err)
	require.Equal(t, maxResults, strings.Count(got, "## "))
	require.NotContains(t, got, strings.Repeat("T", titleMaxChars+1))
	require.NotContains(t, got, strings.Repeat("u", urlMaxChars+1))
	require.NotContains(t, got, strings.Repeat("s", snippetMaxChars+1))
}

func TestTruncate(t *testing.T) {
	cases := []struct {
		name string
		in   string
		max  int
		want string
	}{
		{"empty", "", 3, ""},
		{"under the limit", "ab", 3, "ab"},
		{"at the limit", "abc", 3, "abc"},
		{"one over", "abcd", 3, "abc…"},
		{"multi-byte at the limit", "日本語", 3, "日本語"},
		{"multi-byte one over", "日本語版", 3, "日本語…"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, truncate(tc.in, tc.max))
		})
	}
}

func TestSearchUsesURLWhenTitleIsEmpty(t *testing.T) {
	withServer(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"results":[
			{"url":"https://example.com/missing","snippet":"one"},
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
	require.Equal(t, "## a ]0;x  b\nhttps://example.com/ \n\ns [2J", got)
}

func TestSearchReturnsNoResultsMessage(t *testing.T) {
	for _, body := range []string{
		`{"id":"x","results":[]}`,
		`{"id":"x"}`,
		`{"id":"x","results":[{"title":"Blank URL","url":"\u001b\n ","snippet":"dropped"}]}`,
	} {
		withServer(t, func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(body))
		})

		got, err := newClient("secret").Search("no matches")
		require.NoError(t, err)
		require.Equal(t, "No search results.", got)
	}
}
