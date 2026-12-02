package compose

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	"github.com/sadicelik/smart-campaign-composer/internal/llm"
)

// TestClaudeLive runs the sample brief against the real API. Skipped without a key.
func TestClaudeLive(t *testing.T) {
	key := os.Getenv("ANTHROPIC_API_KEY")
	if key == "" {
		t.Skip("ANTHROPIC_API_KEY not set")
	}
	model := os.Getenv("ANTHROPIC_MODEL")
	if model == "" {
		model = "claude-opus-5-5"
	}
	g := Generator{LLM: llm.NewClaude(key, model, "")}
	r, _, err := g.Rule(context.Background(), brief)
	if err != nil {
		t.Fatal(err)
	}
	var city string
	for _, c := range r.Conditions {
		if c.Field == "city" {
			json.Unmarshal(c.Value, &city)
		}
	}
	if city != "İstanbul" {
		t.Fatalf("city = %q, rule = %+v", city, r)
	}
	if _, err := g.Content(context.Background(), brief, r, []string{"en", "tr"}, longest, nil); err != nil {
		t.Fatal(err)
	}
}
