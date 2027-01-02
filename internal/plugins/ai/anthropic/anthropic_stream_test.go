package anthropic

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/danielmiessler/fabric/internal/chat"
	"github.com/danielmiessler/fabric/internal/domain"
)

// An error event in the middle of a stream must come back as the error of
// SendStream, as it does for the other vendors, so that the command fails
// instead of printing a cut-off answer and exiting with status 0. The cut-off
// answer gets no sources section.
func TestSendStream_ReturnsMidStreamError(t *testing.T) {
	testInterruptedStream(t, `event: error`+"\n"+`data: {"type":"error","error":{"type":"overloaded_error","message":"Overloaded"}}`, "Overloaded")
}

func TestSendStream_UnexpectedEOF(t *testing.T) {
	testInterruptedStream(t, "", io.ErrUnexpectedEOF.Error())
}

func testInterruptedStream(t *testing.T, lastEvent, wantError string) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		events := []string{
			`event: message_start` + "\n" + `data: {"type":"message_start","message":{"id":"msg_1","type":"message","role":"assistant","model":"claude-sonnet-5-5","content":[],"stop_reason":null,"stop_sequence":null,"usage":{"input_tokens":5,"output_tokens":1}}}`,
			`event: content_block_start` + "\n" + `data: {"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}`,
			`event: content_block_delta` + "\n" + `data: {"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"Hel"}}`,
			`event: content_block_delta` + "\n" + `data: {"type":"content_block_delta","index":0,"delta":{"type":"citations_delta","citation":{"type":"web_search_result_location","url":"https://a.example","title":"A","cited_text":"","encrypted_index":"x"}}}`,
		}
		if lastEvent != "" {
			events = append(events, lastEvent)
		}
		fmt.Fprint(w, strings.Join(events, "\n\n")+"\n\n")
	}))
	defer server.Close()

	transport := &trackingTransport{base: &http.Transport{Proxy: nil}}
	client := &Client{
		maxTokens: 4096,
		client: anthropic.NewClient(
			option.WithBaseURL(server.URL),
			option.WithAPIKey("test-key"),
			option.WithMaxRetries(0),
			option.WithHTTPClient(&http.Client{Transport: transport}),
		),
	}

	channel := make(chan domain.StreamUpdate, 16)
	err := client.SendStream(
		context.Background(),
		[]*chat.ChatCompletionMessage{{Role: chat.ChatMessageRoleUser, Content: "hi"}},
		&domain.ChatOptions{Model: "claude-sonnet-5-5", Temperature: domain.DefaultTemperature, TopP: domain.DefaultTopP},
		channel,
	)

	if err == nil {
		t.Fatal("expected the stream error to be returned, got nil")
	}
	if !strings.Contains(err.Error(), wantError) {
		t.Errorf("expected the error to name the cause, got %v", err)
	}

	var got string
	var usageCount int
	for update := range channel {
		switch update.Type {
		case domain.StreamTypeContent:
			got += update.Content
		case domain.StreamTypeUsage:
			usageCount++
		}
	}
	if got != "Hel" {
		t.Errorf("expected the text streamed before the error, got %q", got)
	}
	if usageCount != 0 {
		t.Errorf("expected no usage update on mid-stream error, got %d", usageCount)
	}
	if len(transport.bodies) != 1 || !transport.bodies[0].closed.Load() {
		t.Errorf("expected mid-stream error response body to be closed (bodies=%d)", len(transport.bodies))
	}
}

// The sources of a web search must come at the end of the reply, one time each,
// with and without streaming. In a stream, each citation is a separate event.
func TestSendAndSendStream_WebSearchSources(t *testing.T) {
	const (
		citationA = `{"type":"web_search_result_location","url":"https://a.example","title":"A","cited_text":"first quote","encrypted_index":"x"}`
		againA    = `{"type":"web_search_result_location","url":"https://a.example","title":"A","cited_text":"second quote","encrypted_index":"y"}`
		citationB = `{"type":"web_search_result_location","url":"https://b.example","title":"B","cited_text":"","encrypted_index":"z"}`
		want      = "One. Two.\n\n## Sources\n\n- [A](https://a.example) - \"first quote\"\n- [B](https://b.example)"
	)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var request struct{ Stream bool }
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			t.Error(err)
		}
		if !request.Stream {
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprintf(w, `{"id":"msg_1","type":"message","role":"assistant","model":"claude-sonnet-5-5","content":[{"type":"text","text":"One.","citations":[%s]},{"type":"text","text":" Two.","citations":[%s,%s]}],"stop_reason":"end_turn","stop_sequence":null,"usage":{"input_tokens":5,"output_tokens":9}}`, citationA, againA, citationB)
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		for _, data := range []string{
			`{"type":"message_start","message":{"id":"msg_1","type":"message","role":"assistant","model":"claude-sonnet-5-5","content":[],"stop_reason":null,"stop_sequence":null,"usage":{"input_tokens":5,"output_tokens":1}}}`,
			`{"type":"content_block_start","index":0,"content_block":{"type":"text","text":"","citations":[]}}`,
			`{"type":"content_block_delta","index":0,"delta":{"type":"citations_delta","citation":` + citationA + `}}`,
			`{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"One."}}`,
			`{"type":"content_block_stop","index":0}`,
			`{"type":"content_block_start","index":1,"content_block":{"type":"text","text":"","citations":[]}}`,
			`{"type":"content_block_delta","index":1,"delta":{"type":"text_delta","text":" Two."}}`,
			`{"type":"content_block_delta","index":1,"delta":{"type":"citations_delta","citation":` + againA + `}}`,
			`{"type":"content_block_delta","index":1,"delta":{"type":"citations_delta","citation":` + citationB + `}}`,
			`{"type":"content_block_stop","index":1}`,
			`{"type":"message_delta","delta":{"stop_reason":"end_turn","stop_sequence":null},"usage":{"output_tokens":9}}`,
			`{"type":"message_stop"}`,
		} {
			var event struct{ Type string }
			if err := json.Unmarshal([]byte(data), &event); err != nil {
				t.Errorf("bad test event %s: %v", data, err)
			}
			fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event.Type, data)
		}
	}))
	defer server.Close()

	client := &Client{
		maxTokens: 4096,
		client: anthropic.NewClient(
			option.WithBaseURL(server.URL),
			option.WithAPIKey("test-key"),
			option.WithMaxRetries(0),
		),
	}
	msgs := []*chat.ChatCompletionMessage{{Role: chat.ChatMessageRoleUser, Content: "hi"}}
	opts := &domain.ChatOptions{Model: "claude-sonnet-5-5", Temperature: domain.DefaultTemperature, TopP: domain.DefaultTopP, Search: true}

	got, err := client.Send(context.Background(), msgs, opts)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Errorf("Send: got %q, want %q", got, want)
	}

	channel := make(chan domain.StreamUpdate, 16)
	if err := client.SendStream(context.Background(), msgs, opts, channel); err != nil {
		t.Fatal(err)
	}
	got = ""
	for update := range channel {
		got += update.Content
	}
	if got != want {
		t.Errorf("SendStream: got %q, want %q", got, want)
	}
}

type trackingReadCloser struct {
	io.ReadCloser
	closed atomic.Bool
}

func (r *trackingReadCloser) Close() error {
	r.closed.Store(true)
	return r.ReadCloser.Close()
}

type trackingTransport struct {
	base   http.RoundTripper
	bodies []*trackingReadCloser
}

func (t *trackingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	resp, err := t.base.RoundTrip(req)
	if err != nil || resp == nil || resp.Body == nil {
		return resp, err
	}
	tracked := &trackingReadCloser{ReadCloser: resp.Body}
	t.bodies = append(t.bodies, tracked)
	resp.Body = tracked
	return resp, nil
}

func TestSendStream_CombinesUsageAndClosesStream(t *testing.T) {
	tests := []struct {
		name       string
		events     []string
		wantText   string
		wantUsage  domain.UsageMetadata
		modelBetas map[string][]string
		failBeta   bool
	}{
		{
			name: "combines input tokens from message_start with output tokens from message_delta",
			events: []string{
				`event: message_start` + "\n" + `data: {"type":"message_start","message":{"id":"msg_1","type":"message","role":"assistant","model":"claude-sonnet-5-5","content":[],"stop_reason":null,"stop_sequence":null,"usage":{"input_tokens":5,"output_tokens":1}}}`,
				`event: content_block_start` + "\n" + `data: {"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}`,
				`event: content_block_delta` + "\n" + `data: {"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"Hello"}}`,
				`event: content_block_stop` + "\n" + `data: {"type":"content_block_stop","index":0}`,
				`event: message_delta` + "\n" + `data: {"type":"message_delta","delta":{"stop_reason":"end_turn","stop_sequence":null},"usage":{"output_tokens":9}}`,
				`event: message_stop` + "\n" + `data: {"type":"message_stop"}`,
			},
			wantText:  "Hello",
			wantUsage: domain.UsageMetadata{InputTokens: 5, OutputTokens: 9, TotalTokens: 14},
		},
		{
			name: "uses updated cumulative input_tokens when message_delta reports non-zero input_tokens",
			events: []string{
				`event: message_start` + "\n" + `data: {"type":"message_start","message":{"id":"msg_2","type":"message","role":"assistant","model":"claude-sonnet-5-5","content":[],"stop_reason":null,"stop_sequence":null,"usage":{"input_tokens":5,"output_tokens":1}}}`,
				`event: content_block_delta` + "\n" + `data: {"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"Done"}}`,
				`event: message_delta` + "\n" + `data: {"type":"message_delta","delta":{"stop_reason":"end_turn","stop_sequence":null},"usage":{"input_tokens":42,"output_tokens":18}}`,
				`event: message_stop` + "\n" + `data: {"type":"message_stop"}`,
			},
			wantText:  "Done",
			wantUsage: domain.UsageMetadata{InputTokens: 42, OutputTokens: 18, TotalTokens: 60},
		},
		{
			name: "keeps message_start input_tokens when message_delta sends zero input_tokens",
			events: []string{
				`event: message_start` + "\n" + `data: {"type":"message_start","message":{"id":"msg_3","type":"message","role":"assistant","model":"claude-sonnet-5-5","content":[],"stop_reason":null,"stop_sequence":null,"usage":{"input_tokens":12,"output_tokens":1}}}`,
				`event: content_block_delta` + "\n" + `data: {"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"OK"}}`,
				`event: message_delta` + "\n" + `data: {"type":"message_delta","delta":{"stop_reason":"end_turn","stop_sequence":null},"usage":{"input_tokens":0,"output_tokens":7}}`,
				`event: message_stop` + "\n" + `data: {"type":"message_stop"}`,
			},
			wantText:  "OK",
			wantUsage: domain.UsageMetadata{InputTokens: 12, OutputTokens: 7, TotalTokens: 19},
		},
		{
			name: "closes stream after beta retry fallback",
			events: []string{
				`event: message_start` + "\n" + `data: {"type":"message_start","message":{"id":"msg_4","type":"message","role":"assistant","model":"claude-sonnet-5-5","content":[],"stop_reason":null,"stop_sequence":null,"usage":{"input_tokens":10,"output_tokens":1}}}`,
				`event: content_block_delta` + "\n" + `data: {"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"Retry"}}`,
				`event: message_delta` + "\n" + `data: {"type":"message_delta","delta":{"stop_reason":"end_turn","stop_sequence":null},"usage":{"output_tokens":4}}`,
				`event: message_stop` + "\n" + `data: {"type":"message_stop"}`,
			},
			wantText:   "Retry",
			wantUsage:  domain.UsageMetadata{InputTokens: 10, OutputTokens: 4, TotalTokens: 14},
			modelBetas: map[string][]string{"claude-sonnet-5-5": {"context-1m-2025-08-07"}},
			failBeta:   true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if tc.failBeta && r.Header.Get("anthropic-beta") != "" {
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(http.StatusBadRequest)
					fmt.Fprint(w, `{"type":"error","error":{"type":"invalid_request_error","message":"beta not supported"}}`)
					return
				}
				w.Header().Set("Content-Type", "text/event-stream")
				fmt.Fprint(w, strings.Join(tc.events, "\n\n")+"\n\n")
			}))
			defer server.Close()

			transport := &trackingTransport{base: &http.Transport{Proxy: nil}}
			client := &Client{
				maxTokens:  4096,
				modelBetas: tc.modelBetas,
				client: anthropic.NewClient(
					option.WithBaseURL(server.URL),
					option.WithAPIKey("test-key"),
					option.WithMaxRetries(0),
					option.WithHTTPClient(&http.Client{Transport: transport}),
				),
			}

			channel := make(chan domain.StreamUpdate, 16)
			err := client.SendStream(
				context.Background(),
				[]*chat.ChatCompletionMessage{{Role: chat.ChatMessageRoleUser, Content: "hi"}},
				&domain.ChatOptions{Model: "claude-sonnet-5-5", Temperature: domain.DefaultTemperature, TopP: domain.DefaultTopP},
				channel,
			)
			if err != nil {
				t.Fatalf("SendStream returned error: %v", err)
			}

			var text strings.Builder
			var usages []domain.UsageMetadata
			var usageBeforeContent bool
			var sawContent bool
			for update := range channel {
				switch update.Type {
				case domain.StreamTypeContent:
					sawContent = true
					text.WriteString(update.Content)
				case domain.StreamTypeUsage:
					if !sawContent {
						usageBeforeContent = true
					}
					if update.Usage != nil {
						usages = append(usages, *update.Usage)
					}
				}
			}

			if text.String() != tc.wantText {
				t.Errorf("text = %q, want %q", text.String(), tc.wantText)
			}
			if usageBeforeContent {
				t.Errorf("usage update was emitted before content deltas")
			}
			if len(usages) != 1 {
				t.Errorf("got %d usage updates (%+v), want 1", len(usages), usages)
			} else if usages[0] != tc.wantUsage {
				t.Errorf("usage = %+v, want %+v", usages[0], tc.wantUsage)
			}
			wantBodies := 1
			if tc.failBeta {
				wantBodies = 2
			}
			if len(transport.bodies) != wantBodies {
				t.Fatalf("got %d HTTP response bodies, want %d", len(transport.bodies), wantBodies)
			}
			for i, b := range transport.bodies {
				if !b.closed.Load() {
					t.Errorf("response body #%d was not closed", i)
				}
			}
		})
	}
}
