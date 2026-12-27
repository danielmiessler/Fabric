package gemini

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/danielmiessler/fabric/internal/chat"
	"github.com/danielmiessler/fabric/internal/domain"
	"github.com/danielmiessler/fabric/internal/plugins"
	"github.com/danielmiessler/fabric/internal/plugins/ai/geminicommon"
	"google.golang.org/genai"
)

// Test buildModelNameFull method
func TestBuildModelNameFull(t *testing.T) {
	client := &Client{}

	tests := []struct {
		input    string
		expected string
	}{
		{"chat-bison-001", "models/chat-bison-001"},
		{"models/chat-bison-001", "models/chat-bison-001"},
		{"gemini-2.5-flash-preview-tts", "models/gemini-2.5-flash-preview-tts"},
	}

	for _, test := range tests {
		result := client.buildModelNameFull(test.input)
		if result != test.expected {
			t.Errorf("For input %v, expected %v, got %v", test.input, test.expected, result)
		}
	}
}

// Test ExtractTextWithCitations from geminicommon
func TestExtractTextFromResponse(t *testing.T) {
	response := &genai.GenerateContentResponse{
		Candidates: []*genai.Candidate{
			{
				Content: &genai.Content{
					Parts: []*genai.Part{
						{Text: "Hello, "},
						{Text: "world!"},
					},
				},
			},
		},
	}
	expected := "Hello, world!"

	result := geminicommon.ExtractTextWithCitations(response)

	if result != expected {
		t.Errorf("Expected %v, got %v", expected, result)
	}
}

func TestExtractTextFromResponse_Nil(t *testing.T) {
	if got := geminicommon.ExtractTextWithCitations(nil); got != "" {
		t.Fatalf("expected empty string, got %q", got)
	}
}

func TestExtractTextFromResponse_EmptyGroundingChunks(t *testing.T) {
	response := &genai.GenerateContentResponse{
		Candidates: []*genai.Candidate{
			{
				Content:           &genai.Content{Parts: []*genai.Part{{Text: "Hello"}}},
				GroundingMetadata: &genai.GroundingMetadata{GroundingChunks: nil},
			},
		},
	}
	if got := geminicommon.ExtractTextWithCitations(response); got != "Hello" {
		t.Fatalf("expected 'Hello', got %q", got)
	}
}

func TestBuildGenerateContentConfig_WithSearch(t *testing.T) {
	client := &Client{}
	opts := &domain.ChatOptions{Search: true}

	cfg, err := client.buildGenerateContentConfig(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Tools == nil || len(cfg.Tools) != 1 || cfg.Tools[0].GoogleSearch == nil {
		t.Errorf("expected google search tool to be included")
	}
}

func TestBuildGenerateContentConfig_WithSearchAndLocation(t *testing.T) {
	client := &Client{}
	opts := &domain.ChatOptions{Search: true, SearchLocation: "America/Los_Angeles"}

	cfg, err := client.buildGenerateContentConfig(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.ToolConfig == nil || cfg.ToolConfig.RetrievalConfig == nil {
		t.Fatalf("expected retrieval config when search location provided")
	}
	if cfg.ToolConfig.RetrievalConfig.LanguageCode != opts.SearchLocation {
		t.Errorf("expected language code %s, got %s", opts.SearchLocation, cfg.ToolConfig.RetrievalConfig.LanguageCode)
	}
}

func TestBuildGenerateContentConfig_InvalidLocation(t *testing.T) {
	client := &Client{}
	opts := &domain.ChatOptions{Search: true, SearchLocation: "invalid"}

	_, err := client.buildGenerateContentConfig(opts)
	if err == nil {
		t.Fatalf("expected error for invalid location")
	}
}

func TestBuildGenerateContentConfig_LanguageCodeNormalization(t *testing.T) {
	client := &Client{}
	opts := &domain.ChatOptions{Search: true, SearchLocation: "en_US"}

	cfg, err := client.buildGenerateContentConfig(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.ToolConfig == nil || cfg.ToolConfig.RetrievalConfig.LanguageCode != "en-US" {
		t.Fatalf("expected normalized language code 'en-US', got %+v", cfg.ToolConfig)
	}
}

func TestBuildGenerateContentConfig_Thinking(t *testing.T) {
	client := &Client{}
	opts := &domain.ChatOptions{Thinking: domain.ThinkingLow}

	cfg, err := client.buildGenerateContentConfig(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.ThinkingConfig == nil || !cfg.ThinkingConfig.IncludeThoughts {
		t.Fatalf("expected thinking config with thoughts included")
	}
	if cfg.ThinkingConfig.ThinkingBudget == nil || *cfg.ThinkingConfig.ThinkingBudget != int32(domain.TokenBudgetLow) {
		t.Errorf("expected thinking budget %d, got %+v", domain.TokenBudgetLow, cfg.ThinkingConfig.ThinkingBudget)
	}
}

func TestBuildGenerateContentConfig_ThinkingTokens(t *testing.T) {
	client := &Client{}
	opts := &domain.ChatOptions{Thinking: domain.ThinkingLevel("123")}

	cfg, err := client.buildGenerateContentConfig(opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.ThinkingConfig == nil || cfg.ThinkingConfig.ThinkingBudget == nil {
		t.Fatalf("expected thinking config with budget")
	}
	if *cfg.ThinkingConfig.ThinkingBudget != 123 {
		t.Errorf("expected thinking budget 123, got %d", *cfg.ThinkingConfig.ThinkingBudget)
	}
}

func TestCitationFormatting(t *testing.T) {
	response := &genai.GenerateContentResponse{
		Candidates: []*genai.Candidate{
			{
				Content: &genai.Content{Parts: []*genai.Part{{Text: "Based on recent research, AI is advancing rapidly."}}},
				GroundingMetadata: &genai.GroundingMetadata{
					GroundingChunks: []*genai.GroundingChunk{
						{Web: &genai.GroundingChunkWeb{URI: "https://example.com/ai", Title: "AI Research"}},
						{Web: &genai.GroundingChunkWeb{URI: "https://news.com/tech", Title: "Tech News"}},
						{Web: &genai.GroundingChunkWeb{URI: "https://example.com/ai", Title: "AI Research"}}, // duplicate
					},
				},
			},
		},
	}

	result := geminicommon.ExtractTextWithCitations(response)
	if !strings.Contains(result, "## Sources") {
		t.Fatalf("expected sources section in result: %s", result)
	}
	if strings.Count(result, "- [") != 2 {
		t.Errorf("expected 2 unique citations, got %d", strings.Count(result, "- ["))
	}
}

// Test convertMessages handles role mapping correctly
func TestConvertMessagesRoles(t *testing.T) {
	msgs := []*chat.ChatCompletionMessage{
		{Role: chat.ChatMessageRoleUser, Content: "user"},
		{Role: chat.ChatMessageRoleAssistant, Content: "assistant"},
		{Role: chat.ChatMessageRoleSystem, Content: "system"},
	}

	contents, err := geminicommon.ConvertMessages(context.Background(), msgs)
	if err != nil {
		t.Fatal(err)
	}

	expected := []string{"user", "model", "user"}

	if len(contents) != len(expected) {
		t.Fatalf("expected %d contents, got %d", len(expected), len(contents))
	}

	for i, c := range contents {
		if c.Role != expected[i] {
			t.Errorf("content %d expected role %s, got %s", i, expected[i], c.Role)
		}
	}
}

// Test isTTSModel method
func TestIsTTSModel(t *testing.T) {
	client := &Client{}

	tests := []struct {
		modelName string
		expected  bool
	}{
		{"gemini-2.5-flash-preview-tts", true},
		{"text-to-speech-model", true},
		{"TTS-MODEL", true},
		{"gemini-pro", false},
		{"chat-bison", false},
		{"", false},
	}

	for _, test := range tests {
		result := client.isTTSModel(test.modelName)
		if result != test.expected {
			t.Errorf("For model %v, expected %v, got %v", test.modelName, test.expected, result)
		}
	}
}

// Test generateWAVFile method (basic test)
func TestGenerateWAVFile(t *testing.T) {
	client := &Client{}

	pcmData := []byte{0x00, 0x01, 0x02, 0x03}

	result, err := client.generateWAVFile(pcmData)
	if err != nil {
		t.Errorf("generateWAVFile failed: %v", err)
	}

	if len(result) == 0 {
		t.Error("generateWAVFile returned empty data")
	}

	if len(result) >= 4 && string(result[0:4]) != "RIFF" {
		t.Error("Generated WAV data doesn't start with RIFF header")
	}
}

// newGeminiTestClient points the genai SDK at a local server through the
// documented GOOGLE_GEMINI_BASE_URL variable.
func newGeminiTestClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	t.Setenv("GOOGLE_GEMINI_BASE_URL", server.URL)

	client := &Client{}
	client.PluginBase = &plugins.PluginBase{}
	client.ApiKey = &plugins.SetupQuestion{Setting: &plugins.Setting{Value: "test-key"}}
	return client
}

// Gemini 3.8 returns a complete WAV. Older models return linear PCM.
func TestSendTTSWritesExactlyOneWAVContainer(t *testing.T) {
	pcmData := bytes.Repeat([]byte{0x01, 0x02}, 32)
	wantWAV, err := (&Client{}).generateWAVFile(pcmData)
	if err != nil {
		t.Fatal(err)
	}

	for _, tt := range []struct {
		name, model, mimeType string
		data                  []byte
	}{
		{"native WAV", "gemini-3.8-flash-tts", "audio/wav", wantWAV},
		{"legacy PCM", "gemini-2.5-flash-preview-tts", "audio/L16;rate=24000", pcmData},
	} {
		t.Run(tt.name, func(t *testing.T) {
			client := newGeminiTestClient(t, func(w http.ResponseWriter, r *http.Request) {
				if want := "/v1beta/models/" + tt.model + ":generateContent"; r.Method != http.MethodPost || r.URL.Path != want {
					t.Errorf("request = %s %s, want POST %s", r.Method, r.URL.Path, want)
				}
				var request struct {
					Contents         []*genai.Content            `json:"contents"`
					GenerationConfig genai.GenerateContentConfig `json:"generationConfig"`
				}
				if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
					t.Errorf("decode TTS request: %v", err)
				} else {
					if len(request.Contents) != 1 || len(request.Contents[0].Parts) != 1 || request.Contents[0].Parts[0].Text != "hello" {
						t.Error("expected a single transcript part")
					}
					config := request.GenerationConfig
					if len(config.ResponseModalities) != 1 || config.ResponseModalities[0] != "AUDIO" {
						t.Error("expected an AUDIO response")
					}
					if config.SpeechConfig == nil || config.SpeechConfig.VoiceConfig == nil || config.SpeechConfig.VoiceConfig.PrebuiltVoiceConfig == nil || config.SpeechConfig.VoiceConfig.PrebuiltVoiceConfig.VoiceName != "Charon" {
						t.Error("expected the requested Charon voice")
					}
				}
				w.Header().Set("Content-Type", "application/json")
				response := genai.GenerateContentResponse{Candidates: []*genai.Candidate{{
					Content: &genai.Content{Parts: []*genai.Part{{
						InlineData: &genai.Blob{MIMEType: tt.mimeType, Data: tt.data},
					}}},
				}}}
				if err := json.NewEncoder(w).Encode(response); err != nil {
					t.Errorf("encode TTS response: %v", err)
				}
			})

			got, err := client.Send(context.Background(),
				[]*chat.ChatCompletionMessage{{Role: chat.ChatMessageRoleUser, Content: "hello"}},
				&domain.ChatOptions{Model: tt.model, AudioOutput: true, Voice: "Charon"})
			if err != nil {
				t.Fatal(err)
			}
			audio, ok := strings.CutPrefix(got, AudioDataPrefix)
			if !ok || !bytes.Equal([]byte(audio), wantWAV) {
				t.Fatalf("got %d WAV bytes, want %d unmodified WAV bytes", len(audio), len(wantWAV))
			}
		})
	}
}

// Cancelling the caller's context must abort an in-flight Gemini stream
// instead of letting it run to server completion.
func TestSendStreamHonorsContextCancellation(t *testing.T) {
	const totalFrames = 40

	client := newGeminiTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		for range totalFrames {
			if r.Context().Err() != nil {
				return
			}
			_, _ = w.Write([]byte(`data: {"candidates":[{"content":{"role":"model","parts":[{"text":"chunk "}]}}]}` + "\n\n"))
			w.(http.Flusher).Flush()
			time.Sleep(25 * time.Millisecond)
		}
	})

	channel := make(chan domain.StreamUpdate)
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	errCh := make(chan error, 1)
	go func() {
		errCh <- client.SendStream(ctx, []*chat.ChatCompletionMessage{{Role: chat.ChatMessageRoleUser, Content: "hello"}}, &domain.ChatOptions{Model: "gemini-test"}, channel)
	}()

	// Consume the first update, then cancel mid-stream.
	if _, ok := <-channel; !ok {
		t.Fatal("expected at least one stream update before cancellation")
	}
	cancel()

	// Drain the remaining updates so SendStream can return.
	for range channel {
	}

	if err := <-errCh; !errors.Is(err, context.Canceled) {
		t.Fatalf("SendStream error = %v, want context.Canceled", err)
	}
}

// ListModels must stop waiting for the server once the caller's context is cancelled.
func TestListModelsHonorsContextCancellation(t *testing.T) {
	client := newGeminiTestClient(t, func(_ http.ResponseWriter, r *http.Request) {
		// bounded so a missing fix fails the test instead of blocking server.Close
		select {
		case <-r.Context().Done():
		case <-time.After(2 * time.Second):
		}
	})

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	t.Cleanup(cancel)

	done := make(chan error, 1)
	go func() {
		_, err := client.ListModels(ctx)
		done <- err
	}()

	select {
	case err := <-done:
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("ListModels error = %v, want context.DeadlineExceeded", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("ListModels kept waiting after its context was cancelled")
	}
}

// The Gemini API sends the model list in pages; ListModels must return the models of all pages.
func TestListModelsReadsAllPages(t *testing.T) {
	client := newGeminiTestClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("pageToken") == "page-2" {
			_, _ = w.Write([]byte(`{"models":[{"name":"models/gemini-c"}]}`))
			return
		}
		_, _ = w.Write([]byte(`{"models":[{"name":"models/gemini-a"},{"name":"models/gemini-b"}],"nextPageToken":"page-2"}`))
	})

	models, err := client.ListModels(context.Background())
	if err != nil {
		t.Fatalf("ListModels error = %v", err)
	}
	if want := []string{"gemini-a", "gemini-b", "gemini-c"}; !slices.Equal(models, want) {
		t.Fatalf("ListModels = %v, want %v", models, want)
	}
}
