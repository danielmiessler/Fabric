package openai_compatible

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/danielmiessler/fabric/internal/chat"
	"github.com/danielmiessler/fabric/internal/domain"
	openaiapi "github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/option"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Dory2-Metal accepts the effort "none" for all of its models. The other
// providers must not get it, because an unknown effort can cause an error.
func TestThinkingOffRequestBody(t *testing.T) {
	tests := []struct {
		name, provider, model string
		responses             bool
		thinking              domain.ThinkingLevel
		want                  string // empty: the request must have no effort
	}{
		{"Dory2 responses off", "Dory2-Metal", "dory2-4b-k1", true, "off", "none"},
		{"Dory2 chat off", "Dory2-Metal", "dory2-4b-k1", false, "off", "none"},
		{"Dory2 responses unset", "Dory2-Metal", "dory2-4b", true, "", ""},
		{"Dory2 chat unset", "Dory2-Metal", "dory2-4b", false, "", ""},
		{"Dory2 responses low", "Dory2-Metal", "dory2-4b", true, "low", "low"},
		{"Dory2 chat high", "Dory2-Metal", "dory2-4b", false, "high", "high"},
		{"other responses off", "GrokAI", "grok-4", true, "off", ""},
		{"other chat off", "Groq", "openai/gpt-oss-120b", false, "off", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var path string
			var body map[string]any
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				path = r.URL.Path
				assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{}`))
			}))
			defer server.Close()

			client, found := CreateClient(tt.provider)
			require.True(t, found)
			client.SetResponsesAPIEnabled(tt.responses)
			sdk := openaiapi.NewClient(option.WithAPIKey("test-key"), option.WithBaseURL(server.URL))
			client.ApiClient = &sdk

			_, err := client.Send(context.Background(),
				[]*chat.ChatCompletionMessage{{Role: chat.ChatMessageRoleUser, Content: "What is 2 + 2?"}},
				&domain.ChatOptions{Model: tt.model, Thinking: tt.thinking})
			require.NoError(t, err)

			key, want := "reasoning_effort", any(tt.want)
			wantPath := "/chat/completions"
			if tt.responses {
				key, want = "reasoning", map[string]any{"effort": tt.want}
				wantPath = "/responses"
			}
			assert.Equal(t, wantPath, path)
			if tt.want == "" {
				assert.NotContains(t, body, key)
				return
			}
			assert.Equal(t, want, body[key])
		})
	}
}
