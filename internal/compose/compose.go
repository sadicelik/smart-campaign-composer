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

func (g Generator) Rule(ctx context.Context, brief string) (audience.Rule, error) {
	var r audience.Rule
	system := render("rule.tmpl", map[string]any{
		"MinAge": audience.MinAge, "MaxAge": audience.MaxAge,
		"MinDays": audience.MinDays, "MaxDays": audience.MaxDays,
		"Events": audience.Events, "Channels": audience.Channels,
	})
	req := llm.Request{Kind: "rule", System: system, Schema: audience.Schema(),
		Turns: []llm.Turn{{Role: "user", Text: "<brief>\n" + brief + "\n</brief>"}}}

	err := loop(ctx, g.LLM, req, nil, func(raw string) ([]audience.FieldError, error) {
		r = audience.Rule{}
		if errs := strictUnmarshal(raw, &r); errs != nil {
			return errs, nil
		}
		if len(r.Unsupported) > 0 {
			return nil, &UnsupportedError{Parts: r.Unsupported}
		}
		return audience.Validate(r), nil
	})
	return r, err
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
