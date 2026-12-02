package content

import (
	"encoding/json"
	"strings"
	"testing"
)

func abA() Content {
	return Content{"tr": {SMS: SMS{Body: "Merhaba {{first_name}}, sepetin seni bekliyor."}, Email: Email{Subject: "Sepetin", Body: "Merhaba"}}}
}

func withSMS(c Content, body string) Content {
	out := Content{}
	for l, v := range c {
		v.SMS.Body = body
		out[l] = v
	}
	return out
}

func paths(errs []FieldError) string {
	var p []string
	for _, e := range errs {
		p = append(p, e.Path+": "+e.Msg)
	}
	return strings.Join(p, "\n")
}

var both = []string{"sms", "email"}

func withSubject(c Content, subject string) Content {
	out := Content{}
	for l, v := range c {
		v.Email.Subject = subject
		out[l] = v
	}
	return out
}

func varies(e ...string) []string { return e }

// B tests one element per channel the campaign sends on: both channels get a variant.
func TestValidateBOneElementPerChannel(t *testing.T) {
	b := withSubject(withSMS(abA(), "Son şans {{first_name}}: %30 indirim bugün bitiyor!"), "Bugün bitiyor")
	if errs := ValidateB(abA(), B{Varies: varies("sms_body", "email_subject"), Content: b}, []string{"tr"}, both, Longest{}, ""); len(errs) > 0 {
		t.Fatalf("valid B rejected:\n%s", paths(errs))
	}
	sms := withSMS(abA(), "Son şans {{first_name}}")
	if errs := ValidateB(abA(), B{Varies: varies("sms_body"), Content: sms}, []string{"tr"}, []string{"sms"}, Longest{}, ""); len(errs) > 0 {
		t.Fatalf("SMS-only B rejected:\n%s", paths(errs))
	}
}

func TestValidateBNeedsExactlyOneElementPerChannel(t *testing.T) {
	b := withSubject(withSMS(abA(), "Son şans {{first_name}}"), "Bugün bitiyor")
	for name, tc := range map[string]struct {
		varies   []string
		channels []string
	}{
		"email channel untested":       {varies("sms_body"), both},
		"two email elements":           {varies("sms_body", "email_subject", "email_body"), both},
		"element of an unused channel": {varies("sms_body", "email_subject"), []string{"sms"}},
		"unknown element":              {varies("sms_body", "cta"), both},
		"none":                         {nil, both},
	} {
		errs := ValidateB(abA(), B{Varies: tc.varies, Content: b}, []string{"tr"}, tc.channels, Longest{}, "")
		if got := paths(errs); !strings.Contains(got, "b.varies: ") {
			t.Errorf("%s: want a b.varies error, got:\n%s", name, got)
		}
	}
}

func TestValidateBOnlyVariedElementsDiffer(t *testing.T) {
	b := withSubject(withSMS(abA(), "Son şans {{first_name}}"), "Sepetin") // subject unchanged
	v := b["tr"]
	v.Email.Body = "Selam" // body changed but not under test
	b["tr"] = v
	got := paths(ValidateB(abA(), B{Varies: varies("sms_body", "email_subject"), Content: b}, []string{"tr"}, both, Longest{}, ""))
	if !strings.Contains(got, "b.content.tr.email.subject: must differ from A") || !strings.Contains(got, "b.content.tr.email.body: must equal A") {
		t.Fatalf("errors:\n%s", got)
	}
}

func TestValidateBRunsChannelChecks(t *testing.T) {
	b := B{Varies: varies("sms_body"), Content: withSMS(abA(), "Merhaba {{last_name}}")}
	if got := paths(ValidateB(abA(), b, []string{"tr"}, []string{"sms"}, Longest{}, "")); !strings.Contains(got, "b.content.tr.sms.body") {
		t.Fatalf("errors:\n%s", got)
	}
}

func TestValidateBMustDifferInEveryLanguage(t *testing.T) {
	a := abA()
	a["en"] = Variant{SMS: SMS{Body: "Hi {{first_name}}"}, Email: Email{Subject: "Cart", Body: "Hi"}}
	b := Content{"tr": a["tr"], "en": a["en"]}
	v := b["tr"]
	v.SMS.Body = "Son şans {{first_name}}"
	b["tr"] = v
	errs := ValidateB(a, B{Varies: varies("sms_body"), Content: b}, []string{"en", "tr"}, []string{"sms"}, Longest{}, "")
	if got := paths(errs); !strings.Contains(got, "b.content.en.sms.body: must differ from A") || strings.Contains(got, "b.content.tr.sms.body") {
		t.Fatalf("errors:\n%s", got)
	}
}

// Campaigns saved before per-channel A/B stored one element as a string.
func TestBReadsTheOldSingleElementShape(t *testing.T) {
	var b B
	if err := json.Unmarshal([]byte(`{"varies":"sms_body","content":{}}`), &b); err != nil || len(b.Varies) != 1 || b.Varies[0] != "sms_body" {
		t.Fatalf("b = %+v, err = %v", b, err)
	}
	if err := json.Unmarshal([]byte(`{"varies":["sms_body","email_body"],"content":{}}`), &b); err != nil || len(b.Varies) != 2 {
		t.Fatalf("b = %+v, err = %v", b, err)
	}
	out, _ := json.Marshal(B{Varies: varies("sms_body")})
	if !strings.Contains(string(out), `"varies":["sms_body"]`) {
		t.Fatalf("marshal = %s", out)
	}
}

// The model is asked for exactly one element per channel, from the whitelist.
func TestBSchemaAsksForOneElementPerChannel(t *testing.T) {
	var s struct {
		Properties struct {
			Varies struct {
				MinItems, MaxItems int
				Items              struct{ Enum []string }
			}
		}
	}
	if err := json.Unmarshal(BSchema([]string{"tr"}, both), &s); err != nil {
		t.Fatal(err)
	}
	v := s.Properties.Varies
	// "Exactly one per channel" is ValidateB's job: the API allows no maxItems or uniqueItems, and minItems 0 or 1 only.
	if v.MinItems != 1 || v.MaxItems != 0 || strings.Join(v.Items.Enum, ",") != "sms_body,email_subject,email_body" {
		t.Fatalf("varies schema = %+v", v)
	}
}

// Claude's structured outputs reject an array "maxItems", "uniqueItems" and a "minItems" other than 0 or 1 (400 invalid_request_error),
// which made every two-channel B fail on the real API. ValidateB enforces one element per channel instead.
func TestBSchemaStaysInTheAPIsSubset(t *testing.T) {
	var s struct {
		Properties struct {
			Varies map[string]any `json:"varies"`
		} `json:"properties"`
	}
	if err := json.Unmarshal(BSchema([]string{"de", "en"}, []string{"sms", "email"}), &s); err != nil {
		t.Fatal(err)
	}
	if n, ok := s.Properties.Varies["minItems"].(float64); ok && n > 1 {
		t.Fatalf("varies.minItems = %v; the API accepts only 0 or 1", n)
	}
	for _, k := range []string{"maxItems", "uniqueItems"} {
		if _, ok := s.Properties.Varies[k]; ok {
			t.Fatalf("varies.%s is set; the API rejects it", k)
		}
	}
}
