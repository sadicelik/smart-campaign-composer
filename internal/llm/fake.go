package llm

import (
	"context"
	"encoding/json"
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

const cannedRule = `{"conditions":[{"field":"city","op":"eq","value":"İstanbul"},{"event":"cart_add","op":"did","within_days":30},{"event":"purchase","op":"did_not","within_days":30}],"channels":["sms","email"],"unsupported":[]}`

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
}

// canned returns the sample answer; for content it includes only the languages the schema requires.
func canned(req Request) string {
	if req.Kind == "rule" {
		return cannedRule
	}
	var schema struct {
		Required []string `json:"required"`
	}
	json.Unmarshal(req.Schema, &schema)
	out := map[string]any{}
	for _, l := range schema.Required {
		if v, ok := cannedVariants[strings.ToLower(l)]; ok {
			out[l] = v
		}
	}
	b, _ := json.Marshal(out)
	return string(b)
}
