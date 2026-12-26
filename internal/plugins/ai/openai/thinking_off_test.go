package openai

import (
	"encoding/json"
	"testing"

	"github.com/danielmiessler/fabric/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Each OpenAI model page lists the reasoning efforts that the model accepts.
// The API rejects a request with an effort that is not in that list.
func TestReasoningEffortJSON(t *testing.T) {
	tests := []struct {
		model    string
		thinking domain.ThinkingLevel
		want     string // empty: the request must have no effort
	}{
		{"gpt-5.1", "off", "none"},
		{"gpt-5.1-2025-11-13", "off", "none"},
		{"gpt-5.4-mini-2026-03-17", "off", "none"},
		{"gpt-5.6-terra", "off", "none"},
		{"gpt-5.6-terra", "OFF", "none"},
		{"gpt-6-luna", "off", "none"},
		{"gpt-6.1-terra", "off", "none"},

		{"gpt-4o", "off", ""},
		{"gpt-5", "off", ""},
		{"gpt-5-2025-08-07", "off", ""},
		{"gpt-5.1-codex", "off", ""},
		{"gpt-5.5-pro-2026-04-23", "off", ""},
		{"gpt-6-astra", "off", ""},
		{"gpt-6.1-sol", "off", ""},
		{"o3", "off", ""},

		{"gpt-5.6-terra", "", ""},
		{"gpt-5.6-terra", "1024", ""},
		{"gpt-5.6-terra", "low", "low"},
		{"gpt-5.6-terra", "medium", "medium"},
		{"gpt-5.6-terra", "high", "high"},
		{"gpt-5", "low", "low"},
	}
	for _, tt := range tests {
		t.Run(tt.model+"/"+string(tt.thinking), func(t *testing.T) {
			client := NewClient()
			opts := &domain.ChatOptions{Model: tt.model, Thinking: tt.thinking}

			chatBody := requestJSON(t, client.buildChatCompletionParams(rawMaxTokensMessages(), opts))
			responsesBody := requestJSON(t, client.buildResponseParams(rawMaxTokensMessages(), opts))

			if tt.want == "" {
				assert.NotContains(t, chatBody, "reasoning_effort")
				assert.NotContains(t, responsesBody, "reasoning")
				return
			}
			assert.Equal(t, tt.want, chatBody["reasoning_effort"])
			assert.Equal(t, map[string]any{"effort": tt.want}, responsesBody["reasoning"])
		})
	}
}

// Azure, Codex, and other vendors that share this client do not get "none"
// for an OpenAI model name.
func TestThinkingOffNotSentByOtherVendors(t *testing.T) {
	client := NewClientCompatible("Other", "https://example.com/v1", nil)
	opts := &domain.ChatOptions{Model: "gpt-5.6-terra", Thinking: domain.ThinkingOff}

	assert.NotContains(t, requestJSON(t, client.buildChatCompletionParams(rawMaxTokensMessages(), opts)), "reasoning_effort")
	assert.NotContains(t, requestJSON(t, client.buildResponseParams(rawMaxTokensMessages(), opts)), "reasoning")
}

func requestJSON(t *testing.T, params any) (body map[string]any) {
	t.Helper()
	data, err := json.Marshal(params)
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(data, &body))
	return
}
