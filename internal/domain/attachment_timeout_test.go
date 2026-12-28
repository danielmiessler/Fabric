package domain

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// A server that does not answer must not block the attachment forever.
func TestDetectMimeTypeFromURLTimesOut(t *testing.T) {
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		<-release
	}))
	defer server.Close()
	defer close(release)

	old := attachmentTimeout
	attachmentTimeout = 100 * time.Millisecond
	t.Cleanup(func() { attachmentTimeout = old })

	done := make(chan error, 1)
	go func() {
		_, err := detectMimeTypeFromURL(server.URL)
		done <- err
	}()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("no error for a server that does not answer")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("request did not time out")
	}
}
