package compose

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/sadicelik/smart-campaign-composer/internal/audience"
	"github.com/sadicelik/smart-campaign-composer/internal/content"
	"github.com/sadicelik/smart-campaign-composer/internal/llm"
)

const brief = "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder. Samimi ama kısa olsun."

const validRule = `{"conditions":[{"field":"city","op":"eq","value":"İstanbul"},{"event":"cart_add","op":"did","within_days":30},{"event":"purchase","op":"did_not","within_days":30}],"channels":["sms","email"],"unsupported":[]}`

var longest = content.Longest{"first_name": 16, "city": 9}

func TestRuleFirstTry(t *testing.T) {
	f := llm.NewFake(llm.Reply{Text: validRule})
	r, err := Generator{LLM: f}.Rule(context.Background(), brief)
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Requests) != 1 || len(r.Conditions) != 3 {
		t.Fatalf("calls=%d conditions=%d", len(f.Requests), len(r.Conditions))
	}
	if !strings.Contains(f.Requests[0].Turns[0].Text, brief) {
		t.Fatal("brief not sent to LLM")
	}
}

func TestRuleRepairsInvalidJSON(t *testing.T) {
	f := llm.NewFake(llm.Reply{Text: `{"conditions": [`}, llm.Reply{Text: validRule})
	if _, err := (Generator{LLM: f}).Rule(context.Background(), brief); err != nil {
		t.Fatal(err)
	}
	if len(f.Requests) != 2 {
		t.Fatalf("calls = %d, want 2", len(f.Requests))
	}
	last := f.Requests[1].Turns[len(f.Requests[1].Turns)-1]
	if last.Role != "user" || !strings.Contains(last.Text, "$:") {
		t.Fatalf("repair turn = %+v", last)
	}
}

func TestRuleUnknownFieldGivesUpAfterTwoRepairs(t *testing.T) {
	bad := `{"conditions":[{"field":"gender","op":"eq","value":"f"}],"channels":["sms"],"unsupported":[]}`
	f := llm.NewFake(llm.Reply{Text: bad}, llm.Reply{Text: bad}, llm.Reply{Text: bad}, llm.Reply{Text: validRule})
	_, err := Generator{LLM: f}.Rule(context.Background(), brief)
	var ve *ValidationError
	if !errors.As(err, &ve) || len(f.Requests) != 3 {
		t.Fatalf("err=%v calls=%d, want ValidationError after 3 calls", err, len(f.Requests))
	}
	if ve.Errors[0].Path != "conditions[0].field" {
		t.Fatalf("errors = %v", ve.Errors)
	}
}

func TestRuleUnsupportedIsRefusedWithoutRepair(t *testing.T) {
	f := llm.NewFake(llm.Reply{Text: `{"conditions":[],"channels":["sms"],"unsupported":["ayakkabı seven"]}`})
	_, err := Generator{LLM: f}.Rule(context.Background(), "ayakkabı seven kullanıcılara mesaj at")
	var ue *UnsupportedError
	if !errors.As(err, &ue) || ue.Parts[0] != "ayakkabı seven" || len(f.Requests) != 1 {
		t.Fatalf("err=%v calls=%d", err, len(f.Requests))
	}
}

func TestRefusalPropagates(t *testing.T) {
	f := llm.NewFake(llm.Reply{Err: llm.ErrRefused})
	if _, err := (Generator{LLM: f}).Rule(context.Background(), brief); !errors.Is(err, llm.ErrRefused) {
		t.Fatalf("err = %v", err)
	}
}

func TestContentRepairsUnknownPlaceholder(t *testing.T) {
	bad := `{"tr":{"sms":{"body":"Merhaba {{last_name}}"},"email":{"subject":"Sepet","body":"Merhaba"}}}`
	good := `{"tr":{"sms":{"body":"Merhaba {{first_name}}"},"email":{"subject":"Sepet","body":"Merhaba"}}}`
	f := llm.NewFake(llm.Reply{Text: bad}, llm.Reply{Text: good})
	var attempts []int
	c, err := Generator{LLM: f}.Content(context.Background(), brief, audience.Rule{Channels: []string{"sms", "email"}},
		[]string{"tr"}, longest, func(attempt int, _ string) { attempts = append(attempts, attempt) })
	if err != nil {
		t.Fatal(err)
	}
	if c["tr"].SMS.Body != "Merhaba {{first_name}}" {
		t.Fatalf("content = %+v", c)
	}
	last := f.Requests[1].Turns[len(f.Requests[1].Turns)-1].Text
	if !strings.Contains(last, "tr.sms.body") {
		t.Fatalf("repair turn missing path: %q", last)
	}
	if attempts[0] != 1 || attempts[len(attempts)-1] != 2 {
		t.Fatalf("attempts = %v, want deltas from attempt 1 then 2", attempts)
	}
}

func TestContentTooLongGivesUp(t *testing.T) {
	long := `{"tr":{"sms":{"body":"` + strings.Repeat("a", 170) + `"},"email":{"subject":"S","body":"B"}}}`
	f := llm.NewFake(llm.Reply{Text: long}, llm.Reply{Text: long}, llm.Reply{Text: long})
	_, err := Generator{LLM: f}.Content(context.Background(), brief, audience.Rule{Channels: []string{"sms", "email"}}, []string{"tr"}, longest, nil)
	var ve *ValidationError
	if !errors.As(err, &ve) || len(f.Requests) != 3 {
		t.Fatalf("err=%v calls=%d", err, len(f.Requests))
	}
}

func TestCannedSamplePassesValidators(t *testing.T) {
	f := llm.NewFake() // no script: canned answers for any brief
	g := Generator{LLM: f}
	r, err := g.Rule(context.Background(), "anything at all")
	if err != nil {
		t.Fatal(err)
	}
	if errs := audience.Validate(r); len(errs) != 0 {
		t.Fatal(errs)
	}
	for _, langs := range [][]string{{"tr"}, {"en", "tr"}} {
		if _, err := g.Content(context.Background(), "anything", r, langs, longest, nil); err != nil {
			t.Fatalf("langs %v: %v", langs, err)
		}
	}
}

func TestTrailingTextAfterJSONIsRepaired(t *testing.T) {
	f := llm.NewFake(llm.Reply{Text: validRule + `{"extra":1}`}, llm.Reply{Text: validRule})
	if _, err := (Generator{LLM: f}).Rule(context.Background(), brief); err != nil {
		t.Fatal(err)
	}
	if len(f.Requests) != 2 {
		t.Fatalf("calls = %d, want 2 (trailing JSON must trigger a repair)", len(f.Requests))
	}
}
