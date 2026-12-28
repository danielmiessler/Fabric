package domain

import (
	"context"
	"errors"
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
		_, err := detectMimeTypeFromURL(context.Background(), server.URL)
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

// A canceled run must end its attachment request, so the request does not
// keep the TUI busy until the timeout.
func TestNewAttachmentContextStopsWhenCanceled(t *testing.T) {
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		<-release
	}))
	defer server.Close()
	defer close(release)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	time.AfterFunc(100*time.Millisecond, cancel)

	done := make(chan error, 1)
	go func() {
		_, err := NewAttachmentContext(ctx, server.URL+"/file.png")
		done <- err
	}()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Errorf("err = %v, want context.Canceled", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("canceled attachment request did not stop")
	}
}
