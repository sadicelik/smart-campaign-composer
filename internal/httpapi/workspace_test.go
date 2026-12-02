package httpapi_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/sadicelik/smart-campaign-composer/internal/llm"
)

// doList is do for endpoints that answer a JSON array.
func doList(t *testing.T, url string) []map[string]any {
	t.Helper()
	resp, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out []map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("GET %s: %v", url, err)
	}
	return out
}

func status(t *testing.T, method, url string, body any) int {
	t.Helper()
	b, _ := json.Marshal(body)
	req, _ := http.NewRequest(method, url, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	return resp.StatusCode
}

var istanbulRule = map[string]any{
	"conditions":  []any{map[string]any{"field": "city", "op": "eq", "value": "İstanbul"}},
	"channels":    []any{"sms", "email"},
	"unsupported": []any{},
}

func TestSegmentsAPI(t *testing.T) {
	srv := newServer(t, llm.NewFake())
	api := srv.URL + "/api/segments"

	code, s := do(t, "POST", api, map[string]any{"name": "İstanbul all", "rule": istanbulRule})
	if code != 201 {
		t.Fatalf("create: %d %v", code, s)
	}
	id := itoa(num(s["id"]))
	var found map[string]any
	for _, x := range doList(t, api) {
		if x["name"] == "İstanbul all" {
			found = x
		}
	}
	if found == nil || num(found["count"].(map[string]any)["total"]) == 0 {
		t.Fatalf("listed segment = %v", found)
	}
	if code, e := do(t, "POST", api, map[string]any{"name": "istanbul ALL", "rule": istanbulRule}); code != 409 || e["error"] != "name_taken" {
		t.Fatalf("case-insensitive duplicate: %d %v", code, e)
	}
	bad := map[string]any{"conditions": []any{map[string]any{"field": "password", "op": "eq", "value": "x"}}, "channels": []any{"sms"}, "unsupported": []any{}}
	if code, e := do(t, "PUT", api+"/"+id, map[string]any{"name": "x", "rule": bad}); code != 422 || e["error"] != "invalid_rule" {
		t.Fatalf("off-whitelist rule: %d %v", code, e)
	}
	if code, e := do(t, "POST", api, map[string]any{"name": "", "rule": istanbulRule}); code != 400 {
		t.Fatalf("empty name: %d %v", code, e)
	}
	if c := status(t, "DELETE", api+"/"+id, nil); c != 204 {
		t.Fatalf("delete: %d", c)
	}
	if c := status(t, "DELETE", api+"/"+id, nil); c != 404 {
		t.Fatalf("delete again: %d", c)
	}
}

func TestAudienceCount(t *testing.T) {
	srv := newServer(t, llm.NewFake())
	code, c := do(t, "POST", srv.URL+"/api/campaigns", map[string]any{"brief": brief})
	if code != 201 {
		t.Fatal(code, c)
	}
	code, n := do(t, "POST", srv.URL+"/api/audience/count", map[string]any{"rule": c["rule"]})
	if code != 200 {
		t.Fatalf("count: %d %v", code, n)
	}
	want := c["counts"].(map[string]any)
	if num(n["total"]) != num(want["total"]) || num(n["sms"]) != num(want["sms"]) || num(n["email"]) != num(want["email"]) {
		t.Fatalf("count %v, campaign counts %v", n, want)
	}
	if ppl, _ := n["sample"].([]any); len(ppl) == 0 || len(ppl) > 6 || ppl[0].(map[string]any)["first_name"] == "" {
		t.Fatalf("sample = %v, want 1-6 matching people", n["sample"])
	}
	bad := map[string]any{"conditions": []any{map[string]any{"field": "password", "op": "eq", "value": "x"}}, "channels": []any{"sms"}, "unsupported": []any{}}
	if code, e := do(t, "POST", srv.URL+"/api/audience/count", map[string]any{"rule": bad}); code != 422 || e["error"] != "invalid_rule" {
		t.Fatalf("bad rule: %d %v", code, e)
	}
}

func TestTemplatesAPI(t *testing.T) {
	srv := newServer(t, llm.NewFake())
	api := srv.URL + "/api/templates"
	if len(doList(t, api)) < 4 {
		t.Fatal("seeded templates missing")
	}
	code, tp := do(t, "POST", api, map[string]any{"name": "Promo", "brief": "Short brief."})
	if code != 201 {
		t.Fatal(code, tp)
	}
	id := itoa(num(tp["id"]))
	if code, e := do(t, "PUT", api+"/"+id, map[string]any{"name": "Promo", "brief": strings.Repeat("a", 2001)}); code != 400 {
		t.Fatalf("long brief: %d %v", code, e)
	}
	if code, e := do(t, "PUT", api+"/"+id, map[string]any{"name": "Promo 2", "brief": "New."}); code != 200 || e["name"] != "Promo 2" {
		t.Fatalf("update: %d %v", code, e)
	}
	if c := status(t, "DELETE", api+"/"+id, nil); c != 204 {
		t.Fatalf("delete: %d", c)
	}
}

func TestSettingsAPI(t *testing.T) {
	srv := newServer(t, llm.NewFake())
	api := srv.URL + "/api/settings"
	code, s := do(t, "GET", api, nil)
	if code != 200 {
		t.Fatal(code, s)
	}
	if num(s["rules"].(map[string]any)["rate_per_channel"]) != 100 {
		t.Fatalf("rules = %v", s["rules"])
	}
	set := s["settings"].(map[string]any)
	valid := map[string]any{"workspace_name": set["workspace_name"], "sms_sender": "MARKA", "email_from_name": "Marka", "email_from_address": "hi@marka.example.com"}

	for field, bad := range map[string]any{"sms_sender": "1BAD", "email_from_address": "a@gmail.com", "email_from_name": "Shop\r\nBcc: x@evil.com", "workspace_name": "W\u0000"} {
		in := map[string]any{}
		for k, v := range valid {
			in[k] = v
		}
		in[field] = bad
		code, e := do(t, "PUT", api, in)
		if code != 400 || !strings.Contains(toJSON(e["details"]), field) {
			t.Fatalf("%s=%v: %d %v", field, bad, code, e)
		}
	}
	if code, e := do(t, "PUT", api, valid); code != 200 {
		t.Fatalf("valid put: %d %v", code, e)
	}
	_, s = do(t, "GET", api, nil)
	if s["settings"].(map[string]any)["sms_sender"] != "MARKA" {
		t.Fatalf("not persisted: %v", s)
	}
}

func toJSON(v any) string { b, _ := json.Marshal(v); return string(b) }

func TestDuplicateCampaignAPI(t *testing.T) {
	fake := llm.NewFake()
	srv := newServer(t, fake)
	api := srv.URL + "/api/campaigns"
	_, c := do(t, "POST", api, map[string]any{"brief": brief})
	id := itoa(num(c["id"]))
	sse(t, api+"/"+id+"/generate", "done")
	_, orig := do(t, "GET", api+"/"+id, nil)
	calls := len(fake.Requests)

	code, d := do(t, "POST", api+"/"+id+"/duplicate", nil)
	if code != 201 {
		t.Fatalf("duplicate: %d %v", code, d)
	}
	if len(fake.Requests) != calls {
		t.Fatal("duplicate called the LLM")
	}
	if d["id"] == orig["id"] || d["status"] != "draft" || toJSON(d["content"]) != toJSON(orig["content"]) || toJSON(d["rule"]) != toJSON(orig["rule"]) {
		t.Fatalf("copy %v\norig %v", d, orig)
	}
	if code, _ := do(t, "POST", api+"/999999/duplicate", nil); code != 404 {
		t.Fatalf("missing: %d", code)
	}
}

func TestListHasChannels(t *testing.T) {
	srv := newServer(t, llm.NewFake())
	do(t, "POST", srv.URL+"/api/campaigns", map[string]any{"brief": brief})
	rows := doList(t, srv.URL+"/api/campaigns")
	if len(rows) == 0 || len(rows[0]["channels"].([]any)) == 0 {
		t.Fatalf("rows = %v", rows)
	}
}

func TestCampaignNameAPI(t *testing.T) {
	srv := newServer(t, llm.NewFake())
	code, c := do(t, "POST", srv.URL+"/api/campaigns", map[string]any{"brief": brief})
	if code != 201 || c["name"] != "Sepet hatırlatma · İstanbul" {
		t.Fatalf("create: %d name=%v", code, c["name"])
	}
	idURL := srv.URL + "/api/campaigns/" + itoa(num(c["id"]))
	v := num(c["version"])
	if code, e := do(t, "PUT", idURL+"/name", map[string]any{"name": " ", "version": v}); code != 400 {
		t.Fatalf("blank name: %d %v", code, e)
	}
	code, out := do(t, "PUT", idURL+"/name", map[string]any{"name": "  Yaz kampanyası ", "version": v})
	if code != 200 || out["name"] != "Yaz kampanyası" || num(out["version"]) != v+1 {
		t.Fatalf("rename: %d %v", code, out)
	}
	if code, _ := do(t, "PUT", idURL+"/name", map[string]any{"name": "x", "version": v}); code != 409 {
		t.Fatalf("stale rename: %d", code)
	}
	rows := doList(t, srv.URL+"/api/campaigns")
	if rows[0]["name"] != "Yaz kampanyası" {
		t.Fatalf("list row = %v", rows[0])
	}
}
