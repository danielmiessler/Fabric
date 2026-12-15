package tinyfish

import (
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
	method, path, query, apiKey, clientName string
}

// withServer points the search URL at a test server. The handler only records
// the request and writes the response; assertions run in the test goroutine.
func withServer(t *testing.T, respond func(w http.ResponseWriter, r *http.Request)) <-chan captured {
	t.Helper()
	reqs := make(chan captured, 4)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reqs <- captured{r.Method, r.URL.Path, r.URL.Query().Get("query"), r.Header.Get("X-API-Key"), r.Header.Get("X-TF-Client-Name")}
		respond(w, r)
	}))
	useURL(t, server.URL+"/")
	t.Cleanup(server.Close)
	return reqs
}

func useURL(t *testing.T, u string) {
	old := searchURL
	searchURL = u
	t.Cleanup(func() { searchURL = old })
}

func newClient(key string) *Client {
	c := NewClient()
	c.ApiKey.Value = key
	return c
}

func TestSearchSendsKeyAndFormatsResults(t *testing.T) {
	reqs := withServer(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"query":"golang generics","results":[
			{"position":1,"site_name":"go.dev","title":"Tutorial: Getting started with generics","url":"https://go.dev/doc/tutorial/generics","snippet":"This tutorial introduces the basics of generics in Go."},
			{"position":2,"site_name":"example.com","title":"No URL","snippet":"dropped"},
			{"position":3,"site_name":"gobyexample.com","title":"Go by Example: Generics","url":"https://gobyexample.com/generics","snippet":"Starting with version 1.18, Go has added support for generics.","date":"2024-02-01"}
		],"total_results":3,"page":0}`))
	})

	got, err := newClient("secret").Search("golang generics")
	require.NoError(t, err)
	r := <-reqs
	require.Equal(t, http.MethodGet, r.method)
	require.Equal(t, "/", r.path)
	require.Equal(t, "golang generics", r.query)
	require.Equal(t, "secret", r.apiKey)
	require.Equal(t, "fabric", r.clientName)

	require.Equal(t, "## Tutorial: Getting started with generics\nhttps://go.dev/doc/tutorial/generics\n\nThis tutorial introduces the basics of generics in Go."+
		"\n\n"+
		"## Go by Example: Generics\nhttps://gobyexample.com/generics\n\nStarting with version 1.18, Go has added support for generics.", got)
}

func TestSearchKeepsKeyOutOfURL(t *testing.T) {
	var rawQuery atomic.Value
	withServer(t, func(w http.ResponseWriter, r *http.Request) {
		rawQuery.Store(r.URL.RawQuery)
		_, _ = w.Write([]byte(`{"results":[]}`))
	})

	_, err := newClient(" secret ").Search("a&b=c")
	require.NoError(t, err)
	require.Equal(t, "query=a%26b%3Dc", rawQuery.Load())
}

func TestNewClientApiKeySetting(t *testing.T) {
	client := NewClient()
	require.Equal(t, "TINYFISH_API_KEY", client.ApiKey.EnvVariable)
	require.False(t, client.ApiKey.Required)
}

func TestIsConfiguredRequiresApiKey(t *testing.T) {
	require.False(t, newClient("").IsConfigured())
	require.False(t, newClient("   ").IsConfigured())
	require.True(t, newClient("secret").IsConfigured())
}

func TestSearchReturnsAPIError(t *testing.T) {
	withServer(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":"Invalid API key"}`))
	})

	_, err := newClient("bad").Search("anything")
	require.ErrorContains(t, err, "status 401")
	require.ErrorContains(t, err, "Invalid API key")
}

func TestSearchRejectsRedirects(t *testing.T) {
	for _, code := range []int{http.StatusFound, http.StatusTemporaryRedirect, http.StatusPermanentRedirect} {
		t.Run(fmt.Sprint(code), func(t *testing.T) {
			var hits atomic.Int32
			other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				hits.Add(1)
				_, _ = w.Write([]byte(`{"results":[]}`))
			}))
			t.Cleanup(other.Close)
			withServer(t, func(w http.ResponseWriter, r *http.Request) {
				http.Redirect(w, r, other.URL+"/steal", code)
			})

			_, err := newClient("secret").Search("private query")
			require.ErrorIs(t, err, errRedirectRejected)
			require.Zero(t, hits.Load(), "redirect destination must not be contacted")
		})
	}
}

func TestSearchRejectsHTTPSToHTTPDowngrade(t *testing.T) {
	var hits atomic.Int32
	plain := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits.Add(1)
	}))
	t.Cleanup(plain.Close)
	tlsServer := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, plain.URL+"/", http.StatusPermanentRedirect)
	}))
	t.Cleanup(tlsServer.Close)
	useURL(t, tlsServer.URL+"/")
	oldClient := httpClient
	httpClient = newHTTPClient(tlsServer.Client().Transport)
	t.Cleanup(func() { httpClient = oldClient })

	_, err := newClient("secret").Search("private query")
	require.ErrorIs(t, err, errRedirectRejected)
	require.Zero(t, hits.Load())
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
		fmt.Fprintf(&sb, `{"title":%q,"url":"https://example.com/%d","snippet":%q}`,
			strings.Repeat("T", titleMaxChars+1), i, strings.Repeat("s", snippetMaxChars+1))
	}
	sb.WriteString(`]}`)
	withServer(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, sb.String())
	})

	got, err := newClient("secret").Search("q")
	require.NoError(t, err)
	require.Equal(t, maxResults, strings.Count(got, "## "))
	require.NotContains(t, got, strings.Repeat("T", titleMaxChars+1))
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
	require.Equal(t, "## https://example.com/missing\nhttps://example.com/missing\n\none\n\n"+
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
