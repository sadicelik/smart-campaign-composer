package audience

import (
	"encoding/json"
	"testing"
)

func sampleRule() Rule {
	return Rule{
		Conditions: []Condition{
			{Field: "city", Op: "eq", Value: json.RawMessage(`"İstanbul"`)},
			{Event: "cart_add", Op: "did", WithinDays: 30},
			{Event: "purchase", Op: "did_not", WithinDays: 30},
		},
		Channels: []string{"sms", "email"},
	}
}

func TestValidate(t *testing.T) {
	mod := func(f func(*Rule)) Rule { r := sampleRule(); f(&r); return r }
	cases := []struct {
		name    string
		rule    Rule
		errPath string // "" means valid
	}{
		{"sample", sampleRule(), ""},
		{"empty conditions", Rule{Channels: []string{"sms"}}, ""},
		{"city in", mod(func(r *Rule) {
			r.Conditions[0] = Condition{Field: "city", Op: "in", Value: json.RawMessage(`["Ankara","İzmir"]`)}
		}), ""},
		{"age between", Rule{Conditions: []Condition{{Field: "age", Op: "between", Value: json.RawMessage(`[25,40]`)}}, Channels: []string{"email"}}, ""},
		{"unknown field", mod(func(r *Rule) { r.Conditions[0].Field = "gender" }), "conditions[0].field"},
		{"bad op", mod(func(r *Rule) { r.Conditions[0].Op = "like" }), "conditions[0].op"},
		{"city not string", mod(func(r *Rule) { r.Conditions[0].Value = json.RawMessage(`42`) }), "conditions[0].value"},
		{"within_days 0", mod(func(r *Rule) { r.Conditions[1].WithinDays = 0 }), "conditions[1].within_days"},
		{"within_days 400", mod(func(r *Rule) { r.Conditions[1].WithinDays = 400 }), "conditions[1].within_days"},
		{"unknown event", mod(func(r *Rule) { r.Conditions[1].Event = "login" }), "conditions[1].event"},
		{"field and event", mod(func(r *Rule) { r.Conditions[1].Field = "city" }), "conditions[1]"},
		{"age between reversed", Rule{Conditions: []Condition{{Field: "age", Op: "between", Value: json.RawMessage(`[40,30]`)}}, Channels: []string{"sms"}}, "conditions[0].value"},
		{"language de", Rule{Conditions: []Condition{{Field: "language", Op: "eq", Value: json.RawMessage(`"de"`)}}, Channels: []string{"sms"}}, ""},
		{"languages in", Rule{Conditions: []Condition{{Field: "language", Op: "in", Value: json.RawMessage(`["tr","de"]`)}}, Channels: []string{"sms"}}, ""},
		{"languages in empty", Rule{Conditions: []Condition{{Field: "language", Op: "in", Value: json.RawMessage(`[]`)}}, Channels: []string{"sms"}}, "conditions[0].value"},
		{"languages in fr", Rule{Conditions: []Condition{{Field: "language", Op: "in", Value: json.RawMessage(`["tr","fr"]`)}}, Channels: []string{"sms"}}, "conditions[0].value"},
		{"languages in twice", Rule{Conditions: []Condition{{Field: "language", Op: "in", Value: json.RawMessage(`["en","en"]`)}}, Channels: []string{"sms"}}, "conditions[0].value"},
		{"language fr", Rule{Conditions: []Condition{{Field: "language", Op: "eq", Value: json.RawMessage(`"fr"`)}}, Channels: []string{"sms"}}, "conditions[0].value"},
		{"channel push", mod(func(r *Rule) { r.Channels = []string{"push"} }), "channels[0]"},
		{"no channels", mod(func(r *Rule) { r.Channels = nil }), "channels"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			errs := Validate(c.rule)
			if c.errPath == "" {
				if len(errs) != 0 {
					t.Fatalf("want valid, got %v", errs)
				}
				return
			}
			for _, e := range errs {
				if e.Path == c.errPath {
					return
				}
			}
			t.Fatalf("want error at %q, got %v", c.errPath, errs)
		})
	}
}

func TestFoldTR(t *testing.T) {
	want := FoldTR("İstanbul")
	for _, s := range []string{"İstanbul", "ISTANBUL", "istanbul", "Istanbul", "  istanbul "} {
		if got := FoldTR(s); got != want {
			t.Errorf("FoldTR(%q) = %q, want %q", s, got, want)
		}
	}
	if got := FoldTR("IĞDIR"); got != FoldTR("Iğdır") {
		t.Errorf("FoldTR(IĞDIR) = %q, want equal to FoldTR(Iğdır) = %q", got, FoldTR("Iğdır"))
	}
	if FoldTR("Muğla") == FoldTR("Mugla") {
		t.Error("ğ must not fold to g")
	}
}

func TestDuplicateChannelsRejected(t *testing.T) {
	r := sampleRule()
	r.Channels = []string{"sms", "sms"}
	for _, e := range Validate(r) {
		if e.Path == "channels[1]" {
			return
		}
	}
	t.Fatalf("duplicate channel must fail: %v", Validate(r))
}
