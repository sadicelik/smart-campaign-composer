package content

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

// Elements are the parts of the copy a B variant may change.
var Elements = []string{"sms_body", "email_subject", "email_body"}

// B is the test variant: a full copy of A that changes one element per channel the
// campaign sends on (the SMS text, and the email subject or body), in every language.
type B struct {
	Varies  []string `json:"varies"`
	Content Content  `json:"content"`
}

// UnmarshalJSON also reads campaigns saved before per-channel A/B, whose "varies" was one string.
func (b *B) UnmarshalJSON(data []byte) error {
	var raw struct {
		Varies  json.RawMessage `json:"varies"`
		Content Content         `json:"content"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	b.Content, b.Varies = raw.Content, nil
	var one string
	if json.Unmarshal(raw.Varies, &one) == nil {
		b.Varies = []string{one}
		return nil
	}
	if len(raw.Varies) == 0 || string(raw.Varies) == "null" {
		return nil
	}
	return json.Unmarshal(raw.Varies, &b.Varies)
}

func element(v Variant, e string) string {
	switch e {
	case "sms_body":
		return v.SMS.Body
	case "email_subject":
		return v.Email.Subject
	default:
		return v.Email.Body
	}
}

func elementPath(e string) string { return strings.Replace(e, "_", ".", 1) }

// ChannelOf gives an element's channel: the part of its name before the "_".
func ChannelOf(element string) string {
	ch, _, _ := strings.Cut(element, "_")
	return ch
}

// ElementsFor lists the elements B may vary for the rule's channels.
func ElementsFor(channels []string) []string {
	var out []string
	for _, e := range Elements {
		if slices.Contains(channels, ChannelOf(e)) {
			out = append(out, e)
		}
	}
	return out
}

func prefix(p string, errs []FieldError) []FieldError {
	for i := range errs {
		errs[i].Path = p + errs[i].Path
	}
	return errs
}

// variesProblem says what is wrong with b.Varies for these channels, or "".
func variesProblem(varies, channels []string) string {
	want := "one element per channel: " + strings.Join(ElementsFor(channels), ", ")
	if len(varies) != len(channels) {
		return "must name " + want
	}
	seen := map[string]bool{}
	for _, e := range varies {
		ch := ChannelOf(e)
		if !slices.Contains(ElementsFor(channels), e) || seen[ch] {
			return "must name " + want
		}
		seen[ch] = true
	}
	return ""
}

// ValidateB checks the variant against A: one valid element per channel, exactly those
// elements changed in every language, and the usual copy checks under "b.".
func ValidateB(a Content, b B, langs, channels []string, longest Longest, brief string) []FieldError {
	errs := prefix("b.content.", ValidateChannels(b.Content, langs, channels, longest, brief))
	if msg := variesProblem(b.Varies, channels); msg != "" {
		return append(errs, FieldError{Path: "b.varies", Msg: msg})
	}
	// Every language must carry each change; otherwise that part of the audience gets no test.
	for _, l := range langs {
		va, vb := a[l], b.Content[l]
		for _, e := range Elements {
			same := element(va, e) == element(vb, e)
			path := "b.content." + l + "." + elementPath(e)
			if slices.Contains(b.Varies, e) && same {
				errs = append(errs, FieldError{Path: path, Msg: "must differ from A (this is an element under test)"})
			} else if !slices.Contains(b.Varies, e) && !same {
				errs = append(errs, FieldError{Path: path, Msg: fmt.Sprintf("must equal A (only %s may vary)", strings.Join(b.Varies, " and "))})
			}
		}
	}
	return errs
}

// BSchema is the JSON Schema for the model's variant: {varies: [one element per channel], content: copy}.
// The API accepts no maxItems or uniqueItems and only minItems 0 or 1 for arrays, so "exactly one per channel" is left to ValidateB.
func BSchema(langs, channels []string) json.RawMessage {
	var c any
	json.Unmarshal(Schema(langs), &c)
	out, _ := json.Marshal(map[string]any{"type": "object", "additionalProperties": false, "required": []string{"content", "varies"},
		"properties": map[string]any{
			"varies":  map[string]any{"type": "array", "minItems": 1, "items": map[string]any{"type": "string", "enum": ElementsFor(channels)}},
			"content": c,
		}})
	return out
}
