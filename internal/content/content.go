// Package content validates SMS and email copy, whoever wrote it (LLM or marketer).
package content

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/sadicelik/smart-campaign-composer/internal/audience"
)

const (
	MaxSMS     = 160
	MaxSubject = 80
	MaxBody    = 5000
)

type SMS struct {
	Body string `json:"body"`
}

type Email struct {
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

type Variant struct {
	SMS   SMS   `json:"sms"`
	Email Email `json:"email"`
}

// Content holds one Variant per audience language ("tr", "en").
type Content map[string]Variant

type FieldError = audience.FieldError

// Longest maps a placeholder name to the longest rune length of its value in the audience.
type Longest map[string]int

var (
	// Copy is plain text: any tag-like "<x", "</" or "<!" is rejected, as is a javascript: URL.
	markupRe = regexp.MustCompile(`<[A-Za-z/!]|(?i)javascript:`)
	linkRe   = regexp.MustCompile(`(?i)https?://|www\.|//[a-z0-9]`)
)

// Validate checks every field of both channels. See ValidateChannels.
func Validate(c Content, langs []string, longest Longest, allowLinks bool) []FieldError {
	return ValidateChannels(c, langs, []string{"sms", "email"}, longest, allowLinks)
}

// ValidateChannels checks the limits of the channels that will be sent. langs must be
// exactly the audience languages. allowLinks is true only when the brief itself had a URL.
func ValidateChannels(c Content, langs, channels []string, longest Longest, allowLinks bool) []FieldError {
	var errs []FieldError
	add := func(path, format string, a ...any) {
		errs = append(errs, FieldError{Path: path, Msg: fmt.Sprintf(format, a...)})
	}
	for _, l := range langs {
		if _, ok := c[l]; !ok {
			add(l, "missing content for language %q", l)
		}
	}
	for l, v := range c {
		if !slices.Contains(langs, l) {
			add(l, "language %q is not in the audience", l)
			continue
		}
		text := func(path, s string, max int) {
			if strings.TrimSpace(s) == "" {
				add(path, "must not be empty")
				return
			}
			names, malformed := Placeholders(s)
			if malformed {
				add(path, "malformed placeholder; use exactly {{first_name}} or {{city}}")
			}
			for _, n := range names {
				if !slices.Contains(Allowed, n) {
					add(path, "unknown placeholder {{%s}} (allowed: first_name, city)", n)
				}
			}
			if n := expandedLen(s, longest); n > max {
				add(path, "%d characters after filling placeholders with the longest real values, max %d", n, max)
			}
			if markupRe.MatchString(s) {
				add(path, "must be plain text: no HTML tags or javascript: links")
			}
			if !allowLinks && linkRe.MatchString(s) {
				add(path, "links are only allowed when the brief contains one")
			}
		}
		if slices.Contains(channels, "sms") {
			text(l+".sms.body", v.SMS.Body, MaxSMS)
		}
		if slices.Contains(channels, "email") {
			text(l+".email.subject", v.Email.Subject, MaxSubject)
			text(l+".email.body", v.Email.Body, MaxBody)
			if strings.ContainsAny(v.Email.Subject, "\r\n") {
				add(l+".email.subject", "must be one line")
			}
		}
	}
	slices.SortFunc(errs, func(a, b FieldError) int { return strings.Compare(a.Path, b.Path) })
	return errs
}

// Schema is the JSON Schema for the LLM: one variant object per language in langs.
func Schema(langs []string) json.RawMessage {
	str := map[string]any{"type": "string"}
	obj := func(props map[string]any) map[string]any {
		req := make([]string, 0, len(props))
		for k := range props {
			req = append(req, k)
		}
		slices.Sort(req)
		return map[string]any{"type": "object", "additionalProperties": false, "required": req, "properties": props}
	}
	variant := obj(map[string]any{
		"sms":   obj(map[string]any{"body": str}),
		"email": obj(map[string]any{"subject": str, "body": str}),
	})
	props := map[string]any{}
	for _, l := range langs {
		props[l] = variant
	}
	b, _ := json.Marshal(obj(props))
	return b
}
