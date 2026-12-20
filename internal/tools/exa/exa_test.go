package exa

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
	method, path, apiKey, contentType, integration string
	body                                           map[string]any
}

// withServer points the search URL at a test server. The handler only records
// the request and writes the response; assertions run in the test goroutine.
func withServer(t *testing.T, respond func(w http.ResponseWriter, r *http.Request)) <-chan captured {
	t.Helper()
	reqs := make(chan captured, 4)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		reqs <- captured{r.Method, r.URL.Path, r.Header.Get("x-api-key"), r.Header.Get("Content-Type"), r.Header.Get("x-exa-integration"), body}
		respond(w, r)
	}))
	useURL(t, server.URL+"/search")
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

// liveResponse is a response from https://api.exa.ai/search for "golang generics tutorial",
// cut to two results.
const liveResponse = `{"requestId": "563af2bdb1472cbf6fed9659ec10f0eb", "resolvedSearchType": "", "results": [` +
	`{"id": "https://gobyexample.com/generics", "title": "Go by Example: Generics", "url": "https://gobyexample.com/generics", "highlights": ["` + "```" + `\n\n...\n\nfunc (lst *List[T]) Push(v\n\n...\n\nif lst.tail == nil {\n        lst.head = &element[T]{val: v}\n\n...\n\nlst.tail.next = &element[T]{val: v}\n        lst.tail = lst.tail.next\n\n...\n\n}\n` + "```" + `\n\nAllElements returns all the List elements as a slice.\n\n...\n\n` + "```" + `"]}, ` +
	`{"id": "https://golangtutorial.com/golang-type-parameters/", "title": "Go Type Parameters: Syntax and Constraints", "url": "https://golangtutorial.com/golang-type-parameters/", "publishedDate": "2026-08-13T22:08:28.000Z", "author": "Paul A'kint", "highlights": ["You can only do an operation if every type the constraint permits supports it.\n\n...\n\nThat is maximum flexibility for the caller and ... With ` + "`any`" + `, the only things you can do to a ` + "`T`" + ` value are store it, copy it, pass it, and put it in a slice or map."], "image": "https://golangtutorial.com/og.jpg"}], ` +
	`"searchTime": 428.9, "costDollars": {"total": 0.007, "search": {"neural": 0.007}}}`

func TestSearchSendsKeyAndFormatsResults(t *testing.T) {
	reqs := withServer(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, liveResponse)
	})

	got, err := newClient(" secret ").Search("golang generics tutorial")
	require.NoError(t, err)
	r := <-reqs
	require.Equal(t, http.MethodPost, r.method)
	require.Equal(t, "/search", r.path)
	require.Equal(t, "secret", r.apiKey)
	require.Equal(t, "application/json", r.contentType)
	require.Equal(t, "fabric", r.integration)
	require.Equal(t, map[string]any{
		"query":    "golang generics tutorial",
		"type":     "auto",
		"contents": map[string]any{"highlights": true},
	}, r.body)

	require.Equal(t, "## Go by Example: Generics\nhttps://gobyexample.com/generics\n\n"+
		"```\n\n...\n\nfunc (lst *List[T]) Push(v\n\n...\n\nif lst.tail == nil {\n        lst.head = &element[T]{val: v}\n\n...\n\n"+
		"lst.tail.next = &element[T]{val: v}\n        lst.tail = lst.tail.next\n\n...\n\n}\n```\n\n"+
		"AllElements returns all the List elements as a slice.\n\n...\n\n```"+
		"\n\n---\n\n"+
		"## Go Type Parameters: Syntax and Constraints\nhttps://golangtutorial.com/golang-type-parameters/\n\n"+
		"You can only do an operation if every type the constraint permits supports it.\n\n...\n\n"+
		"That is maximum flexibility for the caller and ... With `any`, the only things you can do to a `T` value are store it, copy it, pass it, and put it in a slice or map.", got)
}

func TestSearchJoinsHighlightsAndKeepsResultsWithout(t *testing.T) {
	withServer(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"results":[
			{"title":"Two","url":"https://example.com/two","highlights":["first","second"]},
			{"title":"None","url":"https://example.com/none"}
		]}`)
	})

	got, err := newClient("secret").Search("q")
	require.NoError(t, err)
	require.Equal(t, "## Two\nhttps://example.com/two\n\nfirst\n\nsecond"+
		"\n\n---\n\n"+
		"## None\nhttps://example.com/none", got)
}

func TestSearchReturnsEmptyWithoutResults(t *testing.T) {
	withServer(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"results":[]}`)
	})

	got, err := newClient("secret").Search("q")
	require.NoError(t, err)
	require.Empty(t, got)
}

func TestNewClientApiKeySetting(t *testing.T) {
	client := NewClient()
	require.Equal(t, "EXA_API_KEY", client.ApiKey.EnvVariable)
	require.False(t, client.ApiKey.Required)
}

func TestIsConfiguredRequiresApiKey(t *testing.T) {
	require.False(t, newClient("").IsConfigured())
	require.False(t, newClient("   ").IsConfigured())
	require.True(t, newClient("secret").IsConfigured())
}

func TestSearchReturnsAPIError(t *testing.T) {
	// The body https://api.exa.ai/search returns for a key it does not accept.
	withServer(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = io.WriteString(w, `{"requestId":"555b8944f7532a5b243b75af6c6cc872","error":"Invalid API key. Provide a valid key using 'Authorization: Bearer <key>' or 'x-api-key: <key>'. Create a key at https://dashboard.exa.ai/api-keys","tag":"INVALID_API_KEY"}`)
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
	useURL(t, tlsServer.URL+"/search")
	oldClient := httpClient
	httpClient = newHTTPClient(tlsServer.Client().Transport)
	t.Cleanup(func() { httpClient = oldClient })

	_, err := newClient("secret").Search("private query")
	require.ErrorIs(t, err, errRedirectRejected)
	require.Zero(t, hits.Load())
}

func paddedJSON(size int) string {
	const doc = `{"results":[{"title":"t","url":"https://example.com","highlights":["h"]}]}`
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
		fmt.Fprintf(&sb, `{"title":%q,"url":"https://example.com/%d","highlights":[%q]}`,
			strings.Repeat("T", titleMaxChars+1), i, strings.Repeat("s", highlightsMaxChars+1))
	}
	sb.WriteString(`]}`)
	withServer(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, sb.String())
	})

	got, err := newClient("secret").Search("q")
	require.NoError(t, err)
	require.Equal(t, maxResults, strings.Count(got, "## "))
	require.NotContains(t, got, strings.Repeat("T", titleMaxChars+1))
	require.NotContains(t, got, strings.Repeat("s", highlightsMaxChars+1))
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
			{"url":"https://example.com/missing","highlights":["one"]},
			{"title":" \u001b\n ","url":"https://example.com/\u001bblank","highlights":["two"]},
			{"title":"","url":"\u001b","highlights":["dropped"]}
		]}`)
	})

	got, err := newClient("secret").Search("q")
	require.NoError(t, err)
	require.Equal(t, "## https://example.com/missing\nhttps://example.com/missing\n\none\n\n---\n\n"+
		"## https://example.com/ blank\nhttps://example.com/ blank\n\ntwo", got)
}

func TestSearchResultsArePrintable(t *testing.T) {
	withServer(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, `{"results":[{"title":"a\u001b]0;x\u0007\nb","url":"https://example.com/\u001b","highlights":["line\u001b[2J\n\tindented\r"]}]}`)
	})

	got, err := newClient("secret").Search("q")
	require.NoError(t, err)
	require.Equal(t, "## a ]0;x  b\nhttps://example.com/\n\nline [2J\n\tindented", got)
}
