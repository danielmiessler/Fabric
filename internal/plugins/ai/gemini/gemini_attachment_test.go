package gemini

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/danielmiessler/fabric/internal/chat"
	"github.com/danielmiessler/fabric/internal/domain"
	"github.com/stretchr/testify/require"
)

// The files of --attachment must be in the request that goes to Gemini.
func TestAttachmentsAreInTheRequest(t *testing.T) {
	const (
		png = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII="
		pdf = "JVBERi0xLjQKJSVFT0YK"
	)
	msgs := []*chat.ChatCompletionMessage{{
		Role: chat.ChatMessageRoleUser,
		MultiContent: []chat.ChatMessagePart{
			{Type: chat.ChatMessagePartTypeText, Text: "What is in these files?"},
			{Type: chat.ChatMessagePartTypeImageURL, ImageURL: &chat.ChatMessageImageURL{URL: "data:image/png;base64," + png}},
			{Type: chat.ChatMessagePartTypeImageURL, ImageURL: &chat.ChatMessageImageURL{URL: "data:application/pdf;base64," + pdf}},
		},
	}}

	const answer = `{"candidates":[{"content":{"parts":[{"text":"ok"}]},"finishReason":"STOP"}]}`
	var request struct {
		Contents []struct {
			Parts json.RawMessage `json:"parts"`
		} `json:"contents"`
	}
	client := newGeminiTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Error(err)
		}
		if r.URL.Query().Get("alt") == "sse" {
			w.Header().Set("Content-Type", "text/event-stream")
			_, _ = fmt.Fprintf(w, "data: %s\n\n", answer)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, answer)
	})
	opts := &domain.ChatOptions{Model: "gemini-3.8-flash"}

	calls := map[string]func() error{
		"Send": func() error {
			_, err := client.Send(context.Background(), msgs, opts)
			return err
		},
		"SendStream": func() error {
			return client.SendStream(context.Background(), msgs, opts, make(chan domain.StreamUpdate, 16))
		},
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			request.Contents = nil
			require.NoError(t, call())
			require.Len(t, request.Contents, 1)
			require.JSONEq(t, `[
				{"text": "What is in these files?"},
				{"inlineData": {"mimeType": "image/png", "data": "`+png+`"}},
				{"inlineData": {"mimeType": "application/pdf", "data": "`+pdf+`"}}
			]`, string(request.Contents[0].Parts))
		})
	}
}

// An attachment that Fabric cannot read stops the command before it sends a request.
func TestUnreadableAttachmentStopsTheRequest(t *testing.T) {
	msgs := []*chat.ChatCompletionMessage{{
		Role: chat.ChatMessageRoleUser,
		MultiContent: []chat.ChatMessagePart{
			{Type: chat.ChatMessagePartTypeImageURL, ImageURL: &chat.ChatMessageImageURL{URL: "data:image/png;base64,not base64"}},
		},
	}}
	client := newGeminiTestClient(t, func(http.ResponseWriter, *http.Request) {
		t.Error("the request went to Gemini")
	})
	opts := &domain.ChatOptions{Model: "gemini-3.8-flash"}

	_, err := client.Send(context.Background(), msgs, opts)
	require.Error(t, err)

	channel := make(chan domain.StreamUpdate, 16)
	require.Error(t, client.SendStream(context.Background(), msgs, opts, channel))
	_, open := <-channel
	require.False(t, open)
}
