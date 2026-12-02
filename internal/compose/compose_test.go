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

const validRule = `{"conditions":[{"field":"city","op":"eq","value":"İstanbul"},{"event":"cart_add","op":"did","within_days":30},{"event":"purchase","op":"did_not","within_days":30}],"channels":["sms","email"],"unsupported":[],"name":"Sepet hatırlatma · İstanbul"}`

var longest = content.Longest{"first_name": 16, "city": 9}

func TestRuleFirstTry(t *testing.T) {
	f := llm.NewFake(llm.Reply{Text: validRule})
	r, _, err := Generator{LLM: f}.Rule(context.Background(), brief)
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

// Claude proposes a short campaign name with the rule, so the list is not a column of briefs.
func TestRuleProposesAName(t *testing.T) {
	f := llm.NewFake(llm.Reply{Text: validRule})
	_, name, err := Generator{LLM: f}.Rule(context.Background(), brief)
	if err != nil || name != "Sepet hatırlatma · İstanbul" {
		t.Fatalf("name = %q, err = %v", name, err)
	}
	if !strings.Contains(string(f.Requests[0].Schema), `"name"`) {
		t.Fatal("schema does not ask for a name")
	}
}

func TestRuleRepairsABadName(t *testing.T) {
	noName := strings.Replace(validRule, `"name":"Sepet hatırlatma · İstanbul"`, `"name":"  "`, 1)
	tooLong := strings.Replace(validRule, `"name":"Sepet hatırlatma · İstanbul"`, `"name":"`+strings.Repeat("a", 61)+`"`, 1)
	f := llm.NewFake(llm.Reply{Text: noName}, llm.Reply{Text: tooLong}, llm.Reply{Text: validRule})
	_, name, err := Generator{LLM: f}.Rule(context.Background(), brief)
	if err != nil || name != "Sepet hatırlatma · İstanbul" || len(f.Requests) != 3 {
		t.Fatalf("name=%q err=%v calls=%d", name, err, len(f.Requests))
	}
	if last := f.Requests[1].Turns[len(f.Requests[1].Turns)-1].Text; !strings.Contains(last, "name") {
		t.Fatalf("repair turn = %q", last)
	}
}

func TestRuleRepairsInvalidJSON(t *testing.T) {
	f := llm.NewFake(llm.Reply{Text: `{"conditions": [`}, llm.Reply{Text: validRule})
	if _, _, err := (Generator{LLM: f}).Rule(context.Background(), brief); err != nil {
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
	_, _, err := Generator{LLM: f}.Rule(context.Background(), brief)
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
	_, _, err := Generator{LLM: f}.Rule(context.Background(), "ayakkabı seven kullanıcılara mesaj at")
	var ue *UnsupportedError
	if !errors.As(err, &ue) || ue.Parts[0] != "ayakkabı seven" || len(f.Requests) != 1 {
		t.Fatalf("err=%v calls=%d", err, len(f.Requests))
	}
}

func TestRefusalPropagates(t *testing.T) {
	f := llm.NewFake(llm.Reply{Err: llm.ErrRefused})
	if _, _, err := (Generator{LLM: f}).Rule(context.Background(), brief); !errors.Is(err, llm.ErrRefused) {
		t.Fatalf("err = %v", err)
	}
}

// variant wraps copy JSON as the model's B answer.
func variant(b string, varies ...string) string {
	return `{"varies":["` + strings.Join(varies, `","`) + `"],"content":` + b + `}`
}

const (
	copyA = `{"tr":{"sms":{"body":"Merhaba {{first_name}}"},"email":{"subject":"Sepet","body":"Merhaba"}}}`
	copyB = `{"tr":{"sms":{"body":"Merhaba {{first_name}}, %30 indirim bugün bitiyor"},"email":{"subject":"Sepet bugün bitiyor","body":"Merhaba"}}}`
)

var smsEmail = audience.Rule{Channels: []string{"sms", "email"}}

func parseA(t *testing.T) content.Content {
	t.Helper()
	var c content.Content
	if err := strictUnmarshalOK(copyA, &c); err != nil {
		t.Fatal(err)
	}
	return c
}

func TestContentWritesOnlyTheControl(t *testing.T) {
	f := llm.NewFake(llm.Reply{Text: copyA})
	c, err := Generator{LLM: f}.Content(context.Background(), brief, smsEmail, []string{"tr"}, longest, nil)
	if err != nil {
		t.Fatal(err)
	}
	if c["tr"].SMS.Body != "Merhaba {{first_name}}" {
		t.Fatalf("content = %+v", c)
	}
	if strings.Contains(string(f.Requests[0].Schema), `"varies"`) || strings.Contains(f.Requests[0].System, "A/B") {
		t.Fatal("drafts must not ask for an A/B variant")
	}
}

func TestContentRepairsUnknownPlaceholder(t *testing.T) {
	bad := `{"tr":{"sms":{"body":"Merhaba {{last_name}}"},"email":{"subject":"Sepet","body":"Merhaba"}}}`
	f := llm.NewFake(llm.Reply{Text: bad}, llm.Reply{Text: copyA})
	var attempts []int
	c, err := Generator{LLM: f}.Content(context.Background(), brief, smsEmail,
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
	r := llm.Reply{Text: long}
	f := llm.NewFake(r, r, r)
	_, err := Generator{LLM: f}.Content(context.Background(), brief, smsEmail, []string{"tr"}, longest, nil)
	var ve *ValidationError
	if !errors.As(err, &ve) || len(f.Requests) != 3 {
		t.Fatalf("err=%v calls=%d", err, len(f.Requests))
	}
}

func TestVariantWritesBFromTheCurrentA(t *testing.T) {
	f := llm.NewFake(llm.Reply{Text: variant(copyB, "sms_body", "email_subject")})
	b, err := Generator{LLM: f}.Variant(context.Background(), brief, smsEmail, []string{"tr"}, parseA(t), longest, nil)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(b.Varies, ",") != "sms_body,email_subject" || !strings.Contains(b.Content["tr"].SMS.Body, "%30") {
		t.Fatalf("b = %+v", b)
	}
	req := f.Requests[0]
	if req.Kind != "variant" || !strings.Contains(string(req.Schema), `"varies"`) || !strings.Contains(req.Turns[0].Text, `"Merhaba {{first_name}}"`) {
		t.Fatalf("request = %+v", req)
	}
}

func TestVariantRepairsAnUntestedChannel(t *testing.T) {
	smsOnlyChange := `{"tr":{"sms":{"body":"Merhaba {{first_name}}, %30 indirim"},"email":{"subject":"Sepet","body":"Merhaba"}}}`
	f := llm.NewFake(llm.Reply{Text: variant(smsOnlyChange, "sms_body")}, llm.Reply{Text: variant(copyB, "sms_body", "email_subject")})
	if _, err := (Generator{LLM: f}).Variant(context.Background(), brief, smsEmail, []string{"tr"}, parseA(t), longest, nil); err != nil {
		t.Fatal(err)
	}
	if last := f.Requests[1].Turns[len(f.Requests[1].Turns)-1].Text; !strings.Contains(last, "b.varies") {
		t.Fatalf("repair turn = %q", last)
	}
}

func TestVariantIdenticalToARejected(t *testing.T) {
	same := llm.Reply{Text: variant(copyA, "sms_body", "email_subject")}
	f := llm.NewFake(same, same, same)
	_, err := Generator{LLM: f}.Variant(context.Background(), brief, smsEmail, []string{"tr"}, parseA(t), longest, nil)
	var ve *ValidationError
	if !errors.As(err, &ve) || !strings.Contains(ve.Error(), "must differ") {
		t.Fatalf("err = %v", err)
	}
}

func TestCannedSamplePassesValidators(t *testing.T) {
	f := llm.NewFake() // no script: canned answers for any brief
	g := Generator{LLM: f}
	r, _, err := g.Rule(context.Background(), "anything at all")
	if err != nil {
		t.Fatal(err)
	}
	if errs := audience.Validate(r); len(errs) != 0 {
		t.Fatal(errs)
	}
	for _, langs := range [][]string{{"tr"}, {"en", "tr"}} {
		for _, ch := range [][]string{{"sms", "email"}, {"sms"}, {"email"}} {
			rule := audience.Rule{Channels: ch}
			a, err := g.Content(context.Background(), "anything", rule, langs, longest, nil)
			if err != nil {
				t.Fatalf("langs %v channels %v: %v", langs, ch, err)
			}
			a["tr"] = content.Variant{SMS: content.SMS{Body: "Kendi metnim {{first_name}}"}, Email: a["tr"].Email} // the marketer edited A
			b, err := g.Variant(context.Background(), "anything", rule, langs, a, longest, nil)
			if err != nil {
				t.Fatalf("variant, langs %v channels %v: %v", langs, ch, err)
			}
			if len(b.Varies) != len(ch) {
				t.Fatalf("channels %v: canned varies = %v", ch, b.Varies)
			}
		}
	}
}

func TestTrailingTextAfterJSONIsRepaired(t *testing.T) {
	f := llm.NewFake(llm.Reply{Text: validRule + `{"extra":1}`}, llm.Reply{Text: validRule})
	if _, _, err := (Generator{LLM: f}).Rule(context.Background(), brief); err != nil {
		t.Fatal(err)
	}
	if len(f.Requests) != 2 {
		t.Fatalf("calls = %d, want 2 (trailing JSON must trigger a repair)", len(f.Requests))
	}
}

func strictUnmarshalOK(raw string, v any) error {
	if errs := strictUnmarshal(raw, v); errs != nil {
		return errors.New(errs[0].Msg)
	}
	return nil
}
