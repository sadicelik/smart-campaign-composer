package llm

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// sseServer replies with a minimal Messages stream whose text is split into deltas.
func sseServer(t *testing.T, deltas []string, stopReason string, body *map[string]any) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		json.Unmarshal(raw, body)
		w.Header().Set("Content-Type", "text/event-stream")
		ev := func(name, data string) { fmt.Fprintf(w, "event: %s\ndata: %s\n\n", name, data) }
		ev("message_start", `{"type":"message_start","message":{"id":"msg_1","type":"message","role":"assistant","model":"claude-opus-5-5","content":[],"stop_reason":null,"usage":{"input_tokens":10,"output_tokens":0}}}`)
		ev("content_block_start", `{"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}`)
		for _, d := range deltas {
			b, _ := json.Marshal(d)
			ev("content_block_delta", `{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":`+string(b)+`}}`)
		}
		ev("content_block_stop", `{"type":"content_block_stop","index":0}`)
		ev("message_delta", `{"type":"message_delta","delta":{"stop_reason":"`+stopReason+`"},"usage":{"output_tokens":5}}`)
		ev("message_stop", `{"type":"message_stop"}`)
	}))
}

func TestClaudeStreamsStructuredJSON(t *testing.T) {
	var body map[string]any
	srv := sseServer(t, []string{`{"a":`, `1}`}, "end_turn", &body)
	defer srv.Close()

	c := NewClaude("test-key", "claude-opus-5-5", srv.URL)
	var got []string
	text, err := c.Complete(context.Background(), Request{
		Kind: "rule", System: "sys", Schema: json.RawMessage(`{"type":"object"}`),
		Turns: []Turn{{Role: "user", Text: "brief"}, {Role: "assistant", Text: "{}"}, {Role: "user", Text: "fix"}},
	}, func(s string) { got = append(got, s) })
	if err != nil {
		t.Fatal(err)
	}
	if text != `{"a":1}` || strings.Join(got, "|") != `{"a":|1}` {
		t.Fatalf("text=%q deltas=%q", text, got)
	}
	if body["model"] != "claude-opus-5-5" || body["stream"] != true {
		t.Fatalf("model/stream wrong: %v %v", body["model"], body["stream"])
	}
	oc, _ := body["output_config"].(map[string]any)
	format, _ := oc["format"].(map[string]any)
	if format["type"] != "json_schema" || format["schema"] == nil || oc["effort"] != "low" {
		t.Fatalf("output_config = %v", oc)
	}
	if body["fallbacks"] != "default" {
		t.Fatalf("fallbacks = %v", body["fallbacks"])
	}
	if msgs, _ := body["messages"].([]any); len(msgs) != 3 {
		t.Fatalf("messages = %v", body["messages"])
	}
}

func TestClaudeRefusal(t *testing.T) {
	var body map[string]any
	srv := sseServer(t, nil, "refusal", &body)
	defer srv.Close()
	_, err := NewClaude("k", "claude-opus-5-5", srv.URL).Complete(context.Background(), Request{Schema: json.RawMessage(`{}`)}, nil)
	if !errors.Is(err, ErrRefused) {
		t.Fatalf("err = %v, want ErrRefused", err)
	}
}

func TestClaudeTruncated(t *testing.T) {
	var body map[string]any
	srv := sseServer(t, []string{`{"a":`}, "max_tokens", &body)
	defer srv.Close()
	_, err := NewClaude("k", "claude-opus-5-5", srv.URL).Complete(context.Background(), Request{Schema: json.RawMessage(`{}`)}, nil)
	if !errors.Is(err, ErrTruncated) {
		t.Fatalf("err = %v, want ErrTruncated", err)
	}
}
