package llm

import (
	"context"
	"encoding/json"
	"fmt"

	anthropic "github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
)

// Claude streams structured JSON from the Messages API. Thinking is left at the
// model default (adaptive); effort is low because outputs are short.
type Claude struct {
	client anthropic.Client
	model  string
}

// NewClaude builds the client; baseURL is empty in production and an httptest URL in tests.
func NewClaude(apiKey, model, baseURL string) *Claude {
	opts := []option.RequestOption{option.WithAPIKey(apiKey)}
	if baseURL != "" {
		opts = append(opts, option.WithBaseURL(baseURL))
	}
	return &Claude{client: anthropic.NewClient(opts...), model: model}
}

func (c *Claude) Name() string { return "claude:" + c.model }

func (c *Claude) Complete(ctx context.Context, req Request, onDelta func(string)) (string, error) {
	var schema map[string]any
	if err := json.Unmarshal(req.Schema, &schema); err != nil {
		return "", fmt.Errorf("llm: bad schema: %w", err)
	}
	msgs := make([]anthropic.BetaMessageParam, 0, len(req.Turns))
	for _, t := range req.Turns {
		block := anthropic.NewBetaTextBlock(t.Text)
		if t.Role == "assistant" {
			msgs = append(msgs, anthropic.BetaMessageParam{OfAssistant: &anthropic.BetaAssistantMessageParam{Content: []anthropic.BetaContentBlockParamUnion{block}}})
		} else {
			msgs = append(msgs, anthropic.NewBetaUserMessage(block))
		}
	}
	params := anthropic.BetaMessageNewParams{
		Model:     anthropic.Model(c.model),
		MaxTokens: 16000,
		System:    []anthropic.BetaTextBlockParam{{Text: req.System}},
		Messages:  msgs,
		OutputConfig: anthropic.BetaOutputConfigParam{
			Effort: anthropic.BetaOutputConfigEffortLow,
			Format: anthropic.BetaJSONOutputFormatParam{Schema: schema},
		},
		// Server-side fallback: a safety-classifier refusal is re-served by another model.
		Fallbacks: anthropic.BetaFallbacksParamOfDefault(),
		Betas:     []anthropic.AnthropicBeta{anthropic.AnthropicBetaServerSideFallback2026_07_01},
	}

	stream := c.client.Beta.Messages.NewStreaming(ctx, params)
	defer stream.Close()
	msg := anthropic.BetaMessage{}
	for stream.Next() {
		ev := stream.Current()
		if err := msg.Accumulate(ev); err != nil {
			return "", err
		}
		if d := ev.AsContentBlockDelta(); ev.Type == "content_block_delta" && d.Delta.Type == "text_delta" && onDelta != nil {
			onDelta(d.Delta.Text)
		}
	}
	if err := stream.Err(); err != nil {
		return "", fmt.Errorf("llm: %w", err)
	}
	switch msg.StopReason {
	case "refusal":
		return "", ErrRefused
	case "max_tokens":
		return "", ErrTruncated
	}
	var text string
	for _, b := range msg.Content {
		if b.Type == "text" {
			text += b.Text
		}
	}
	return text, nil
}
