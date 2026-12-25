package jina

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestScrapeQuestionSendsWholeQuestion(t *testing.T) {
	tests := []struct {
		question string
		want     string
	}{
		{"what is fabric", "/what%20is%20fabric"},
		{"is C# faster than Java?", "/is%20C%23%20faster%20than%20Java%3F"},
		{"AT&T or T-Mobile? which is cheaper", "/AT&T%20or%20T-Mobile%3F%20which%20is%20cheaper"},
		{"what does 100% uptime mean", "/what%20does%20100%25%20uptime%20mean"},
		{"TCP/IP or UDP", "/TCP%2FIP%20or%20UDP"},
	}

	for _, tt := range tests {
		t.Run(tt.question, func(t *testing.T) {
			var host, target string
			saved := http.DefaultTransport
			t.Cleanup(func() { http.DefaultTransport = saved })
			http.DefaultTransport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
				host, target = r.URL.Host, r.URL.RequestURI()
				return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader("answer")), Request: r}, nil
			})

			got, err := NewClient().ScrapeQuestion(tt.question)
			require.NoError(t, err)
			require.Equal(t, "answer", got)
			require.Equal(t, "s.jina.ai", host)
			require.Equal(t, tt.want, target)
		})
	}
}
