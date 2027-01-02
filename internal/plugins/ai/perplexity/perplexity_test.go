package perplexity

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	openaisdk "github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/responses"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func agentJSON(t *testing.T, p responses.ResponseNewParams) map[string]any {
	t.Helper()
	agentParams(&p)
	data, err := json.Marshal(p)
	require.NoError(t, err)
	var ret map[string]any
	require.NoError(t, json.Unmarshal(data, &ret))
	return ret
}

func TestAgentParams(t *testing.T) {
	webSearch := []any{map[string]any{"type": "web_search"}}

	// A legacy name that maps to a preset: no model, no temperature.
	got := agentJSON(t, responses.ResponseNewParams{Model: "sonar-pro", Temperature: openaisdk.Float(0.7)})
	assert.Equal(t, "fast", got["preset"])
	assert.Empty(t, got["model"])
	assert.NotContains(t, got, "temperature")
	assert.Equal(t, webSearch, got["tools"])

	// A legacy name that maps to a model.
	got = agentJSON(t, responses.ResponseNewParams{Model: "sonar", Temperature: openaisdk.Float(0.7)})
	assert.Equal(t, "perplexity/sonar", got["model"])
	assert.NotContains(t, got, "preset")
	assert.InDelta(t, 0.7, got["temperature"], 1e-9)

	// The --search tool is kept and not added a second time.
	got = agentJSON(t, responses.ResponseNewParams{
		Model: "anthropic/claude-haiku-4-5",
		Tools: []responses.ToolUnionParam{responses.ToolParamOfWebSearch("web_search")},
	})
	assert.Equal(t, webSearch, got["tools"])
	assert.InDelta(t, anthropicMaxTokens, got["max_output_tokens"], 0)
}

func TestIntegrationHeader(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Get("X-Pplx-Integration")
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"object":"list","data":[]}`))
	}))
	defer srv.Close()

	c := NewClient()
	t.Setenv(c.ApiKey.EnvVariable, "test-key")
	t.Setenv(c.ApiBaseURL.EnvVariable, srv.URL)
	require.NoError(t, c.Configure())
	_, err := c.ApiClient.Models.List(context.Background())
	require.NoError(t, err)
	assert.Equal(t, "fabric", got)
}
