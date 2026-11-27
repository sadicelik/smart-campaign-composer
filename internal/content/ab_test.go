package content

import (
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

func TestValidatePairOK(t *testing.T) {
	p := Pair{A: abA(), B: B{Varies: "sms_body", Content: withSMS(abA(), "Merhaba {{first_name}}, %30 indirim bugün bitiyor!")}}
	if errs := ValidatePair(p, []string{"tr"}, both, Longest{"first_name": 10}, ""); len(errs) != 0 {
		t.Fatal(paths(errs))
	}
}

func TestValidateBSecondFieldChanged(t *testing.T) {
	b := withSMS(abA(), "Başka metin")
	v := b["tr"]
	v.Email.Subject = "Farklı konu"
	b["tr"] = v
	errs := ValidateB(abA(), B{Varies: "sms_body", Content: b}, []string{"tr"}, both, Longest{}, "")
	if got := paths(errs); !strings.Contains(got, "b.content.tr.email.subject: must equal A") {
		t.Fatalf("errors:\n%s", got)
	}
}

func TestValidateBIdenticalRejected(t *testing.T) {
	errs := ValidateB(abA(), B{Varies: "sms_body", Content: abA()}, []string{"tr"}, both, Longest{}, "")
	if got := paths(errs); !strings.Contains(got, "b.content.tr.sms.body: must differ") {
		t.Fatalf("errors:\n%s", got)
	}
}

func TestValidateBVariesOutsideChannels(t *testing.T) {
	b := abA()
	v := b["tr"]
	v.Email.Subject = "Farklı"
	b["tr"] = v
	errs := ValidateB(abA(), B{Varies: "email_subject", Content: b}, []string{"tr"}, []string{"sms"}, Longest{}, "")
	if got := paths(errs); !strings.Contains(got, "b.varies") {
		t.Fatalf("errors:\n%s", got)
	}
	errs = ValidateB(abA(), B{Varies: "cta", Content: b}, []string{"tr"}, both, Longest{}, "")
	if got := paths(errs); !strings.Contains(got, "b.varies") {
		t.Fatalf("unknown element accepted:\n%s", got)
	}
}

func TestValidateBRunsChannelChecks(t *testing.T) {
	b := B{Varies: "sms_body", Content: withSMS(abA(), "Merhaba {{last_name}}")}
	if got := paths(ValidateB(abA(), b, []string{"tr"}, both, Longest{}, "")); !strings.Contains(got, "b.content.tr.sms.body: unknown placeholder") {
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
	errs := ValidateB(a, B{Varies: "sms_body", Content: b}, []string{"en", "tr"}, both, Longest{}, "")
	if got := paths(errs); !strings.Contains(got, "b.content.en.sms.body: must differ from A") || strings.Contains(got, "b.content.tr.sms.body") {
		t.Fatalf("errors:\n%s", got)
	}
}
