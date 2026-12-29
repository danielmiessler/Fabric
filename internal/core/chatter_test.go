package core

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/danielmiessler/fabric/internal/chat"
	"github.com/danielmiessler/fabric/internal/domain"
	"github.com/danielmiessler/fabric/internal/i18n"
	"github.com/danielmiessler/fabric/internal/plugins/ai/dryrun"
	"github.com/danielmiessler/fabric/internal/plugins/db/fsdb"
)

// mockVendor implements ai.Vendor.
type mockVendor struct {
	sendStreamError error
	streamChunks    []domain.StreamUpdate
	sendFunc        func(context.Context, []*chat.ChatCompletionMessage, *domain.ChatOptions) (string, error)
	rawModel        string
}

func (m *mockVendor) GetName() string {
	return "mock"
}

func (m *mockVendor) GetSetupDescription() string {
	return "mock vendor"
}

func (m *mockVendor) IsConfigured() bool {
	return true
}

func (m *mockVendor) Configure() error {
	return nil
}

func (m *mockVendor) Setup() error {
	return nil
}

func (m *mockVendor) SetupFillEnvFileContent(*bytes.Buffer) {
}

func (m *mockVendor) ListModels(context.Context) ([]string, error) {
	return []string{"test-model"}, nil
}

func (m *mockVendor) SendStream(_ context.Context, messages []*chat.ChatCompletionMessage, opts *domain.ChatOptions, responseChan chan domain.StreamUpdate) error {
	if m.streamChunks != nil {
		for _, chunk := range m.streamChunks {
			responseChan <- chunk
		}
	}
	// Real vendors close the channel. Send reads it until the close.
	close(responseChan)
	return m.sendStreamError
}

func (m *mockVendor) Send(ctx context.Context, messages []*chat.ChatCompletionMessage, opts *domain.ChatOptions) (string, error) {
	if m.sendFunc != nil {
		return m.sendFunc(ctx, messages, opts)
	}
	return "test response", nil
}

func (m *mockVendor) NeedsRawMode(modelName string) bool {
	return m.rawModel != "" && modelName == m.rawModel
}

func TestChatter_NeedsRawMode(t *testing.T) {
	if NewChatter(nil).NeedsRawMode() {
		t.Error("expected false for a chatter without a vendor")
	}
	vendor := &mockVendor{rawModel: "raw-model"}
	if !(&Chatter{vendor: vendor, model: "raw-model"}).NeedsRawMode() {
		t.Error("expected true for a raw-mode model")
	}
	if (&Chatter{vendor: vendor, model: "other"}).NeedsRawMode() {
		t.Error("expected false for a model without raw mode")
	}
}

func TestJoinPromptSections(t *testing.T) {
	tests := []struct {
		name     string
		parts    []string
		expected string
	}{
		{
			name:     "multiple non-empty sections",
			parts:    []string{"STRATEGY", "CONTEXT", "PATTERN"},
			expected: "STRATEGY\nCONTEXT\nPATTERN",
		},
		{
			name:     "single section",
			parts:    []string{"only one"},
			expected: "only one",
		},
		{
			name:     "empty strings filtered out",
			parts:    []string{"first", "", "third"},
			expected: "first\nthird",
		},
		{
			name:     "whitespace-only strings filtered out",
			parts:    []string{"first", "   ", "\t\n", "last"},
			expected: "first\nlast",
		},
		{
			name:     "all empty returns empty",
			parts:    []string{"", "  ", "\n"},
			expected: "",
		},
		{
			name:     "no parts returns empty",
			parts:    []string{},
			expected: "",
		},
		{
			name:     "surrounding whitespace trimmed",
			parts:    []string{"  hello  ", "\nworld\n"},
			expected: "hello\nworld",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := joinPromptSections(tt.parts...)
			if got != tt.expected {
				t.Errorf("joinPromptSections(%v) = %q, want %q", tt.parts, got, tt.expected)
			}
		})
	}
}

func TestRecordFirstStreamError_NilError(t *testing.T) {
	errChan := make(chan error, 1)
	recordFirstStreamError(errChan, nil)
	select {
	case err := <-errChan:
		t.Fatalf("expected no error in channel, got %v", err)
	default:
	}
}

func TestRecordFirstStreamError_ChannelFull(t *testing.T) {
	errChan := make(chan error, 1)
	errChan <- errors.New("first error")
	recordFirstStreamError(errChan, errors.New("second error"))
	err := <-errChan
	if err.Error() != "first error" {
		t.Errorf("expected first error, got %q", err.Error())
	}
}

func TestChatter_Send_SuppressThink(t *testing.T) {
	tempDir := t.TempDir()
	db := fsdb.NewDb(tempDir)

	mockVendor := &mockVendor{}

	chatter := &Chatter{
		db:     db,
		Stream: false,
		vendor: mockVendor,
		model:  "test-model",
	}

	request := &domain.ChatRequest{
		Message: &chat.ChatCompletionMessage{
			Role:    chat.ChatMessageRoleUser,
			Content: "test",
		},
	}

	opts := &domain.ChatOptions{
		Model:         "test-model",
		SuppressThink: true,
		ThinkStartTag: "<think>",
		ThinkEndTag:   "</think>",
	}

	mockVendor.sendFunc = func(ctx context.Context, msgs []*chat.ChatCompletionMessage, o *domain.ChatOptions) (string, error) {
		return "<think>hidden</think> visible", nil
	}

	session, err := chatter.Send(context.Background(), request, opts)
	if err != nil {
		t.Fatalf("Send returned error: %v", err)
	}
	if session == nil {
		t.Fatal("expected session")
	}
	last := session.GetLastMessage()
	if last.Content != "visible" {
		t.Errorf("expected filtered content 'visible', got %q", last.Content)
	}
}

func TestChatter_BuildSession_SeparatesSystemSections(t *testing.T) {
	tempDir := t.TempDir()
	db := fsdb.NewDb(tempDir)

	if err := os.MkdirAll(filepath.Join(db.Patterns.Dir, "test-pattern"), 0o755); err != nil {
		t.Fatalf("failed to create pattern directory: %v", err)
	}
	if err := os.MkdirAll(db.Contexts.Dir, 0o755); err != nil {
		t.Fatalf("failed to create context directory: %v", err)
	}

	patternPath := filepath.Join(db.Patterns.Dir, "test-pattern", "system.md")
	if err := os.WriteFile(patternPath, []byte("PATTERN"), 0o644); err != nil {
		t.Fatalf("failed to write pattern: %v", err)
	}

	contextPath := filepath.Join(db.Contexts.Dir, "test-context")
	if err := os.WriteFile(contextPath, []byte("CONTEXT"), 0o644); err != nil {
		t.Fatalf("failed to write context: %v", err)
	}

	homeDir := t.TempDir()
	t.Setenv("HOME", homeDir)

	strategyDir := filepath.Join(homeDir, ".config", "fabric", "strategies")
	if err := os.MkdirAll(strategyDir, 0o755); err != nil {
		t.Fatalf("failed to create strategy directory: %v", err)
	}

	strategyPath := filepath.Join(strategyDir, "test-strategy.json")
	if err := os.WriteFile(strategyPath, []byte(`{"prompt":"STRATEGY"}`), 0o644); err != nil {
		t.Fatalf("failed to write strategy: %v", err)
	}

	chatter := &Chatter{db: db}
	request := &domain.ChatRequest{
		ContextName:  "test-context",
		PatternName:  "test-pattern",
		StrategyName: "test-strategy",
		Message: &chat.ChatCompletionMessage{
			Role:    chat.ChatMessageRoleUser,
			Content: "user input",
		},
	}

	session, err := chatter.BuildSession(request, false, true)
	if err != nil {
		t.Fatalf("BuildSession returned error: %v", err)
	}

	messages := session.GetVendorMessages()
	if len(messages) != 2 {
		t.Fatalf("expected 2 vendor messages, got %d", len(messages))
	}

	systemMessage := messages[0]
	if systemMessage.Role != chat.ChatMessageRoleSystem {
		t.Fatalf("expected first message to be system, got %s", systemMessage.Role)
	}

	// The system message has the strategy, the context, and the pattern.
	// It must not contain the user input.
	expectedSystemMessage := "STRATEGY\nCONTEXT\nPATTERN"
	if systemMessage.Content != expectedSystemMessage {
		t.Fatalf("expected system message %q, got %q", expectedSystemMessage, systemMessage.Content)
	}

	// The user input goes in the user message, one time only.
	userMessage := messages[1]
	if userMessage.Role != chat.ChatMessageRoleUser {
		t.Fatalf("expected second message to be user, got %s", userMessage.Role)
	}
	if userMessage.Content != "user input" {
		t.Fatalf("expected user message %q, got %q", "user input", userMessage.Content)
	}

	if request.Message.Content != "user input" {
		t.Fatalf("expected request user input to remain unchanged, got %q", request.Message.Content)
	}
}

func TestChatter_BuildSession_EndsWithUserMessage(t *testing.T) {
	db := fsdb.NewDb(t.TempDir())
	for name, content := range map[string]string{"plain": "PATTERN", "inline": "PATTERN\n{{input}}"} {
		dir := filepath.Join(db.Patterns.Dir, name)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "system.md"), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	tests := []struct {
		name, pattern, input string
		raw                  bool
		want                 []string // "role:content" for each message
	}{
		{"plain pattern", "plain", "IN", false, []string{"system:PATTERN", "user:IN"}},
		{"inline pattern", "inline", "IN", false, []string{"user:PATTERN\nIN"}},
		{"no input", "plain", "", false, []string{"user:PATTERN"}},
		{"raw plain pattern", "plain", "IN", true, []string{"user:PATTERN\nIN"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := &domain.ChatRequest{
				PatternName: tt.pattern,
				Message:     &chat.ChatCompletionMessage{Role: chat.ChatMessageRoleUser, Content: tt.input},
			}
			session, err := (&Chatter{db: db}).BuildSession(request, tt.raw, true)
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, m := range session.GetVendorMessages() {
				got = append(got, m.Role+":"+m.Content)
			}
			if strings.Join(got, "|") != strings.Join(tt.want, "|") {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

// TestChatter_BuildSession_InputHasVarsKeepsPluginTokens checks that with
// InputHasVars, BuildSession replaces the variables in the user input, but a
// plugin token in the input stays as literal text.
func TestChatter_BuildSession_InputHasVarsKeepsPluginTokens(t *testing.T) {
	t.Setenv("FABRIC_TEST_VALUE", "ENV_VALUE_FROM_PLUGIN")
	request := &domain.ChatRequest{
		InputHasVars:     true,
		PatternVariables: map[string]string{"name": "world"},
		Message: &chat.ChatCompletionMessage{
			Role:    chat.ChatMessageRoleUser,
			Content: "{{name}} {{plugin:sys:env:FABRIC_TEST_VALUE}}",
		},
	}
	session, err := (&Chatter{db: fsdb.NewDb(t.TempDir())}).BuildSession(request, false, true)
	if err != nil {
		t.Fatal(err)
	}
	want := "world {{plugin:sys:env:FABRIC_TEST_VALUE}}"
	if got := session.GetLastMessage().Content; got != want {
		t.Errorf("user message = %q, want %q", got, want)
	}
}

func TestChatter_Send_StreamingErrorPropagation(t *testing.T) {
	tempDir := t.TempDir()
	db := fsdb.NewDb(tempDir)

	expectedError := errors.New("streaming error")
	mockVendor := &mockVendor{
		sendStreamError: expectedError,
	}

	chatter := &Chatter{
		db:     db,
		Stream: true,
		vendor: mockVendor,
		model:  "test-model",
	}

	request := &domain.ChatRequest{
		Message: &chat.ChatCompletionMessage{
			Role:    chat.ChatMessageRoleUser,
			Content: "test message",
		},
	}

	opts := &domain.ChatOptions{
		Model: "test-model",
	}

	session, err := chatter.Send(context.Background(), request, opts)

	if err == nil {
		t.Fatal("Expected error to be returned, but got nil")
	}

	if !errors.Is(err, expectedError) {
		t.Errorf("Expected error %q, but got %q", expectedError, err)
	}

	// BuildSession succeeded before the stream failed, so Send returns the session with the error.
	if session == nil {
		t.Error("Expected session to be returned even when streaming error occurs")
	}
}

func TestChatter_Send_StreamingErrorUpdateAndReturnDoesNotDeadlock(t *testing.T) {
	tempDir := t.TempDir()
	db := fsdb.NewDb(tempDir)

	expectedError := errors.New("streaming error")
	mockVendor := &mockVendor{
		sendStreamError: expectedError,
		streamChunks: []domain.StreamUpdate{
			{
				Type:    domain.StreamTypeError,
				Content: "stream update error",
			},
		},
	}

	chatter := &Chatter{
		db:     db,
		Stream: true,
		vendor: mockVendor,
		model:  "test-model",
	}

	request := &domain.ChatRequest{
		Message: &chat.ChatCompletionMessage{
			Role:    chat.ChatMessageRoleUser,
			Content: "test message",
		},
	}

	opts := &domain.ChatOptions{
		Model: "test-model",
	}

	type sendResult struct {
		session *fsdb.Session
		err     error
	}

	done := make(chan sendResult, 1)
	go func() {
		session, err := chatter.Send(context.Background(), request, opts)
		done <- sendResult{session: session, err: err}
	}()

	select {
	case result := <-done:
		if result.err == nil {
			t.Fatal("expected streaming error, got nil")
		}
		if result.session == nil {
			t.Fatal("expected session to be returned")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Send deadlocked when stream emitted an error update and returned an error")
	}
}

func TestChatter_Send_StreamingSuccessfulAggregation(t *testing.T) {
	tempDir := t.TempDir()
	db := fsdb.NewDb(tempDir)

	chunks := []string{"Hello", " ", "world", "!", " This", " is", " a", " test."}
	testChunks := make([]domain.StreamUpdate, len(chunks))
	for i, c := range chunks {
		testChunks[i] = domain.StreamUpdate{Type: domain.StreamTypeContent, Content: c}
	}
	expectedMessage := "Hello world! This is a test."

	mockVendor := &mockVendor{
		sendStreamError: nil,
		streamChunks:    testChunks,
	}

	chatter := &Chatter{
		db:     db,
		Stream: true,
		vendor: mockVendor,
		model:  "test-model",
	}

	request := &domain.ChatRequest{
		Message: &chat.ChatCompletionMessage{
			Role:    chat.ChatMessageRoleUser,
			Content: "test message",
		},
	}

	opts := &domain.ChatOptions{
		Model: "test-model",
	}

	session, err := chatter.Send(context.Background(), request, opts)

	if err != nil {
		t.Fatalf("Expected no error, but got: %v", err)
	}

	if session == nil {
		t.Fatal("Expected session to be returned")
	}

	messages := session.GetVendorMessages()
	if len(messages) != 2 { // user message + assistant response
		t.Fatalf("Expected 2 messages, got %d", len(messages))
	}

	assistantMessage := messages[len(messages)-1]
	if assistantMessage.Role != chat.ChatMessageRoleAssistant {
		t.Errorf("Expected assistant role, got %s", assistantMessage.Role)
	}

	if assistantMessage.Content != expectedMessage {
		t.Errorf("Expected aggregated message %q, got %q", expectedMessage, assistantMessage.Content)
	}
}

func BenchmarkChatterSendStream(b *testing.B) {
	for _, count := range []int{1024, 8192} {
		b.Run(fmt.Sprintf("%d_chunks", count), func(b *testing.B) {
			const text = "word"
			chunks := make([]domain.StreamUpdate, count)
			for i := range chunks {
				chunks[i] = domain.StreamUpdate{Type: domain.StreamTypeContent, Content: text}
			}
			chatter := &Chatter{Stream: true, vendor: &mockVendor{streamChunks: chunks}, model: "test-model"}
			request := &domain.ChatRequest{
				Message: &chat.ChatCompletionMessage{Role: chat.ChatMessageRoleUser, Content: "hello"},
			}
			opts := &domain.ChatOptions{Quiet: true}

			b.ReportAllocs()
			b.SetBytes(int64(count * len(text)))
			for b.Loop() {
				if _, err := chatter.Send(b.Context(), request, opts); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// TestChatter_Send_EmptyReplyIsAnError checks that a reply with no text fails in both modes.
// Most vendors end a stream with a newline, so the empty reply of a stream is not "".
func TestChatter_Send_EmptyReplyIsAnError(t *testing.T) {
	newline := domain.StreamUpdate{Type: domain.StreamTypeContent, Content: "\n"}
	usage := domain.StreamUpdate{Type: domain.StreamTypeUsage, Usage: &domain.UsageMetadata{InputTokens: 11, TotalTokens: 11}}
	tests := []struct {
		name   string
		stream bool
		chunks []domain.StreamUpdate
	}{
		{name: "no stream", stream: false},
		{name: "stream without content", stream: true, chunks: []domain.StreamUpdate{usage}},
		{name: "stream with only the final newline", stream: true, chunks: []domain.StreamUpdate{usage, newline}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := fsdb.NewDb(t.TempDir())
			if err := db.Sessions.Configure(); err != nil {
				t.Fatalf("configure: %v", err)
			}
			chatter := &Chatter{
				db:     db,
				Stream: tt.stream,
				model:  "test-model",
				vendor: &mockVendor{
					streamChunks: tt.chunks,
					sendFunc: func(context.Context, []*chat.ChatCompletionMessage, *domain.ChatOptions) (string, error) {
						return "", nil
					},
				},
			}
			request := &domain.ChatRequest{
				SessionName: "empty",
				Message:     &chat.ChatCompletionMessage{Role: chat.ChatMessageRoleUser, Content: "test message"},
			}

			session, err := chatter.Send(context.Background(), request, &domain.ChatOptions{Model: "test-model", Quiet: true})

			if err == nil || err.Error() != i18n.T("chatter_error_empty_response") {
				t.Errorf("Expected the empty response error, got: %v", err)
			}
			if session != nil {
				t.Errorf("Expected no session, got %v", session)
			}
			if db.Sessions.Exists("empty") {
				t.Error("Expected the session with an empty reply not to be saved")
			}
		})
	}
}

func TestChatter_Send_StreamingBufferStreamDoesNotPrint(t *testing.T) {
	db := fsdb.NewDb(t.TempDir())

	chunks := []domain.StreamUpdate{
		{Type: domain.StreamTypeContent, Content: "Here:\n```go\n"},
		{Type: domain.StreamTypeContent, Content: "x := 1\n```\n"},
	}
	chatter := &Chatter{
		db:     db,
		Stream: true,
		vendor: &mockVendor{streamChunks: chunks},
		model:  "test-model",
	}
	request := &domain.ChatRequest{
		Message: &chat.ChatCompletionMessage{
			Role:    chat.ChatMessageRoleUser,
			Content: "test message",
		},
	}
	opts := &domain.ChatOptions{
		Model:        "test-model",
		BufferStream: true,
	}

	var session *fsdb.Session
	var sendErr error
	printed := captureStdout(t, func() {
		session, sendErr = chatter.Send(context.Background(), request, opts)
	})

	if sendErr != nil {
		t.Fatalf("Expected no error, but got: %v", sendErr)
	}
	if len(printed) != 0 {
		t.Errorf("Expected no stdout output while buffering, got %q", printed)
	}
	if got, want := session.GetLastMessage().Content, "Here:\n```go\nx := 1\n```\n"; got != want {
		t.Errorf("Expected full buffered message %q, got %q", want, got)
	}
}

func TestChatter_Send_StreamingMetadataPropagation(t *testing.T) {
	tempDir := t.TempDir()
	db := fsdb.NewDb(tempDir)

	testChunks := []domain.StreamUpdate{
		{
			Type:    domain.StreamTypeContent,
			Content: "Test content",
		},
		{
			Type: domain.StreamTypeUsage,
			Usage: &domain.UsageMetadata{
				InputTokens:  10,
				OutputTokens: 5,
				TotalTokens:  15,
			},
		},
	}

	mockVendor := &mockVendor{
		sendStreamError: nil,
		streamChunks:    testChunks,
	}

	chatter := &Chatter{
		db:     db,
		Stream: true,
		vendor: mockVendor,
		model:  "test-model",
	}

	request := &domain.ChatRequest{
		Message: &chat.ChatCompletionMessage{
			Role:    chat.ChatMessageRoleUser,
			Content: "test message",
		},
	}

	updateChan := make(chan domain.StreamUpdate, 10)

	opts := &domain.ChatOptions{
		Model:      "test-model",
		UpdateChan: updateChan,
		Quiet:      true,
	}

	_, err := chatter.Send(context.Background(), request, opts)
	if err != nil {
		t.Fatalf("Expected no error, but got: %v", err)
	}
	close(updateChan)

	var usageReceived bool
	for update := range updateChan {
		if update.Type == domain.StreamTypeUsage {
			usageReceived = true
			if update.Usage == nil {
				t.Error("Expected usage metadata to be non-nil")
			} else {
				if update.Usage.TotalTokens != 15 {
					t.Errorf("Expected 15 total tokens, got %d", update.Usage.TotalTokens)
				}
			}
		}
	}

	if !usageReceived {
		t.Error("Expected to receive a usage metadata update, but didn't")
	}
}

func TestChatter_Send_CancelWithNoUpdateReaderReturns(t *testing.T) {
	chunk := domain.StreamUpdate{Type: domain.StreamTypeContent, Content: "chunk"}
	chatter := &Chatter{
		db:     fsdb.NewDb(t.TempDir()),
		Stream: true,
		vendor: &mockVendor{streamChunks: []domain.StreamUpdate{chunk, chunk, chunk}},
		model:  "test-model",
	}
	request := &domain.ChatRequest{
		Message: &chat.ChatCompletionMessage{Role: chat.ChatMessageRoleUser, Content: "test message"},
	}
	// Nothing reads UpdateChan. This is a client that disconnected.
	opts := &domain.ChatOptions{Model: "test-model", UpdateChan: make(chan domain.StreamUpdate), Quiet: true}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, err := chatter.Send(ctx, request, opts)
		done <- err
	}()
	cancel()

	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Errorf("expected context.Canceled, got %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Send did not return after cancel")
	}
}

// TestChatter_Send_ConcurrentSameSessionKeepsAllMessages sends many requests
// on one session name at the same time. Each request adds a user message and
// a reply, so the saved session must have two messages for each request.
func TestChatter_Send_ConcurrentSameSessionKeepsAllMessages(t *testing.T) {
	db := fsdb.NewDb(t.TempDir())
	if err := db.Sessions.Configure(); err != nil {
		t.Fatalf("configure: %v", err)
	}
	chatter := &Chatter{
		db:    db,
		model: "test-model",
		vendor: &mockVendor{sendFunc: func(context.Context, []*chat.ChatCompletionMessage, *domain.ChatOptions) (string, error) {
			time.Sleep(5 * time.Millisecond) // Keep the read and the save apart.
			return "reply", nil
		}},
	}

	const workers = 20
	var wg sync.WaitGroup
	for i := range workers {
		wg.Go(func() {
			request := &domain.ChatRequest{
				SessionName: "shared",
				Message:     &chat.ChatCompletionMessage{Role: chat.ChatMessageRoleUser, Content: fmt.Sprintf("msg-%d", i)},
			}
			if _, err := chatter.Send(context.Background(), request, &domain.ChatOptions{Model: "test-model"}); err != nil {
				t.Errorf("Send: %v", err)
			}
		})
	}
	wg.Wait()

	session, err := db.Sessions.Get("shared")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got := len(session.Messages); got != 2*workers {
		t.Fatalf("got %d messages, want %d", got, 2*workers)
	}
}

// TestChatter_Send_DryRunLeavesSessionUnchanged checks that a dry run does not
// write a named session. The dry run reply is not a model reply. If the session
// keeps it, the next request sends it to the model.
func TestChatter_Send_DryRunLeavesSessionUnchanged(t *testing.T) {
	db := fsdb.NewDb(t.TempDir())
	if err := db.Sessions.Configure(); err != nil {
		t.Fatalf("configure: %v", err)
	}
	saved := `[{"role":"user","content":"earlier"},{"role":"assistant","content":"reply"}]`
	if err := db.Sessions.Save("existing", []byte(saved)); err != nil {
		t.Fatalf("save: %v", err)
	}
	chatter := &Chatter{db: db, DryRun: true, vendor: dryrun.NewClient(), model: "test-model"}

	printed := captureStdout(t, func() {
		for _, name := range []string{"existing", "new"} {
			request := &domain.ChatRequest{
				SessionName: name,
				Message:     &chat.ChatCompletionMessage{Role: chat.ChatMessageRoleUser, Content: "hello"},
			}
			if _, err := chatter.Send(context.Background(), request, &domain.ChatOptions{Model: "test-model"}); err != nil {
				t.Errorf("Send on session %q: %v", name, err)
			}
		}
	})

	if got, err := db.Sessions.Load("existing"); err != nil || string(got) != saved {
		t.Errorf("existing session = %q (error %v), want it unchanged", got, err)
	}
	if db.Sessions.Exists("new") {
		t.Error("dry run made a file for the new session")
	}
	if len(printed) != 0 {
		t.Errorf("dry run printed %q, want nothing", printed)
	}
}

// TestChatter_Send_DryRunAppliesNoFileChanges checks that a dry run of
// create_coding_feature does not write files. The dry run reply contains the
// pattern, and the pattern has an example of the file changes format.
func TestChatter_Send_DryRunAppliesNoFileChanges(t *testing.T) {
	db := fsdb.NewDb(t.TempDir())
	patternDir := filepath.Join(db.Patterns.Dir, "create_coding_feature")
	if err := os.MkdirAll(patternDir, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	pattern := "Use this format:\n" + domain.FileChangesMarker + "\n" +
		`[{"operation": "create", "path": "README.md", "content": "example"}]` + "\n"
	if err := os.WriteFile(filepath.Join(patternDir, "system.md"), []byte(pattern), 0o644); err != nil {
		t.Fatalf("write pattern: %v", err)
	}

	project := t.TempDir()
	t.Chdir(project)
	if err := os.WriteFile("README.md", []byte("keep"), 0o644); err != nil {
		t.Fatalf("write README.md: %v", err)
	}

	chatter := &Chatter{db: db, DryRun: true, vendor: dryrun.NewClient(), model: "test-model"}
	request := &domain.ChatRequest{
		PatternName: "create_coding_feature",
		Message:     &chat.ChatCompletionMessage{Role: chat.ChatMessageRoleUser, Content: "add a feature"},
	}
	session, err := chatter.Send(context.Background(), request, &domain.ChatOptions{Model: "test-model"})
	if err != nil {
		t.Fatalf("Send: %v", err)
	}

	if got, err := os.ReadFile(filepath.Join(project, "README.md")); err != nil || string(got) != "keep" {
		t.Errorf("README.md = %q (error %v), want %q", got, err, "keep")
	}
	// The reply is the full dry run text, not only the text before the marker.
	if got := session.GetLastMessage().Content; !strings.HasSuffix(got, dryrun.DryRunResponse) {
		t.Errorf("reply %q does not end with the dry run response", got)
	}
}

// TestChatter_Send_KeepsFileChangesThatWereNotApplied checks that a reply loses
// its file changes only when Fabric wrote them to disk.
func TestChatter_Send_KeepsFileChangesThatWereNotApplied(t *testing.T) {
	tests := []struct {
		name    string
		changes string
		applied bool
	}{
		{"applied", `[{"operation": "create", "path": "main.c", "content": "int main;"}]`, true},
		{"invalid JSON", `[{"operation": "create", "path": "main.c", "content": "puts("hi");"}]`, false},
		{"absolute path", `[{"operation": "create", "path": "/src/main.c", "content": "int main;"}]`, false},
		{"path in .git", `[{"operation": "create", "path": ".git/main.c", "content": "int main;"}]`, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := fsdb.NewDb(t.TempDir())
			patternDir := filepath.Join(db.Patterns.Dir, "create_coding_feature")
			if err := os.MkdirAll(patternDir, 0o755); err != nil {
				t.Fatalf("mkdir: %v", err)
			}
			if err := os.WriteFile(filepath.Join(patternDir, "system.md"), []byte("Add a feature."), 0o644); err != nil {
				t.Fatalf("write pattern: %v", err)
			}
			t.Chdir(t.TempDir())

			summary := "Adds a C program.\n"
			reply := summary + domain.FileChangesMarker + "\n" + tt.changes
			chatter := &Chatter{db: db, model: "test-model", vendor: &mockVendor{
				sendFunc: func(context.Context, []*chat.ChatCompletionMessage, *domain.ChatOptions) (string, error) {
					return reply, nil
				},
			}}
			request := &domain.ChatRequest{
				PatternName: "create_coding_feature",
				Message:     &chat.ChatCompletionMessage{Role: chat.ChatMessageRoleUser, Content: "add a feature"},
			}

			var session *fsdb.Session
			var err error
			captureStdout(t, func() {
				session, err = chatter.Send(context.Background(), request, &domain.ChatOptions{Model: "test-model"})
			})
			if err != nil {
				t.Fatalf("Send: %v", err)
			}
			want := reply
			if tt.applied {
				want = summary
			}
			if got := session.GetLastMessage().Content; got != want {
				t.Errorf("reply = %q, want %q", got, want)
			}
		})
	}
}

// A streamed reply goes to the terminal with no OSC 52 sequence, and the
// session keeps the full text.
func TestChatter_Send_StreamingSanitizesTerminalOutput(t *testing.T) {
	const raw = "a\x1b]52;c;ZXZpbA==\x07b\x1b[31mred\x1b[0m"
	chatter := &Chatter{
		db:     fsdb.NewDb(t.TempDir()),
		Stream: true,
		vendor: &mockVendor{streamChunks: []domain.StreamUpdate{{Type: domain.StreamTypeContent, Content: raw}}},
		model:  "test-model",
	}
	request := &domain.ChatRequest{
		Message: &chat.ChatCompletionMessage{Role: chat.ChatMessageRoleUser, Content: "test message"},
	}

	var session *fsdb.Session
	var sendErr error
	printed := captureStdout(t, func() {
		session, sendErr = chatter.Send(context.Background(), request, &domain.ChatOptions{Model: "test-model"})
	})

	if sendErr != nil {
		t.Fatalf("Expected no error, but got: %v", sendErr)
	}
	if got, want := string(printed), "ab\x1b[31mred\x1b[0m"; !strings.HasPrefix(got, want) {
		t.Errorf("printed %q, want prefix %q", got, want)
	}
	if got := session.GetLastMessage().Content; got != raw {
		t.Errorf("session content %q, want %q", got, raw)
	}
}

// captureStdout runs fn and returns the text that fn writes to stdout.
func captureStdout(t *testing.T, fn func()) []byte {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("failed to create pipe: %v", err)
	}
	oldStdout := os.Stdout
	os.Stdout = w
	defer func() { os.Stdout = oldStdout }()
	fn()
	w.Close()
	printed, _ := io.ReadAll(r)
	return printed
}

// panicVendor panics in SendStream and does not close the channel.
type panicVendor struct{ mockVendor }

func (panicVendor) SendStream(context.Context, []*chat.ChatCompletionMessage, *domain.ChatOptions, chan domain.StreamUpdate) error {
	panic("vendor broke")
}

func TestChatter_Send_VendorPanicBecomesError(t *testing.T) {
	chatter := &Chatter{db: fsdb.NewDb(t.TempDir()), Stream: true, vendor: &panicVendor{}, model: "test-model"}
	request := &domain.ChatRequest{Message: &chat.ChatCompletionMessage{Role: chat.ChatMessageRoleUser, Content: "hi"}}
	type result struct{ err error }
	done := make(chan result, 1)
	go func() {
		_, err := chatter.Send(context.Background(), request, &domain.ChatOptions{})
		done <- result{err}
	}()
	select {
	case r := <-done:
		if r.err == nil || !strings.Contains(r.err.Error(), "vendor broke") {
			t.Fatalf("err = %v, want the panic as an error", r.err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Send did not return after a vendor panic")
	}
}

// A quiet run does not print the new-session notice. The TUI uses Quiet.
func TestChatter_Send_QuietRunDoesNotAnnounceSession(t *testing.T) {
	for _, quiet := range []bool{false, true} {
		t.Run(fmt.Sprintf("quiet=%v", quiet), func(t *testing.T) {
			db := fsdb.NewDb(t.TempDir())
			if err := db.Sessions.Configure(); err != nil {
				t.Fatal(err)
			}
			chatter := &Chatter{db: db, vendor: &mockVendor{sendFunc: func(context.Context, []*chat.ChatCompletionMessage, *domain.ChatOptions) (string, error) {
				return "ok", nil
			}}, model: "test-model"}
			request := &domain.ChatRequest{SessionName: "new-session", Message: &chat.ChatCompletionMessage{Role: chat.ChatMessageRoleUser, Content: "hi"}}

			out := string(captureStdout(t, func() {
				if _, err := chatter.Send(context.Background(), request, &domain.ChatOptions{Quiet: quiet}); err != nil {
					t.Fatal(err)
				}
			}))
			if has := strings.Contains(out, "new-session"); has == quiet {
				t.Errorf("notice printed = %v with quiet = %v, output %q", has, quiet, out)
			}
		})
	}
}
