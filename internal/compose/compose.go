// Package compose turns a brief into a validated rule and validated content.
// Every LLM answer is parsed strictly and validated; failures are sent back to
// the model as a repair request at most MaxRepairs times.
package compose

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"text/template"
	"unicode"
	"unicode/utf8"

	"github.com/sadicelik/smart-campaign-composer/internal/audience"
	"github.com/sadicelik/smart-campaign-composer/internal/content"
	"github.com/sadicelik/smart-campaign-composer/internal/llm"
)

const MaxRepairs = 2

//go:embed prompts/*.tmpl
var promptFS embed.FS

var prompts = template.Must(template.ParseFS(promptFS, "prompts/*.tmpl"))

type ValidationError struct{ Errors []audience.FieldError }

func (e *ValidationError) Error() string {
	return fmt.Sprintf("LLM output still invalid after %d repairs: %v", MaxRepairs, e.Errors)
}

// UnsupportedError means the brief asks for an audience the rule language cannot express.
type UnsupportedError struct{ Parts []string }

func (e *UnsupportedError) Error() string {
	return "brief has unsupported parts: " + strings.Join(e.Parts, "; ")
}

type Generator struct{ LLM llm.LLM }

// MaxName caps a campaign name, as for segment and template names.
const MaxName = 60

// Rule turns the brief into an audience rule, and proposes a short campaign name with it.
func (g Generator) Rule(ctx context.Context, brief string) (audience.Rule, string, error) {
	var out struct {
		audience.Rule
		Name string `json:"name"`
	}
	system := render("rule.tmpl", map[string]any{
		"MinAge": audience.MinAge, "MaxAge": audience.MaxAge,
		"MinDays": audience.MinDays, "MaxDays": audience.MaxDays,
		"Events": audience.Events, "Channels": audience.Channels, "MaxName": MaxName,
	})
	req := llm.Request{Kind: "rule", System: system, Schema: withName(audience.Schema()),
		Turns: []llm.Turn{{Role: "user", Text: "<brief>\n" + brief + "\n</brief>"}}}

	err := loop(ctx, g.LLM, req, nil, func(raw string) ([]audience.FieldError, error) {
		out.Rule, out.Name = audience.Rule{}, ""
		if errs := strictUnmarshal(raw, &out); errs != nil {
			return errs, nil
		}
		if len(out.Unsupported) > 0 {
			return nil, &UnsupportedError{Parts: out.Unsupported}
		}
		errs := audience.Validate(out.Rule)
		out.Name = strings.TrimSpace(out.Name)
		if n := utf8.RuneCountInString(out.Name); n == 0 || n > MaxName || strings.ContainsFunc(out.Name, unicode.IsControl) {
			errs = append(errs, audience.FieldError{Path: "name", Msg: fmt.Sprintf("must be 1-%d characters on one line", MaxName)})
		}
		return errs, nil
	})
	return out.Rule, out.Name, err
}

// withName adds the required "name" string to the rule schema.
func withName(schema json.RawMessage) json.RawMessage {
	var s map[string]any
	json.Unmarshal(schema, &s)
	s["properties"].(map[string]any)["name"] = map[string]any{"type": "string"}
	s["required"] = append(s["required"].([]any), "name")
	out, _ := json.Marshal(s)
	return out
}

// Content streams the copy for langs. onDelta(attempt, text) lets the UI restart its
// preview on a repair attempt. An A/B variant is written later, on request, by Variant.
func (g Generator) Content(ctx context.Context, brief string, r audience.Rule, langs []string,
	longest content.Longest, onDelta func(attempt int, text string)) (content.Content, error) {
	req := llm.Request{Kind: "content", System: render("content.tmpl", copyRules(brief, r, langs, longest)),
		Schema: content.Schema(langs), Turns: []llm.Turn{{Role: "user", Text: "<brief>\n" + brief + "\n</brief>"}}}
	var c content.Content
	err := loop(ctx, g.LLM, req, onDelta, func(raw string) ([]audience.FieldError, error) {
		c = content.Content{}
		if errs := strictUnmarshal(raw, &c); errs != nil {
			return errs, nil
		}
		return content.ValidateChannels(c, langs, r.Channels, longest, brief), nil
	})
	return c, err
}

// Variant streams an A/B test variant of a: one element changed per channel of r, in every
// language, everything else copied from a. a is the copy as the marketer left it.
func (g Generator) Variant(ctx context.Context, brief string, r audience.Rule, langs []string, a content.Content,
	longest content.Longest, onDelta func(attempt int, text string)) (content.B, error) {
	data := copyRules(brief, r, langs, longest)
	data["Elements"] = strings.Join(content.ElementsFor(r.Channels), ", ")
	data["Channels"] = len(r.Channels)
	control, _ := json.Marshal(a)
	req := llm.Request{Kind: "variant", System: render("variant.tmpl", data), Schema: content.BSchema(langs, r.Channels),
		Turns: []llm.Turn{{Role: "user", Text: "<brief>\n" + brief + "\n</brief>\n<control>\n" + string(control) + "\n</control>"}}}
	var b content.B
	err := loop(ctx, g.LLM, req, onDelta, func(raw string) ([]audience.FieldError, error) {
		b = content.B{}
		if errs := strictUnmarshal(raw, &b); errs != nil {
			return errs, nil
		}
		return content.ValidateB(a, b, langs, r.Channels, longest, brief), nil
	})
	return b, err
}

// copyRules are the template values shared by the copy and variant prompts.
func copyRules(brief string, r audience.Rule, langs []string, longest content.Longest) map[string]any {
	return map[string]any{
		"Langs": strings.Join(langs, ", "), "MaxSMS": content.MaxSMS, "MaxSubject": content.MaxSubject,
		"LongestName": longest["first_name"], "AllowLinks": content.BriefLinks(brief) != nil,
		"Audience": strings.Join(audience.Describe(r), "; "),
	}
}

// loop calls the model, checks the answer, and asks for a fix until valid or out of repairs.
func loop(ctx context.Context, m llm.LLM, req llm.Request, onDelta func(int, string),
	check func(raw string) ([]audience.FieldError, error)) error {
	for attempt := 1; ; attempt++ {
		var delta func(string)
		if onDelta != nil {
			delta = func(s string) { onDelta(attempt, s) }
		}
		raw, err := m.Complete(ctx, req, delta)
		if err != nil {
			return err
		}
		errs, err := check(raw)
		if err != nil {
			return err
		}
		if len(errs) == 0 {
			return nil
		}
		if attempt > MaxRepairs {
			return &ValidationError{Errors: errs}
		}
		var b strings.Builder
		b.WriteString("Your JSON failed validation:\n")
		for _, e := range errs {
			fmt.Fprintf(&b, "- %s: %s\n", e.Path, e.Msg)
		}
		b.WriteString("Return the corrected JSON only.")
		req.Turns = append(req.Turns, llm.Turn{Role: "assistant", Text: raw}, llm.Turn{Role: "user", Text: b.String()})
	}
}

func strictUnmarshal(raw string, v any) []audience.FieldError {
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return []audience.FieldError{{Path: "$", Msg: "invalid JSON: " + err.Error()}}
	}
	if _, err := dec.Token(); err != io.EOF {
		return []audience.FieldError{{Path: "$", Msg: "return exactly one JSON object and nothing after it"}}
	}
	return nil
}

func render(name string, data any) string {
	var b bytes.Buffer
	if err := prompts.ExecuteTemplate(&b, name, data); err != nil {
		panic(err) // templates are embedded and covered by tests
	}
	return b.String()
}
