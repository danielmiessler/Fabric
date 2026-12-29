package anthropic

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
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
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		events := []string{
			`event: message_start` + "\n" + `data: {"type":"message_start","message":{"id":"msg_1","type":"message","role":"assistant","model":"claude-sonnet-5-5","content":[],"stop_reason":null,"stop_sequence":null,"usage":{"input_tokens":5,"output_tokens":1}}}`,
			`event: content_block_start` + "\n" + `data: {"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}`,
			`event: content_block_delta` + "\n" + `data: {"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"Hel"}}`,
			`event: content_block_delta` + "\n" + `data: {"type":"content_block_delta","index":0,"delta":{"type":"citations_delta","citation":{"type":"web_search_result_location","url":"https://a.example","title":"A","cited_text":"","encrypted_index":"x"}}}`,
			`event: error` + "\n" + `data: {"type":"error","error":{"type":"overloaded_error","message":"Overloaded"}}`,
		}
		fmt.Fprint(w, strings.Join(events, "\n\n")+"\n\n")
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
	if !strings.Contains(err.Error(), "Overloaded") {
		t.Errorf("expected the error to name the cause, got %v", err)
	}

	var got string
	for update := range channel {
		got += update.Content
	}
	if got != "Hel" {
		t.Errorf("expected the text streamed before the error, got %q", got)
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
