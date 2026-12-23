package searchutil

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestSanitize(t *testing.T) {
	require.Equal(t, "a b c", Sanitize("a\xffb\ufffdc"))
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
			require.Equal(t, tc.want, Truncate(tc.in, tc.max))
		})
	}
}

func TestHTTPClientTimeout(t *testing.T) {
	require.Equal(t, 30*time.Second, NewHTTPClient(nil).Timeout)
}

func TestDoOmitsErrorBody(t *testing.T) {
	for _, size := range []int{2048, 2049, 10 * MaxResponseBytes} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusBadGateway)
				_, _ = io.WriteString(w, strings.Repeat("e", size))
			}))
			defer server.Close()
			req, err := http.NewRequest(http.MethodGet, server.URL, nil)
			require.NoError(t, err)
			body, err := Do(server.Client(), req)
			require.EqualError(t, err, "API request failed: status 502")
			require.Empty(t, body)
		})
	}
}

func TestDoRejectsShortBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", "15")
		_, _ = io.WriteString(w, `{"results":[]}`)
	}))
	defer server.Close()
	req, err := http.NewRequest(http.MethodGet, server.URL, nil)
	require.NoError(t, err)
	_, err = Do(server.Client(), req)
	require.ErrorIs(t, err, io.ErrUnexpectedEOF)
}
