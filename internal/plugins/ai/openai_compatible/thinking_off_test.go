package openai_compatible

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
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

// OpenRouter tells the capability of each model in its model list. The warning
// must go to stderr, because pipelines read stdout.
func TestOpenRouterThinkingOff(t *testing.T) {
	const models = `{"data":[
		{"id":"lab/optional","reasoning":{"mandatory":false,"supported_efforts":["high","none"]}},
		{"id":"lab/toggle","reasoning":{"mandatory":false}},
		{"id":"lab/mandatory","reasoning":{"mandatory":true,"supported_efforts":["high","low"]}},
		{"id":"lab/plain"}]}`
	tests := []struct {
		model, warning string
		want           map[string]any
	}{
		{"lab/optional", "", map[string]any{"reasoning_effort": "none"}},
		{"lab/toggle", "", map[string]any{"reasoning": map[string]any{"enabled": false}}},
		{"lab/mandatory", "does not support turning reasoning off", map[string]any{}},
		{"lab/plain", "cannot verify", map[string]any{}},
	}
	for _, tt := range tests {
		for _, stream := range []bool{false, true} {
			t.Run(tt.model, func(t *testing.T) {
				t.Setenv("HOME", t.TempDir())
				t.Setenv("USERPROFILE", os.Getenv("HOME"))
				var body map[string]any
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if r.URL.Path == "/models" {
						w.Header().Set("Content-Type", "application/json")
						_, _ = io.WriteString(w, models)
						return
					}
					assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
					if stream {
						w.Header().Set("Content-Type", "text/event-stream")
						_, _ = io.WriteString(w, "data: [DONE]\n\n")
						return
					}
					w.Header().Set("Content-Type", "application/json")
					_, _ = io.WriteString(w, `{"choices":[{"message":{"content":"4"}}]}`)
				}))
				defer server.Close()

				client, found := CreateClient("OpenRouter")
				require.True(t, found)
				client.ApiKey.Value = "test-key"
				client.ApiBaseURL.Value = server.URL
				require.NoError(t, client.Configure())

				msgs := []*chat.ChatCompletionMessage{{Role: chat.ChatMessageRoleUser, Content: "What is 2 + 2?"}}
				opts := &domain.ChatOptions{Model: tt.model, Thinking: domain.ThinkingOff}
				stdout, stderr := captureOutput(t, func() {
					if stream {
						assert.NoError(t, client.SendStream(context.Background(), msgs, opts, make(chan domain.StreamUpdate, 10)))
						return
					}
					answer, err := client.Send(context.Background(), msgs, opts)
					assert.NoError(t, err)
					assert.Equal(t, "4", answer)
				})

				got := map[string]any{}
				for _, key := range []string{"reasoning_effort", "reasoning"} {
					if value, ok := body[key]; ok {
						got[key] = value
					}
				}
				assert.Equal(t, tt.want, got)
				assert.Empty(t, stdout)
				if tt.warning == "" {
					assert.Empty(t, stderr)
				} else {
					assert.Contains(t, stderr, tt.warning)
				}
			})
		}
	}
}

func captureOutput(t *testing.T, run func()) (stdout, stderr string) {
	t.Helper()
	outFile, err := os.CreateTemp(t.TempDir(), "stdout")
	require.NoError(t, err)
	errFile, err := os.CreateTemp(t.TempDir(), "stderr")
	require.NoError(t, err)
	origOut, origErr := os.Stdout, os.Stderr
	os.Stdout, os.Stderr = outFile, errFile
	defer func() { os.Stdout, os.Stderr = origOut, origErr }()
	run()
	for file, text := range map[*os.File]*string{outFile: &stdout, errFile: &stderr} {
		require.NoError(t, file.Close())
		data, err := os.ReadFile(file.Name())
		require.NoError(t, err)
		*text = string(data)
	}
	return
}
