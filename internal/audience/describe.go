package audience

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// eventWords: what someone did, and the form after "did not".
var eventWords = map[string][2]string{
	"cart_add":     {"added to cart", "add to cart"},
	"purchase":     {"purchased", "purchase"},
	"product_view": {"viewed a product", "view a product"},
}

var langNames = map[string]string{"tr": "Turkish", "en": "English", "de": "German"}

var opWords = map[string]string{"eq": "is", "in": "is one of", "gte": "is at least", "lte": "is at most", "between": "is between"}

// Describe renders a validated rule as plain-English lines for the UI.
func Describe(r Rule) []string {
	var out []string
	for _, c := range r.Conditions {
		if c.Event != "" {
			w, ok := eventWords[c.Event]
			if !ok {
				w = [2]string{c.Event, c.Event}
			}
			phrase := w[0]
			if c.Op == "did_not" {
				phrase = "did not " + w[1]
			}
			out = append(out, fmt.Sprintf("%s in the last %d days", phrase, c.WithinDays))
			continue
		}
		var v any
		json.Unmarshal(c.Value, &v)
		val := fmt.Sprint(v)
		if list, ok := v.([]any); ok {
			parts := make([]string, len(list))
			for i, x := range list {
				parts[i] = fmt.Sprint(x)
				if c.Field == "language" {
					parts[i] = langNames[parts[i]]
				}
			}
			sep := ", "
			if c.Op == "between" {
				sep = " and "
			}
			val = strings.Join(parts, sep)
		}
		if c.Field == "language" && c.Op == "eq" {
			val = langNames[val]
		}
		out = append(out, fmt.Sprintf("%s %s %s", c.Field, opWords[c.Op], val))
	}
	return append(out, "channels: "+strings.Join(r.Channels, ", "))
}

// Schema is the JSON Schema the LLM must follow, built from the same whitelist as Validate.
func Schema() json.RawMessage {
	var ops []string
	for _, f := range []string{"city", "age", "language"} {
		ops = append(ops, FieldOps[f]...)
	}
	s := map[string]any{
		"type":                 "object",
		"additionalProperties": false,
		"required":             []string{"conditions", "channels", "unsupported"},
		"properties": map[string]any{
			"conditions": map[string]any{
				"type": "array",
				"items": map[string]any{"anyOf": []any{
					map[string]any{
						"type": "object", "additionalProperties": false,
						"required": []string{"field", "op", "value"},
						"properties": map[string]any{
							"field": map[string]any{"type": "string", "enum": slices.Sorted(maps.Keys(FieldOps))},
							"op":    map[string]any{"type": "string", "enum": ops},
							"value": map[string]any{"anyOf": []any{
								map[string]any{"type": "string"},
								map[string]any{"type": "integer"},
								map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
								map[string]any{"type": "array", "items": map[string]any{"type": "integer"}},
							}},
						},
					},
					map[string]any{
						"type": "object", "additionalProperties": false,
						"required": []string{"event", "op", "within_days"},
						"properties": map[string]any{
							"event":       map[string]any{"type": "string", "enum": Events},
							"op":          map[string]any{"type": "string", "enum": EventOps},
							"within_days": map[string]any{"type": "integer"},
						},
					},
				}},
			},
			"channels":    map[string]any{"type": "array", "items": map[string]any{"type": "string", "enum": Channels}},
			"unsupported": map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
		},
	}
	b, _ := json.Marshal(s)
	return b
}
