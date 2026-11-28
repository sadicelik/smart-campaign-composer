package content

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

// Elements are the parts of the copy a B variant may change, one at a time.
var Elements = []string{"sms_body", "email_subject", "email_body"}

// B is the test variant: a full copy of A where only the Varies element differs.
type B struct {
	Varies  string  `json:"varies"`
	Content Content `json:"content"`
}

// Pair is what the model returns: the control A and the variant B.
type Pair struct {
	A Content `json:"a"`
	B B       `json:"b"`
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

// ValidateB checks the variant against A: a valid element, exactly that element
// changed, and the usual copy checks under "b.".
func ValidateB(a Content, b B, langs, channels []string, longest Longest, brief string) []FieldError {
	errs := prefix("b.content.", ValidateChannels(b.Content, langs, channels, longest, brief))
	if !slices.Contains(ElementsFor(channels), b.Varies) {
		return append(errs, FieldError{Path: "b.varies", Msg: fmt.Sprintf("must be one of %s", strings.Join(ElementsFor(channels), ", "))})
	}
	// Every language must carry the change; otherwise that part of the audience gets no test.
	for _, l := range langs {
		va, vb := a[l], b.Content[l]
		for _, e := range Elements {
			same := element(va, e) == element(vb, e)
			path := "b.content." + l + "." + elementPath(e)
			if e == b.Varies && same {
				errs = append(errs, FieldError{Path: path, Msg: "must differ from A (this is the element under test)"})
			} else if e != b.Varies && !same {
				errs = append(errs, FieldError{Path: path, Msg: fmt.Sprintf("must equal A (only %s may vary)", b.Varies)})
			}
		}
	}
	return errs
}

// ValidatePair checks A like any copy and B against A.
func ValidatePair(p Pair, langs, channels []string, longest Longest, brief string) []FieldError {
	errs := prefix("a.", ValidateChannels(p.A, langs, channels, longest, brief))
	return append(errs, ValidateB(p.A, p.B, langs, channels, longest, brief)...)
}

// PairSchema is the JSON Schema for the model: {a: copy, b: {varies, content: copy}}.
func PairSchema(langs, channels []string) json.RawMessage {
	var c any
	json.Unmarshal(Schema(langs), &c)
	b := map[string]any{"type": "object", "additionalProperties": false, "required": []string{"content", "varies"},
		"properties": map[string]any{"varies": map[string]any{"type": "string", "enum": ElementsFor(channels)}, "content": c}}
	out, _ := json.Marshal(map[string]any{"type": "object", "additionalProperties": false, "required": []string{"a", "b"},
		"properties": map[string]any{"a": c, "b": b}})
	return out
}
