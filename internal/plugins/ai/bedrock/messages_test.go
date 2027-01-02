package bedrock

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"syscall"
	"testing"

	"github.com/danielmiessler/fabric/internal/chat"
	"github.com/danielmiessler/fabric/internal/domain"
	"github.com/danielmiessler/fabric/internal/i18n"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime"
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	pngData = "\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR"
	pdfData = "%PDF-1.7\n"
)

func attachment(data string) chat.ChatMessagePart {
	return chat.ChatMessagePart{
		Type:     chat.ChatMessagePartTypeImageURL,
		ImageURL: &chat.ChatMessageImageURL{URL: "data:application/octet-stream;base64," + base64.StdEncoding.EncodeToString([]byte(data))},
	}
}

func textPart(text string) chat.ChatMessagePart {
	return chat.ChatMessagePart{Type: chat.ChatMessagePartTypeText, Text: text}
}

// An attachment moves the text of the message from Content to the parts, so the
// request must have both.
func TestSend_SendsTextAndAttachments(t *testing.T) {
	var request struct {
		Messages []struct {
			Role    string           `json:"role"`
			Content []map[string]any `json:"content"`
		} `json:"messages"`
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		assert.NoError(t, json.Unmarshal(body, &request))
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"output":{"message":{"role":"assistant","content":[{"text":"a cat"}]}},"stopReason":"end_turn"}`)
	}))
	t.Cleanup(server.Close)

	client := NewClient()
	client.runtimeClient = bedrockruntime.New(bedrockruntime.Options{
		Region:       "us-east-1",
		BaseEndpoint: aws.String(server.URL),
		Credentials:  credentials.NewStaticCredentialsProvider("id", "secret", ""),
	})

	msgs := []*chat.ChatCompletionMessage{{
		Role:         chat.ChatMessageRoleUser,
		MultiContent: []chat.ChatMessagePart{textPart("What is this?"), attachment(pngData)},
	}}
	reply, err := client.Send(t.Context(), msgs, &domain.ChatOptions{Model: "test-model"})
	require.NoError(t, err)
	assert.Equal(t, "a cat", reply)

	require.Len(t, request.Messages, 1)
	assert.Equal(t, []map[string]any{
		{"text": "What is this?"},
		{"image": map[string]any{
			"format": "png",
			"source": map[string]any{"bytes": base64.StdEncoding.EncodeToString([]byte(pngData))},
		}},
	}, request.Messages[0].Content)
}

func TestToMessages_AttachmentFormats(t *testing.T) {
	image := func(format types.ImageFormat, data string) types.ContentBlock {
		return &types.ContentBlockMemberImage{Value: types.ImageBlock{
			Format: format, Source: &types.ImageSourceMemberBytes{Value: []byte(data)},
		}}
	}
	document := func(format types.DocumentFormat, data string) types.ContentBlock {
		return &types.ContentBlockMemberDocument{Value: types.DocumentBlock{
			Name: aws.String("Document 1"), Format: format, Source: &types.DocumentSourceMemberBytes{Value: []byte(data)},
		}}
	}
	tests := []struct {
		name string
		data string
		want types.ContentBlock
	}{
		{"png", pngData, image(types.ImageFormatPng, pngData)},
		{"jpeg", "\xff\xd8\xff\xe0", image(types.ImageFormatJpeg, "\xff\xd8\xff\xe0")},
		{"gif", "GIF89a", image(types.ImageFormatGif, "GIF89a")},
		{"webp", "RIFF\x00\x00\x00\x00WEBPVP8 ", image(types.ImageFormatWebp, "RIFF\x00\x00\x00\x00WEBPVP8 ")},
		{"pdf", pdfData, document(types.DocumentFormatPdf, pdfData)},
		{"html", "<!DOCTYPE html><p>hi", document(types.DocumentFormatHtml, "<!DOCTYPE html><p>hi")},
		{"csv", "a,b\n1,2\n3,4\n", document(types.DocumentFormatCsv, "a,b\n1,2\n3,4\n")},
		{"text", "plain words", document(types.DocumentFormatTxt, "plain words")},
		{"json is text", `{"a": 1}`, document(types.DocumentFormatTxt, `{"a": 1}`)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := NewClient().toMessages(t.Context(), []*chat.ChatCompletionMessage{{
				Role:         chat.ChatMessageRoleUser,
				MultiContent: []chat.ChatMessagePart{textPart("Read it"), attachment(tt.data)},
			}})
			require.NoError(t, err)
			require.Len(t, result, 1)
			assert.Equal(t, []types.ContentBlock{&types.ContentBlockMemberText{Value: "Read it"}, tt.want}, result[0].Content)
		})
	}
}

func TestToMessages_UnsupportedAttachment(t *testing.T) {
	_, err := NewClient().toMessages(t.Context(), []*chat.ChatCompletionMessage{{
		Role:         chat.ChatMessageRoleUser,
		MultiContent: []chat.ChatMessagePart{attachment("PK\x03\x04\x00\x00\x00\x00")},
	}})
	assert.ErrorContains(t, err, "application/zip")
}

// Converse needs a text block beside a document, and a different name for each document.
func TestToMessages_DocumentsWithoutText(t *testing.T) {
	msg := &chat.ChatCompletionMessage{
		Role:         chat.ChatMessageRoleUser,
		MultiContent: []chat.ChatMessagePart{attachment(pdfData)},
	}
	result, err := NewClient().toMessages(t.Context(), []*chat.ChatCompletionMessage{msg, msg})
	require.NoError(t, err)
	require.Len(t, result, 2)
	for i, name := range []string{"Document 1", "Document 2"} {
		require.Len(t, result[i].Content, 2)
		assert.Equal(t, name, *result[i].Content[0].(*types.ContentBlockMemberDocument).Value.Name)
		assert.Equal(t, &types.ContentBlockMemberText{Value: documentPrompt}, result[i].Content[1])
	}
}

func TestToMessages_RemoteAttachment(t *testing.T) {
	control := attachmentDialControl
	attachmentDialControl = func(string, string, syscall.RawConn) error { return nil }
	t.Cleanup(func() { attachmentDialControl = control })

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/cat.png" {
			http.NotFound(w, r)
			return
		}
		_, _ = io.WriteString(w, pngData)
	}))
	t.Cleanup(server.Close)

	remote := func(path string) []*chat.ChatCompletionMessage {
		return []*chat.ChatCompletionMessage{{
			Role: chat.ChatMessageRoleUser,
			MultiContent: []chat.ChatMessagePart{{
				Type:     chat.ChatMessagePartTypeImageURL,
				ImageURL: &chat.ChatMessageImageURL{URL: server.URL + path},
			}},
		}}
	}

	result, err := NewClient().toMessages(t.Context(), remote("/cat.png"))
	require.NoError(t, err)
	require.Len(t, result, 1)
	require.Len(t, result[0].Content, 1)
	assert.Equal(t, types.ImageFormatPng, result[0].Content[0].(*types.ContentBlockMemberImage).Value.Format)

	_, err = NewClient().toMessages(t.Context(), remote("/missing.png"))
	assert.Error(t, err)
}

// Converse accepts images and documents only in user messages. The error must
// come before the download of the attachment.
func TestToMessages_AssistantAttachment(t *testing.T) {
	control := attachmentDialControl
	attachmentDialControl = func(string, string, syscall.RawConn) error { return nil }
	t.Cleanup(func() { attachmentDialControl = control })

	for name, data := range map[string]string{"image": pngData, "document": pdfData} {
		t.Run(name, func(t *testing.T) {
			var requests atomic.Int32
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				requests.Add(1)
				_, _ = io.WriteString(w, data)
			}))
			t.Cleanup(server.Close)

			remote := chat.ChatMessagePart{
				Type:     chat.ChatMessagePartTypeImageURL,
				ImageURL: &chat.ChatMessageImageURL{URL: server.URL},
			}
			for _, part := range []chat.ChatMessagePart{attachment(data), remote} {
				_, err := NewClient().toMessages(t.Context(), []*chat.ChatCompletionMessage{{
					Role:         chat.ChatMessageRoleAssistant,
					MultiContent: []chat.ChatMessagePart{textPart("caption"), part},
				}})
				assert.EqualError(t, err, i18n.T("bedrock_attachment_requires_user_role"))
			}
			assert.Zero(t, requests.Load())

			result, err := NewClient().toMessages(t.Context(), []*chat.ChatCompletionMessage{{
				Role:         chat.ChatMessageRoleSystem,
				MultiContent: []chat.ChatMessagePart{textPart("caption"), attachment(data)},
			}})
			require.NoError(t, err)
			require.Len(t, result, 1)
			assert.Equal(t, types.ConversationRoleUser, result[0].Role)
			assert.Len(t, result[0].Content, 2)
		})
	}
}

func TestToMessages_AssistantText(t *testing.T) {
	result, err := NewClient().toMessages(t.Context(), []*chat.ChatCompletionMessage{{
		Role:         chat.ChatMessageRoleAssistant,
		Content:      "first",
		MultiContent: []chat.ChatMessagePart{textPart("second")},
	}})
	require.NoError(t, err)
	assert.Equal(t, []types.Message{{
		Role: types.ConversationRoleAssistant,
		Content: []types.ContentBlock{
			&types.ContentBlockMemberText{Value: "first"},
			&types.ContentBlockMemberText{Value: "second"},
		},
	}}, result)
}
