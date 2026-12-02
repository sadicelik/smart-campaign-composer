// Package llm hides the model behind one small interface so the rest of the
// app (and every test) can run on the scripted Fake without an API key.
package llm

import (
	"context"
	"encoding/json"
	"errors"
)

type Turn struct {
	Role string // "user" | "assistant"
	Text string
}

type Request struct {
	Kind   string // "rule" | "content" | "variant"
	System string
	Turns  []Turn
	Schema json.RawMessage // JSON Schema the output must follow
}

var (
	ErrRefused   = errors.New("llm: model refused the request")
	ErrTruncated = errors.New("llm: output hit max_tokens")
)

type LLM interface {
	// Complete returns the full JSON text; onDelta (may be nil) receives text as it streams.
	Complete(ctx context.Context, req Request, onDelta func(string)) (string, error)
	Name() string
}
