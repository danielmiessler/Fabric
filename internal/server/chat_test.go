package restapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/danielmiessler/fabric/internal/chat"
	"github.com/danielmiessler/fabric/internal/core"
	"github.com/danielmiessler/fabric/internal/domain"
	"github.com/danielmiessler/fabric/internal/plugins"
	"github.com/danielmiessler/fabric/internal/plugins/ai"
	"github.com/danielmiessler/fabric/internal/plugins/db/fsdb"
	"github.com/danielmiessler/fabric/internal/tools"
	"github.com/gin-gonic/gin"
)

func TestBuildPromptChatRequest_PreservesStrategyAndUserInput(t *testing.T) {
	prompt := PromptRequest{
		UserInput:    "user input",
		Vendor:       "TestVendor",
		Model:        "test-model",
		ContextName:  "ctx",
		PatternName:  "pattern",
		StrategyName: "strategy",
		SessionName:  "session",
		Variables: map[string]string{
			"topic": "pipelines",
		},
	}

	request := buildPromptChatRequest(prompt, "en")

	if request.Message == nil {
		t.Fatal("expected request message to be set")
	}
	if request.Message.Content != "user input" {
		t.Fatalf("expected user input to stay unchanged, got %q", request.Message.Content)
	}
	if request.StrategyName != "strategy" {
		t.Fatalf("expected strategy name to be preserved, got %q", request.StrategyName)
	}
	if request.PatternName != "pattern" {
		t.Fatalf("expected pattern name to be preserved, got %q", request.PatternName)
	}
	if request.ContextName != "ctx" {
		t.Fatalf("expected context name to be preserved, got %q", request.ContextName)
	}
	if request.SessionName != "session" {
		t.Fatalf("expected session name to be preserved, got %q", request.SessionName)
	}
	if request.Language != "en" {
		t.Fatalf("expected language to be preserved, got %q", request.Language)
	}
	if got := request.PatternVariables["topic"]; got != "pipelines" {
		t.Fatalf("expected variables to be preserved, got %q", got)
	}
}

func TestUnreportedSendError(t *testing.T) {
	patternErr := errors.New("could not get pattern write_essay: missing required variable: author_name")

	tests := []struct {
		name        string
		sendErr     error
		sawError    bool
		wantReport  bool
		wantContent string
	}{
		{
			// A pattern that needs a variable the request does not give fails
			// before Send starts to stream, so no error reached the client yet.
			// This is the only chance to tell the client about it.
			name:        "error before the stream reaches the client",
			sendErr:     patternErr,
			sawError:    false,
			wantReport:  true,
			wantContent: "Error: " + patternErr.Error(),
		},
		{
			// Send gives a stream error to the update channel and also returns
			// it. The client has it already, so a second report would show the
			// same failure twice.
			name:       "error during the stream is not sent again",
			sendErr:    errors.New("vendor stream failed"),
			sawError:   true,
			wantReport: false,
		},
		{
			name:       "no error and no report",
			sendErr:    nil,
			sawError:   false,
			wantReport: false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			sendErrChan := make(chan error, 1)
			if test.sendErr != nil {
				sendErrChan <- test.sendErr
			}

			response, ok := unreportedSendError(sendErrChan, test.sawError)

			if ok != test.wantReport {
				t.Fatalf("want report=%v, got %v", test.wantReport, ok)
			}
			if !test.wantReport {
				return
			}
			if response.Type != "error" {
				t.Errorf("want type %q, got %q", "error", response.Type)
			}
			if response.Content != test.wantContent {
				t.Errorf("want content %q, got %q", test.wantContent, response.Content)
			}
		})
	}
}

// An empty channel must not block the response, which the client waits for.
func TestUnreportedSendErrorWithEmptyChannel(t *testing.T) {
	if _, ok := unreportedSendError(make(chan error, 1), false); ok {
		t.Error("want no report from an empty channel")
	}
}

type serverTestVendor struct {
	name    string
	models  []string
	gotOpts *domain.ChatOptions // the options of the last Send or SendStream call
}

func (m *serverTestVendor) GetName() string                              { return m.name }
func (m *serverTestVendor) GetSetupDescription() string                  { return m.name }
func (m *serverTestVendor) IsConfigured() bool                           { return true }
func (m *serverTestVendor) Configure() error                             { return nil }
func (m *serverTestVendor) Setup() error                                 { return nil }
func (m *serverTestVendor) SetupFillEnvFileContent(*bytes.Buffer)        {}
func (m *serverTestVendor) ListModels(context.Context) ([]string, error) { return m.models, nil }
func (m *serverTestVendor) SendStream(_ context.Context, _ []*chat.ChatCompletionMessage, opts *domain.ChatOptions, _ chan domain.StreamUpdate) error {
	m.gotOpts = opts
	return nil
}
func (m *serverTestVendor) Send(_ context.Context, _ []*chat.ChatCompletionMessage, opts *domain.ChatOptions) (string, error) {
	m.gotOpts = opts
	return "", nil
}
func (m *serverTestVendor) NeedsRawMode(string) bool { return false }

// HandleChat calls CloseNotify, which httptest.ResponseRecorder does not have.
type closeNotifierRecorder struct {
	*httptest.ResponseRecorder
	closeCh chan bool
}

func (r *closeNotifierRecorder) CloseNotify() <-chan bool {
	return r.closeCh
}

// postChat sends body to POST /chat on a handler that knows only vendor ("TestVendor", "test-model").
func postChat(t *testing.T, db *fsdb.Db, vendor ai.Vendor, body string) *closeNotifierRecorder {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	gin.SetMode(gin.TestMode)

	vm := ai.NewVendorsManager()
	vm.AddVendors(vendor)
	registry := &core.PluginRegistry{
		Db:            db,
		VendorManager: vm,
		Defaults: &tools.Defaults{
			PluginBase:         &plugins.PluginBase{},
			Vendor:             &plugins.Setting{Value: "TestVendor"},
			Model:              &plugins.SetupQuestion{Setting: &plugins.Setting{Value: "test-model"}},
			ModelContextLength: &plugins.SetupQuestion{Setting: &plugins.Setting{Value: "0"}},
		},
	}

	router := gin.New()
	NewChatHandler(router, registry, db)

	req := httptest.NewRequest(http.MethodPost, "/chat", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp := &closeNotifierRecorder{
		ResponseRecorder: httptest.NewRecorder(),
		closeCh:          make(chan bool, 1),
	}
	router.ServeHTTP(resp, req)
	return resp
}

// A strategy that does not exist makes Send fail before the stream starts.
// The client must get an error event and no complete event (#2100).
func TestHandleChat_InvalidStrategyEmitsErrorAndSkipsComplete(t *testing.T) {
	vendor := &serverTestVendor{name: "TestVendor", models: []string{"test-model"}}
	body := `{"prompts":[{"userInput":"hello","vendor":"TestVendor","model":"test-model","strategyName":"missing-strategy"}]}`

	resp := postChat(t, fsdb.NewDb(t.TempDir()), vendor, body)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d with body %q", resp.Code, resp.Body.String())
	}
	if got := resp.Header().Get("Content-Type"); got != "text/event-stream" {
		t.Fatalf("expected Content-Type text/event-stream, got %q", got)
	}

	responseBody := resp.Body.String()
	if !strings.Contains(responseBody, `"type":"error"`) {
		t.Fatalf("expected SSE error event for missing strategy, got body %q", responseBody)
	}
	if strings.Contains(responseBody, `"type":"complete"`) {
		t.Fatalf("expected no complete SSE event for missing strategy, got body %q", responseBody)
	}
}

// streamTestVendor sends one content update and closes the channel, as a
// real vendor does.
type streamTestVendor struct{ serverTestVendor }

func (m *streamTestVendor) SendStream(_ context.Context, _ []*chat.ChatCompletionMessage, opts *domain.ChatOptions, ch chan domain.StreamUpdate) error {
	defer close(ch)
	m.gotOpts = opts
	ch <- domain.StreamUpdate{Type: domain.StreamTypeContent, Content: "reply"}
	return nil
}

// A session file with a JSON null entry must not stop the server. The
// /chat request must complete in the normal way.
func TestHandleChat_SessionWithNullMessage(t *testing.T) {
	db := fsdb.NewDb(t.TempDir())
	if err := os.MkdirAll(db.Sessions.Dir, 0o755); err != nil {
		t.Fatal(err)
	}
	sessionFile := filepath.Join(db.Sessions.Dir, "nulls.json")
	if err := os.WriteFile(sessionFile, []byte(`[null,{"role":"user","content":"earlier"},null]`), 0o644); err != nil {
		t.Fatal(err)
	}
	vendor := &streamTestVendor{serverTestVendor{name: "TestVendor", models: []string{"test-model"}}}
	body := `{"prompts":[{"userInput":"hello","vendor":"TestVendor","model":"test-model","sessionName":"nulls"}]}`

	resp := postChat(t, db, vendor, body)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d with body %q", resp.Code, resp.Body.String())
	}
	got := resp.Body.String()
	if !strings.Contains(got, `"content":"reply"`) || !strings.Contains(got, `"type":"complete"`) {
		t.Fatalf("expected the reply and a complete event, got body %q", got)
	}
	if strings.Contains(got, `"type":"error"`) {
		t.Fatalf("expected no error event, got body %q", got)
	}
}

// The REST body must reach the vendor with maxTokens, seed, and raw set.
func TestHandleChat_ForwardsMaxTokensSeedAndRaw(t *testing.T) {
	vendor := &streamTestVendor{serverTestVendor{name: "TestVendor", models: []string{"test-model"}}}
	body := `{"prompts":[{"userInput":"hello","vendor":"TestVendor","model":"test-model"}],"maxTokens":123,"seed":42,"raw":true}`

	resp := postChat(t, fsdb.NewDb(t.TempDir()), vendor, body)

	if resp.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d with body %q", resp.Code, resp.Body.String())
	}
	if vendor.gotOpts == nil {
		t.Fatalf("vendor was not called, body %q", resp.Body.String())
	}
	if vendor.gotOpts.MaxTokens != 123 || vendor.gotOpts.Seed != 42 || !vendor.gotOpts.Raw {
		t.Errorf("vendor got MaxTokens=%d Seed=%d Raw=%v, want 123 42 true", vendor.gotOpts.MaxTokens, vendor.gotOpts.Seed, vendor.gotOpts.Raw)
	}
}

// docs/rest-api.md gives 0.7 and 0.9 as the defaults of temperature and topP.
func TestHandleChat_SamplingDefaults(t *testing.T) {
	for name, tc := range map[string]struct {
		options     string
		temperature float64
		topP        float64
	}{
		"not in the body": {"", domain.DefaultTemperature, domain.DefaultTopP},
		"only one set":    {`,"temperature":0.2`, 0.2, domain.DefaultTopP},
		"set to zero":     {`,"temperature":0,"topP":0`, 0, 0},
	} {
		t.Run(name, func(t *testing.T) {
			vendor := &streamTestVendor{serverTestVendor{name: "TestVendor", models: []string{"test-model"}}}
			body := `{"prompts":[{"userInput":"hello","vendor":"TestVendor","model":"test-model"}]` + tc.options + `}`

			resp := postChat(t, fsdb.NewDb(t.TempDir()), vendor, body)

			if vendor.gotOpts == nil {
				t.Fatalf("vendor was not called, body %q", resp.Body.String())
			}
			if vendor.gotOpts.Temperature != tc.temperature || vendor.gotOpts.TopP != tc.topP {
				t.Errorf("vendor got Temperature=%v TopP=%v, want %v %v", vendor.gotOpts.Temperature, vendor.gotOpts.TopP, tc.temperature, tc.topP)
			}
		})
	}
}

func TestBuildPromptChatOptions_PassesMaxTokensSeedAndRaw(t *testing.T) {
	var request ChatRequest
	// ChatOptions has no JSON tags, so encoding/json matches the keys without regard to case.
	body := `{"prompts":[{"model":"m"}],"temperature":0.5,"maxTokens":123,"seed":42,"raw":true}`
	if err := json.Unmarshal([]byte(body), &request); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	opts := buildPromptChatOptions(request.Prompts[0], request, nil)

	if opts.MaxTokens != 123 {
		t.Errorf("MaxTokens = %d, want 123", opts.MaxTokens)
	}
	if opts.Seed != 42 {
		t.Errorf("Seed = %d, want 42", opts.Seed)
	}
	if !opts.Raw {
		t.Error("Raw = false, want true")
	}
	if opts.Temperature != 0.5 {
		t.Errorf("Temperature = %v, want 0.5", opts.Temperature)
	}
	if opts.Model != "m" {
		t.Errorf("Model = %q, want m", opts.Model)
	}
	if !opts.Quiet {
		t.Error("Quiet = false, want true")
	}
}
