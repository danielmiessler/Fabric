package openai

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/danielmiessler/fabric/internal/chat"
	"github.com/danielmiessler/fabric/internal/domain"
	"github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	"github.com/stretchr/testify/require"
)

// TestConvertSkipsImagePartWithNoURL checks that an image part with no
// image_url does not stop the converters with a nil pointer.
func TestConvertSkipsImagePartWithNoURL(t *testing.T) {
	msg := chat.ChatCompletionMessage{
		Role: chat.ChatMessageRoleUser,
		MultiContent: []chat.ChatMessagePart{
			{Type: chat.ChatMessagePartTypeText, Text: "hi"},
			{Type: chat.ChatMessagePartTypeImageURL},
		},
	}
	if got := convertMessageCommon(msg).MultiContent; len(got) != 1 || got[0].Text != "hi" {
		t.Fatalf("MultiContent = %+v, want only the text part", got)
	}
	_ = (&Client{}).convertChatMessage(msg)
	_ = convertMessage(msg)
}

// TestConvertMessageAttachments checks that the Responses API gets a PDF as a
// file, and all other attachments as images.
func TestConvertMessageAttachments(t *testing.T) {
	tests := map[string]struct {
		url  string
		want string
	}{
		"PDF file": {
			url:  "data:application/pdf;base64,JVBERi0=",
			want: `{"type": "input_file", "filename": "attachment.pdf", "file_data": "data:application/pdf;base64,JVBERi0="}`,
		},
		"PDF URL": {
			url:  "https://example.com/paper.PDF?download=1",
			want: `{"type": "input_file", "file_url": "https://example.com/paper.PDF?download=1"}`,
		},
		"image file": {
			url:  "data:image/png;base64,iVBORw0=",
			want: `{"type": "input_image", "detail": "auto", "image_url": "data:image/png;base64,iVBORw0="}`,
		},
		"image URL": {
			url:  "https://example.com/cat.png",
			want: `{"type": "input_image", "detail": "auto", "image_url": "https://example.com/cat.png"}`,
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			item := convertMessage(chat.ChatCompletionMessage{
				Role: chat.ChatMessageRoleUser,
				MultiContent: []chat.ChatMessagePart{
					{Type: chat.ChatMessagePartTypeText, Text: "Summarize"},
					{Type: chat.ChatMessagePartTypeImageURL, ImageURL: &chat.ChatMessageImageURL{URL: tt.url}},
				},
			})
			got, err := json.Marshal(item)
			require.NoError(t, err)
			require.JSONEq(t, `{"role": "user", "content": [{"type": "input_text", "text": "Summarize"}, `+tt.want+`]}`, string(got))
		})
	}
}

// TestSendPDFAttachmentPayload checks the request body that Send and SendStream
// send for a PDF. The Responses API gets an input_file part. Chat Completions
// keeps the image_url part.
func TestSendPDFAttachmentPayload(t *testing.T) {
	const pdf = "data:application/pdf;base64,JVBERi0="
	responsesFile := `{"type": "input_file", "filename": "attachment.pdf", "file_data": "` + pdf + `"}`
	chatImage := `{"type": "image_url", "image_url": {"url": "` + pdf + `"}}`
	const (
		responseJSON = `{"id":"r","object":"response","created_at":0,"status":"completed","model":"m","output":[],"parallel_tool_calls":false,"tool_choice":"auto","tools":[]}`
		chatJSON     = `{"id":"c","object":"chat.completion","created":0,"model":"m","choices":[{"index":0,"finish_reason":"stop","message":{"role":"assistant","content":"ok"}}]}`
		chatChunk    = `{"id":"c","object":"chat.completion.chunk","created":0,"model":"m","choices":[{"index":0,"delta":{"content":"ok"}}]}`
	)
	msgs := []*chat.ChatCompletionMessage{{
		Role: chat.ChatMessageRoleUser,
		MultiContent: []chat.ChatMessagePart{
			{Type: chat.ChatMessagePartTypeImageURL, ImageURL: &chat.ChatMessageImageURL{URL: pdf}},
		},
	}}

	tests := map[string]struct {
		responses, stream bool
		want              string
	}{
		"Responses Send":              {responses: true, want: responsesFile},
		"Responses SendStream":        {responses: true, stream: true, want: responsesFile},
		"Chat Completions Send":       {want: chatImage},
		"Chat Completions SendStream": {stream: true, want: chatImage},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			var body struct {
				Input    []struct{ Content json.RawMessage } `json:"input"`
				Messages []struct{ Content json.RawMessage } `json:"messages"`
			}
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
				switch {
				case tt.stream && tt.responses:
					w.Header().Set("Content-Type", "text/event-stream")
					_, _ = fmt.Fprint(w, sseEvent("response.completed", `{"type":"response.completed","sequence_number":1,"response":`+responseJSON+`}`))
				case tt.stream:
					w.Header().Set("Content-Type", "text/event-stream")
					_, _ = fmt.Fprintf(w, "data: %s\n\ndata: [DONE]\n\n", chatChunk)
				case tt.responses:
					w.Header().Set("Content-Type", "application/json")
					_, _ = fmt.Fprint(w, responseJSON)
				default:
					w.Header().Set("Content-Type", "application/json")
					_, _ = fmt.Fprint(w, chatJSON)
				}
			}))
			defer server.Close()

			sdk := openai.NewClient(option.WithAPIKey("test-key"), option.WithBaseURL(server.URL))
			client := &Client{ApiClient: &sdk, ImplementsResponses: tt.responses}
			opts := &domain.ChatOptions{Model: "gpt-5.6-terra"}
			if tt.stream {
				channel := make(chan domain.StreamUpdate, 16)
				require.NoError(t, client.SendStream(context.Background(), msgs, opts, channel))
			} else {
				_, err := client.Send(context.Background(), msgs, opts)
				require.NoError(t, err)
			}

			content := body.Messages
			if tt.responses {
				content = body.Input
			}
			require.Len(t, content, 1)
			require.JSONEq(t, `[`+tt.want+`]`, string(content[0].Content))
		})
	}
}
