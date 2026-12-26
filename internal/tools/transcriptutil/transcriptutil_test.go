package transcriptutil

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type segment struct {
	start, end float64
	text       string
}

func TestVTT(t *testing.T) {
	segments := []segment{{1.36, 3.04, "We're no\nstrangers  to love"}, {3662, 3664.0004, "You know"}}
	vtt := VTT(segments, func(s segment) (float64, float64, string) { return s.start, s.end, s.text })
	require.Equal(t, "WEBVTT\n\n00:00:01.360 --> 00:00:03.040\nWe're no strangers to love\n\n01:01:02.000 --> 01:01:04.000\nYou know\n", vtt)
}

func fetch(t *testing.T, handler http.HandlerFunc) (status int, errorBody []byte, target map[string]string, err error) {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	req, err := http.NewRequest(http.MethodGet, server.URL, nil)
	require.NoError(t, err)
	status, errorBody, err = Fetch("Name", NewHTTPClient(time.Second), req, &target)
	return
}

func TestFetchDecodesAnOKResponse(t *testing.T) {
	status, errorBody, target, err := fetch(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"a":"b"}`))
	})
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, status)
	require.Nil(t, errorBody)
	require.Equal(t, map[string]string{"a": "b"}, target)
}

func TestFetchReturnsABoundedErrorBody(t *testing.T) {
	status, errorBody, _, err := fetch(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte(strings.Repeat("e", MaxErrorBodyBytes+1)))
	})
	require.NoError(t, err)
	require.Equal(t, http.StatusBadGateway, status)
	require.Len(t, errorBody, MaxErrorBodyBytes)
}

func TestFetchDoesNotFollowARedirect(t *testing.T) {
	other := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Error("the request went to another host")
	}))
	t.Cleanup(other.Close)
	status, _, _, err := fetch(t, func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, other.URL, http.StatusFound)
	})
	require.NoError(t, err)
	require.Equal(t, http.StatusFound, status)
}

func TestFetchRejectsAResponseAboveTheSizeLimit(t *testing.T) {
	_, _, _, err := fetch(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(strings.Repeat(" ", MaxResponseBytes+1)))
	})
	require.ErrorIs(t, err, ErrResponseTooLarge)
	require.EqualError(t, err, "Name: response body exceeds 16777216 bytes")
}

func TestFetchNamesTheSourceInADecodeError(t *testing.T) {
	_, _, _, err := fetch(t, func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`not json`))
	})
	require.ErrorContains(t, err, "Name: ")
}

func TestNewHTTPClientKeepsTheTimeout(t *testing.T) {
	require.Equal(t, 90*time.Second, NewHTTPClient(90*time.Second).Timeout)
}
