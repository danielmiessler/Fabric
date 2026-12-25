package openai

import (
	"encoding/json"
	"testing"

	"github.com/danielmiessler/fabric/internal/chat"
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
