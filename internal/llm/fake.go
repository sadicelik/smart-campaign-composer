package llm

import (
	"context"
	"encoding/json"
	"maps"
	"strings"
	"sync"
	"time"
)

// Reply is one scripted Fake answer: Text, or Err to simulate a failure.
type Reply struct {
	Text string
	Err  error
}

// Fake replays scripted replies in order, then falls back to a canned sample
// campaign for any brief. It is the runtime LLM when ANTHROPIC_API_KEY is empty.
type Fake struct {
	mu       sync.Mutex
	script   []Reply
	Requests []Request
	Delay    time.Duration // per streamed chunk; 0 in tests
}

func NewFake(script ...Reply) *Fake { return &Fake{script: script} }

func (f *Fake) Name() string { return "mock" }

// Script queues more replies; they are used before falling back to the canned sample.
func (f *Fake) Script(replies ...Reply) {
	f.mu.Lock()
	f.script = append(f.script, replies...)
	f.mu.Unlock()
}

func (f *Fake) Complete(ctx context.Context, req Request, onDelta func(string)) (string, error) {
	f.mu.Lock()
	f.Requests = append(f.Requests, req)
	var r Reply
	if len(f.script) > 0 {
		r, f.script = f.script[0], f.script[1:]
	} else {
		r = Reply{Text: canned(req)}
	}
	f.mu.Unlock()
	if r.Err != nil {
		return "", r.Err
	}
	for chunk := range chunks(r.Text, 20) {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		if onDelta != nil {
			onDelta(chunk)
		}
		if f.Delay > 0 {
			time.Sleep(f.Delay)
		}
	}
	return r.Text, nil
}

func chunks(s string, n int) func(func(string) bool) {
	return func(yield func(string) bool) {
		rs := []rune(s)
		for i := 0; i < len(rs); i += n {
			if !yield(string(rs[i:min(i+n, len(rs))])) {
				return
			}
		}
	}
}

const cannedRule = `{"conditions":[{"field":"city","op":"eq","value":"İstanbul"},{"event":"cart_add","op":"did","within_days":30},{"event":"purchase","op":"did_not","within_days":30}],"channels":["sms","email"],"unsupported":[],"name":"Sepet hatırlatma · İstanbul"}`

var cannedVariants = map[string]any{
	"tr": map[string]any{
		"sms": map[string]string{"body": "Merhaba {{first_name}}, sepetindeki ürünler seni bekliyor! Bugüne özel %30 indirimle alışverişini tamamla."},
		"email": map[string]string{
			"subject": "{{first_name}}, sepetine özel %30 indirim seni bekliyor",
			"body":    "Merhaba {{first_name}},\n\nSepetine eklediğin ürünleri unutmadık. Bugüne özel %30 indirimle siparişini şimdi tamamlayabilirsin.\n\nKeyifli alışverişler!",
		},
	},
	"en": map[string]any{
		"sms": map[string]string{"body": "Hi {{first_name}}, the items in your cart are waiting! Complete your order today with 30% off."},
		"email": map[string]string{
			"subject": "{{first_name}}, 30% off the items in your cart",
			"body":    "Hi {{first_name}},\n\nYou left something in your cart. Complete your order today and get 30% off.\n\nHappy shopping!",
		},
	},
	"de": map[string]any{
		"sms": map[string]string{"body": "Hallo {{first_name}}, dein Warenkorb wartet! Schließ deine Bestellung heute mit 30% Rabatt ab."},
		"email": map[string]string{
			"subject": "{{first_name}}, 30% Rabatt auf deinen Warenkorb",
			"body":    "Hallo {{first_name}},\n\ndu hast noch etwas im Warenkorb. Schließ deine Bestellung heute ab und spare 30%.\n\nViel Spaß beim Einkaufen!",
		},
	},
}

// cannedSMSB is the B variant's SMS: same offer as A, a different call to action.
var cannedSMSB = map[string]string{
	"tr": "{{first_name}}, %30 indirim sadece bugün! Sepetindekiler tükenmeden siparişini şimdi tamamla.",
	"en": "{{first_name}}, 30% off today only! Complete your order before the items in your cart sell out.",
	"de": "{{first_name}}, nur heute 30% Rabatt! Bestell jetzt, bevor die Artikel in deinem Warenkorb weg sind.",
}

// cannedSubjectB is used when the rule has no SMS channel.
var cannedSubjectB = map[string]string{
	"tr": "Son şans {{first_name}}: sepetine %30 indirim bugün bitiyor",
	"en": "Last chance {{first_name}}: 30% off your cart ends today",
	"de": "Letzte Chance {{first_name}}: 30% Rabatt auf deinen Warenkorb endet heute",
}

// canned returns the sample answer: the rule, the copy (A) for the languages the schema
// requires, or a B variant built from the control A in the request. B changes the SMS and,
// when email is a channel, the subject.
func canned(req Request) string {
	switch req.Kind {
	case "rule":
		return cannedRule
	case "variant":
		return cannedVariant(req)
	}
	var schema struct {
		Required []string `json:"required"`
	}
	json.Unmarshal(req.Schema, &schema)
	a := map[string]any{}
	for _, l := range schema.Required {
		if v, ok := cannedVariants[strings.ToLower(l)]; ok {
			a[l] = v
		}
	}
	out, _ := json.Marshal(a)
	return string(out)
}

func cannedVariant(req Request) string {
	var schema struct {
		Properties struct {
			Varies struct {
				Items struct {
					Enum []string `json:"enum"`
				} `json:"items"`
			} `json:"varies"`
		} `json:"properties"`
	}
	json.Unmarshal(req.Schema, &schema)
	var a map[string]struct {
		SMS   map[string]string `json:"sms"`
		Email map[string]string `json:"email"`
	}
	if len(req.Turns) > 0 {
		text := req.Turns[0].Text
		if i, j := strings.Index(text, "<control>"), strings.Index(text, "</control>"); i >= 0 && j > i {
			json.Unmarshal([]byte(text[i+len("<control>"):j]), &a)
		}
	}
	var varies []string
	for _, e := range schema.Properties.Varies.Items.Enum {
		if e == "sms_body" || e == "email_subject" {
			varies = append(varies, e)
		}
	}
	b := map[string]any{}
	for l, v := range a {
		sms, email := maps.Clone(v.SMS), maps.Clone(v.Email)
		for _, e := range varies {
			if e == "sms_body" {
				sms["body"] = cannedSMSB[strings.ToLower(l)]
			} else {
				email["subject"] = cannedSubjectB[strings.ToLower(l)]
			}
		}
		b[l] = map[string]any{"sms": sms, "email": email}
	}
	out, _ := json.Marshal(map[string]any{"varies": varies, "content": b})
	return string(out)
}
