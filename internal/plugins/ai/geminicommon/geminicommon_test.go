package geminicommon

import (
	"context"
	"net/http"
	"net/http/httptest"
	"syscall"
	"testing"

	"github.com/danielmiessler/fabric/internal/chat"
	"github.com/danielmiessler/fabric/internal/util"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/genai"
)

func TestExtractTextSkipsThoughtParts(t *testing.T) {
	response := &genai.GenerateContentResponse{
		Candidates: []*genai.Candidate{{
			Content: &genai.Content{Parts: []*genai.Part{
				{Text: "**Planning the answer**", Thought: true},
				{Text: "The answer is 2."},
			}},
		}},
	}

	assert.Equal(t, "The answer is 2.", ExtractText(response))
	assert.Equal(t, "The answer is 2.", ExtractTextWithCitations(response))
}

func TestOutputTokenCountIncludesThoughts(t *testing.T) {
	usage := &genai.GenerateContentResponseUsageMetadata{
		PromptTokenCount:     10,
		CandidatesTokenCount: 20,
		ThoughtsTokenCount:   70,
		TotalTokenCount:      100,
	}

	assert.Equal(t, 90, OutputTokenCount(usage))
}

func TestBlockedError(t *testing.T) {
	tests := []struct {
		name     string
		response *genai.GenerateContentResponse
		wantErr  string
	}{
		{"nil response", nil, ""},
		{"ordinary answer", &genai.GenerateContentResponse{Candidates: []*genai.Candidate{{FinishReason: genai.FinishReasonStop}}}, ""},
		{"cut off by max tokens", &genai.GenerateContentResponse{Candidates: []*genai.Candidate{{FinishReason: genai.FinishReasonMaxTokens}}}, ""},
		{
			"blocked prompt",
			&genai.GenerateContentResponse{PromptFeedback: &genai.GenerateContentResponsePromptFeedback{BlockReason: genai.BlockedReasonSafety}},
			"the prompt was blocked: SAFETY",
		},
		{
			"blocked prompt with message",
			&genai.GenerateContentResponse{PromptFeedback: &genai.GenerateContentResponsePromptFeedback{BlockReason: genai.BlockedReasonOther, BlockReasonMessage: "not allowed"}},
			"the prompt was blocked: OTHER (not allowed)",
		},
		{
			"stopped by safety",
			&genai.GenerateContentResponse{Candidates: []*genai.Candidate{{FinishReason: genai.FinishReasonSafety, FinishMessage: "unsafe"}}},
			"the response was stopped: SAFETY (unsafe)",
		},
		{
			"stopped by prohibited image content",
			&genai.GenerateContentResponse{Candidates: []*genai.Candidate{{FinishReason: genai.FinishReasonImageProhibitedContent}}},
			"the response was stopped: IMAGE_PROHIBITED_CONTENT",
		},
		{
			"stopped by image recitation",
			&genai.GenerateContentResponse{Candidates: []*genai.Candidate{{FinishReason: genai.FinishReasonImageRecitation}}},
			"the response was stopped: IMAGE_RECITATION",
		},
		{
			"stopped by a blocklist",
			&genai.GenerateContentResponse{Candidates: []*genai.Candidate{nil, {FinishReason: genai.FinishReasonBlocklist}}},
			"the response was stopped: BLOCKLIST",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := BlockedError(tt.response)
			if tt.wantErr == "" {
				assert.NoError(t, err)
			} else {
				assert.EqualError(t, err, tt.wantErr)
			}
		})
	}
}

func attachmentMessage(url string) []*chat.ChatCompletionMessage {
	return []*chat.ChatCompletionMessage{{
		Role: chat.ChatMessageRoleUser,
		MultiContent: []chat.ChatMessagePart{
			{Type: chat.ChatMessagePartTypeImageURL, ImageURL: &chat.ChatMessageImageURL{URL: url}},
		},
	}}
}

func TestConvertMessagesReadsRemoteAttachments(t *testing.T) {
	const png = "\x89PNG\r\n\x1a\n"
	const pdf = "%PDF-1.4\n%%EOF\n"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/cat.png":
			_, _ = w.Write([]byte(png))
		case "/paper.pdf":
			_, _ = w.Write([]byte(pdf))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(server.Close)

	// The check refuses the loopback address of the test server.
	_, err := ConvertMessages(context.Background(), attachmentMessage(server.URL+"/cat.png"))
	require.Error(t, err)

	attachmentDialControl = func(string, string, syscall.RawConn) error { return nil }
	t.Cleanup(func() { attachmentDialControl = util.DenyNonPublicAddress })

	contents, err := ConvertMessages(context.Background(), attachmentMessage(server.URL+"/cat.png"))
	require.NoError(t, err)
	require.Len(t, contents, 1)
	require.Len(t, contents[0].Parts, 1)
	assert.Equal(t, &genai.Blob{MIMEType: "image/png", Data: []byte(png)}, contents[0].Parts[0].InlineData)

	contents, err = ConvertMessages(context.Background(), attachmentMessage(server.URL+"/paper.pdf"))
	require.NoError(t, err)
	assert.Equal(t, &genai.Blob{MIMEType: "application/pdf", Data: []byte(pdf)}, contents[0].Parts[0].InlineData)

	_, err = ConvertMessages(context.Background(), attachmentMessage(server.URL+"/missing.png"))
	assert.ErrorContains(t, err, "404")

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = ConvertMessages(ctx, attachmentMessage(server.URL+"/cat.png"))
	assert.ErrorIs(t, err, context.Canceled)
}

func TestConvertMessagesSkipsEmptyMessages(t *testing.T) {
	contents, err := ConvertMessages(context.Background(), []*chat.ChatCompletionMessage{
		{Role: chat.ChatMessageRoleUser, Content: "add main.c"},
		{Role: chat.ChatMessageRoleAssistant, Content: ""},
		{Role: chat.ChatMessageRoleUser, Content: "add a test"},
		{Role: chat.ChatMessageRoleAssistant, Content: "Added a test."},
		{Role: chat.ChatMessageRoleUser, Content: "add a README"},
		{Role: chat.ChatMessageRoleAssistant, Content: "\n"},
	})
	require.NoError(t, err)
	assert.Equal(t, []*genai.Content{
		{Role: "user", Parts: []*genai.Part{{Text: "add main.c"}}},
		{Role: "user", Parts: []*genai.Part{{Text: "add a test"}}},
		{Role: "model", Parts: []*genai.Part{{Text: "Added a test."}}},
		{Role: "user", Parts: []*genai.Part{{Text: "add a README"}}},
	}, contents)

	contents, err = ConvertMessages(context.Background(), attachmentMessage(""))
	require.NoError(t, err)
	assert.Empty(t, contents)
}
