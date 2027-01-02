package vertexai

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/danielmiessler/fabric/internal/chat"
	"github.com/danielmiessler/fabric/internal/domain"
	"github.com/stretchr/testify/require"
)

var (
	geminiMsgs = []*chat.ChatCompletionMessage{{Role: chat.ChatMessageRoleUser, Content: "hi"}}
	geminiOpts = &domain.ChatOptions{Model: "gemini-3.8-flash", Search: true}
)

// newGeminiTestClient returns a client whose Gemini requests go to a test
// server that sends body. The project and the region stay empty, because then
// the genai client does not look for Google credentials.
func newGeminiTestClient(t *testing.T, contentType, body string) *Client {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", contentType)
		_, _ = fmt.Fprint(w, body)
	}))
	t.Cleanup(server.Close)
	t.Setenv("GOOGLE_VERTEX_BASE_URL", server.URL)
	t.Setenv("GOOGLE_API_KEY", "")
	t.Setenv("GEMINI_API_KEY", "")

	client := NewClient()
	client.Region.Value = ""
	return client
}

// The sources of a web search must follow the answer with and without streaming.
func TestGeminiShowsSearchSources(t *testing.T) {
	const (
		first = `{"candidates":[{"content":{"role":"model","parts":[{"text":"One."}]}}]}`
		last  = `{"candidates":[{"content":{"role":"model","parts":[{"text":" Two."}]},"finishReason":"STOP","groundingMetadata":{"groundingChunks":[{"web":{"uri":"https://a.example","title":"A"}}]}}]}`
		list  = "\n\n## Sources\n\n- [A](https://a.example)"
	)

	t.Run("Send", func(t *testing.T) {
		answer, err := newGeminiTestClient(t, "application/json", last).
			Send(context.Background(), geminiMsgs, geminiOpts)

		require.NoError(t, err)
		require.Equal(t, " Two."+list, answer)
	})

	t.Run("SendStream", func(t *testing.T) {
		channel := make(chan domain.StreamUpdate, 16)
		err := newGeminiTestClient(t, "text/event-stream", "data: "+first+"\n\ndata: "+last+"\n\n").
			SendStream(context.Background(), geminiMsgs, geminiOpts, channel)

		require.NoError(t, err)
		answer := ""
		for update := range channel {
			answer += update.Content
		}
		require.Equal(t, "One. Two."+list, answer)
	})
}

func TestSendGeminiReturnsErrorWhenBlocked(t *testing.T) {
	tests := []struct {
		name, body, reason string
	}{
		{"prompt", `{"promptFeedback":{"blockReason":"PROHIBITED_CONTENT"}}`, "PROHIBITED_CONTENT"},
		{"answer", `{"candidates":[{"content":{"role":"model","parts":[{"text":"Hel"}]},"finishReason":"SAFETY"}]}`, "SAFETY"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			answer, err := newGeminiTestClient(t, "application/json", tt.body).
				Send(context.Background(), geminiMsgs, geminiOpts)

			require.ErrorContains(t, err, tt.reason)
			require.Empty(t, answer)
		})
	}
}
