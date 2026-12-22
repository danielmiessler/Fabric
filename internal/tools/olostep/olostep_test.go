package olostep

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
	method, path, auth, contentType string
	body                            []byte
}

// withServer points the search URL at a test server. The handler only records
// the request and writes the response; assertions run in the test goroutine.
func withServer(t *testing.T, respond func(w http.ResponseWriter, r *http.Request)) <-chan captured {
	t.Helper()
	reqs := make(chan captured, 4)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		reqs <- captured{r.Method, r.URL.Path, r.Header.Get("Authorization"), r.Header.Get("Content-Type"), body}
		respond(w, r)
	}))
	useURL(t, server.URL+"/v1/searches")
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

func TestSearchSendsRequestAndFormatsResults(t *testing.T) {
	reqs := withServer(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"search_1","object":"search","credits_consumed":17,"result":{"links":[
			{"url":"https://go.dev/doc/tutorial/generics","title":"Tutorial: Getting started with generics","description":"This tutorial introduces generics.","markdown_content":"# Generics\r\n\r\nGenerics let you write code\tthat works with many types."},
			{"title":"No URL","description":"dropped","markdown_content":"dropped"},
			{"url":"https://gobyexample.com/generics","title":"Go by Example: Generics","description":"Go has added support for generics.","markdown_content":null}
		]}}`))
	})

	got, err := newClient(" secret ").Search("golang generics")
	require.NoError(t, err)
	r := <-reqs
	require.Equal(t, http.MethodPost, r.method)
	require.Equal(t, "/v1/searches", r.path)
	require.Equal(t, "Bearer secret", r.auth)
	require.Equal(t, "application/json", r.contentType)

	var sent map[string]any
	require.NoError(t, json.Unmarshal(r.body, &sent))
	require.Equal(t, map[string]any{
		"query": "golang generics",
		"limit": float64(maxResults),
		"scrape_options": map[string]any{
			"formats": []any{"markdown"},
			"timeout": float64(scrapeTimeoutSeconds),
		},
	}, sent)

	require.Equal(t, "## Tutorial: Getting started with generics\nhttps://go.dev/doc/tutorial/generics\n\n# Generics\n\nGenerics let you write code\tthat works with many types."+
		"\n\n---\n\n"+
		"## Go by Example: Generics\nhttps://gobyexample.com/generics\n\nGo has added support for generics.", got)
}

func TestSearchReturnsEmptyStringWithoutResults(t *testing.T) {
	withServer(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"result":{"links":[]}}`))
	})

	got, err := newClient("secret").Search("q")
	require.NoError(t, err)
	require.Empty(t, got)
}

func TestNewClientApiKeySetting(t *testing.T) {
	client := NewClient()
	require.Equal(t, "OLOSTEP_API_KEY", client.ApiKey.EnvVariable)
	require.False(t, client.ApiKey.Required)
}

func TestIsConfiguredRequiresApiKey(t *testing.T) {
	require.False(t, newClient("").IsConfigured())
	require.False(t, newClient("   ").IsConfigured())
	require.True(t, newClient("secret").IsConfigured())
}

func TestSearchReturnsAPIError(t *testing.T) {
	for _, tc := range []struct {
		status int
		body   string
	}{
		{http.StatusUnauthorized, `{"type":"authentication_error","message":"Invalid API key","code":"invalid_api_key"}`},
		{http.StatusPaymentRequired, `{"type":"payment_required","message":"No credits left","code":"credits_exhausted"}`},
	} {
		t.Run(fmt.Sprint(tc.status), func(t *testing.T) {
			withServer(t, func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, tc.body)
			})

			_, err := newClient("bad").Search("anything")
			require.ErrorContains(t, err, fmt.Sprintf("status %d", tc.status))
			require.ErrorContains(t, err, tc.body)
		})
	}
}

func TestSearchRejectsRedirects(t *testing.T) {
	for _, code := range []int{http.StatusFound, http.StatusTemporaryRedirect, http.StatusPermanentRedirect} {
		t.Run(fmt.Sprint(code), func(t *testing.T) {
			var hits atomic.Int32
			other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				hits.Add(1)
				_, _ = w.Write([]byte(`{"result":{"links":[]}}`))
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
	useURL(t, tlsServer.URL+"/v1/searches")
	oldClient := httpClient
	httpClient = newHTTPClient(tlsServer.Client().Transport)
	t.Cleanup(func() { httpClient = oldClient })

	_, err := newClient("secret").Search("private query")
	require.ErrorIs(t, err, errRedirectRejected)
	require.Zero(t, hits.Load())
}

func paddedJSON(size int) string {
	const doc = `{"result":{"links":[{"url":"https://example.com","title":"t","markdown_content":"m"}]}}`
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
		{"valid JSON then trailing data", `{"result":{"links":[]}}garbage`, false, true},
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
	for _, size := range []int{maxErrorBodyBytes, maxErrorBodyBytes + 1, 2 * maxResponseBytes} {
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
				_, _ = w.Write([]byte(`{"result":`))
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
	sb.WriteString(`{"result":{"links":[`)
	for i := range maxResults + 1 {
		if i > 0 {
			sb.WriteString(",")
		}
		fmt.Fprintf(&sb, `{"title":%q,"url":"https://example.com/%d","markdown_content":%q}`,
			strings.Repeat("T", titleMaxChars+1), i, strings.Repeat("m", contentMaxChars+1))
	}
	sb.WriteString(`]}}`)
	withServer(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, sb.String())
	})

	got, err := newClient("secret").Search("q")
	require.NoError(t, err)
	require.Equal(t, maxResults, strings.Count(got, "## "))
	require.NotContains(t, got, strings.Repeat("T", titleMaxChars+1))
	require.NotContains(t, got, strings.Repeat("m", contentMaxChars+1))
	require.Contains(t, got, strings.Repeat("m", contentMaxChars)+"…")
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
		_, _ = io.WriteString(w, `{"result":{"links":[
			{"url":"https://example.com/missing","description":"one"},
			{"title":" \u001b\n ","url":"https://example.com/\u001bblank","description":"two"},
			{"title":"","url":"\u001b","description":"dropped"}
		]}}`)
	})

	got, err := newClient("secret").Search("q")
	require.NoError(t, err)
	require.Equal(t, "## https://example.com/missing\nhttps://example.com/missing\n\none"+
		"\n\n---\n\n"+
		"## https://example.com/ blank\nhttps://example.com/ blank\n\ntwo", got)
}

func TestSearchResultsArePrintable(t *testing.T) {
	withServer(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"result":{"links":[{"title":"a\u001b]0;x\u0007\nb","url":"https://example.com/\u001b","markdown_content":"line one\u001b[2J\nline\u0000two\u0085"}]}}`)
	})

	got, err := newClient("secret").Search("q")
	require.NoError(t, err)
	require.Equal(t, "## a ]0;x  b\nhttps://example.com/\n\nline one [2J\nline two", got)
}
