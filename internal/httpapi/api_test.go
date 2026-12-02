package httpapi_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/sadicelik/smart-campaign-composer/internal/compose"
	"github.com/sadicelik/smart-campaign-composer/internal/httpapi"
	"github.com/sadicelik/smart-campaign-composer/internal/llm"
	"github.com/sadicelik/smart-campaign-composer/internal/send"
	"github.com/sadicelik/smart-campaign-composer/internal/store"
	"github.com/sadicelik/smart-campaign-composer/internal/testutil"
)

const brief = "Son 30 günde sepetine ürün ekleyip alışveriş yapmayan İstanbul'daki kullanıcılara %30 indirim hatırlatması gönder."

func newServer(t *testing.T, fake *llm.Fake) *httptest.Server {
	t.Helper()
	db := testutil.DB(t)
	if err := store.Seed(context.Background(), db, 400, rand.New(rand.NewPCG(5, 6))); err != nil {
		t.Fatal(err)
	}
	s := &httpapi.Server{DB: db, Gen: compose.Generator{LLM: fake}, LLMName: fake.Name(), Metrics: send.NewMetrics()}
	srv := httptest.NewServer(s.Handler())
	t.Cleanup(srv.Close)
	return srv
}

func do(t *testing.T, method, url string, body any) (int, map[string]any) {
	t.Helper()
	var r io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		r = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, url, r)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var out map[string]any
	json.NewDecoder(resp.Body).Decode(&out)
	return resp.StatusCode, out
}

// sse reads events from url until one named stop arrives; returns names and data.
func sse(t *testing.T, url, stop string) (names []string, data []map[string]any) {
	t.Helper()
	resp, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if ct := resp.Header.Get("Content-Type"); !strings.HasPrefix(ct, "text/event-stream") {
		t.Fatalf("content-type = %q", ct)
	}
	sc := bufio.NewScanner(resp.Body)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	var name string
	for sc.Scan() {
		line := sc.Text()
		switch {
		case strings.HasPrefix(line, "event: "):
			name = strings.TrimPrefix(line, "event: ")
		case strings.HasPrefix(line, "data: "):
			var d map[string]any
			json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), &d)
			names, data = append(names, name), append(data, d)
			if name == stop || name == "error" {
				return
			}
		}
	}
	return
}

func num(v any) int { f, _ := v.(float64); return int(f) }

func TestCampaignFlow(t *testing.T) {
	srv := newServer(t, llm.NewFake())
	api := srv.URL + "/api/campaigns"

	code, c := do(t, "POST", api, map[string]any{"brief": brief})
	if code != 201 {
		t.Fatalf("create: %d %v", code, c)
	}
	id := num(c["id"])
	counts := c["counts"].(map[string]any)
	if num(counts["total"]) == 0 || len(c["description"].([]any)) == 0 {
		t.Fatalf("create response: %v", c)
	}
	idURL := api + "/" + itoa(id)

	names, data := sse(t, idURL+"/generate", "done")
	deltas := 0
	for _, n := range names {
		if n == "delta" {
			deltas++
		}
	}
	last := data[len(data)-1]
	if names[len(names)-1] != "done" || deltas < 2 || len(last["errors"].([]any)) != 0 {
		t.Fatalf("generate: names=%v last=%v", names, last)
	}
	version := num(last["version"])
	cont := last["content"].(map[string]any)

	// Marketer makes the SMS too long: saved, but reported and not approvable.
	tr := cont["tr"].(map[string]any)
	tr["sms"] = map[string]any{"body": strings.Repeat("a", 200)}
	code, v := do(t, "PUT", idURL+"/content", map[string]any{"content": cont, "version": version})
	if code != 200 || !hasPath(v["errors"], "tr.sms.body") {
		t.Fatalf("put content: %d %v", code, v)
	}
	version = num(v["version"])
	if code, _ := do(t, "POST", idURL+"/approve", map[string]any{"version": version}); code != 422 {
		t.Fatalf("approve invalid content: %d, want 422", code)
	}

	tr["sms"] = map[string]any{"body": "Merhaba {{first_name}}, %30 indirim seni bekliyor."}
	_, v = do(t, "PUT", idURL+"/content", map[string]any{"content": cont, "version": version})
	version = num(v["version"])
	code, a := do(t, "POST", idURL+"/approve", map[string]any{"version": version})
	if code != 202 || num(a["created"]) == 0 {
		t.Fatalf("approve: %d %v", code, a)
	}
	if code, _ := do(t, "POST", idURL+"/approve", map[string]any{"version": version}); code != 409 {
		t.Fatalf("second approve: %d, want 409", code)
	}
	if code, _ := do(t, "PUT", idURL+"/rule", map[string]any{"rule": c["rule"], "version": version + 1}); code != 409 {
		t.Fatalf("rule edit after approve: %d, want 409", code)
	}

	names, data = sse(t, idURL+"/events", "status")
	if names[0] != "status" || data[0]["per_channel"] == nil {
		t.Fatalf("events: %v %v", names, data)
	}
	req, _ := http.NewRequest("GET", api, nil)
	resp, _ := http.DefaultClient.Do(req)
	var list []map[string]any
	json.NewDecoder(resp.Body).Decode(&list)
	resp.Body.Close()
	if len(list) != 1 || list[0]["status"] != "approved" {
		t.Fatalf("list: %v", list)
	}
}

func TestUnsupportedBrief(t *testing.T) {
	srv := newServer(t, llm.NewFake(llm.Reply{Text: `{"conditions":[],"channels":["sms"],"unsupported":["ayakkabı seven"],"name":"Test"}`}))
	code, out := do(t, "POST", srv.URL+"/api/campaigns", map[string]any{"brief": "ayakkabı seven kullanıcılar"})
	if code != 422 || out["error"] != "unsupported" || out["details"].([]any)[0] != "ayakkabı seven" {
		t.Fatalf("%d %v", code, out)
	}
}

func TestBadRequests(t *testing.T) {
	srv := newServer(t, llm.NewFake(llm.Reply{Err: llm.ErrRefused}))
	if code, _ := do(t, "POST", srv.URL+"/api/campaigns", map[string]any{"brief": "  "}); code != 400 {
		t.Fatalf("empty brief: %d", code)
	}
	if code, out := do(t, "POST", srv.URL+"/api/campaigns", map[string]any{"brief": brief}); code != 502 || out["error"] != "llm_refused" {
		t.Fatalf("refusal: %d %v", code, out)
	}
	if code, _ := do(t, "GET", srv.URL+"/api/campaigns/999", nil); code != 404 {
		t.Fatalf("missing campaign: %d", code)
	}
}

// A cut-off answer (max_tokens) is not a network failure: say so, so the marketer shortens the brief (#71).
func TestTruncatedAnswerIsNamed(t *testing.T) {
	srv := newServer(t, llm.NewFake(llm.Reply{Err: llm.ErrTruncated}))
	code, out := do(t, "POST", srv.URL+"/api/campaigns", map[string]any{"brief": brief})
	if code != 502 || out["error"] != "llm_truncated" {
		t.Fatalf("%d %v", code, out)
	}
}

func TestRuleEditRecounts(t *testing.T) {
	srv := newServer(t, llm.NewFake())
	_, c := do(t, "POST", srv.URL+"/api/campaigns", map[string]any{"brief": brief})
	idURL := srv.URL + "/api/campaigns/" + itoa(num(c["id"]))
	rule := c["rule"].(map[string]any)
	rule["conditions"] = []any{} // everyone
	code, v := do(t, "PUT", idURL+"/rule", map[string]any{"rule": rule, "version": num(c["version"])})
	if code != 200 || num(v["counts"].(map[string]any)["total"]) != 400 {
		t.Fatalf("rule edit: %d %v", code, v)
	}
	rule["conditions"] = []any{map[string]any{"field": "gender", "op": "eq", "value": "f"}}
	if code, out := do(t, "PUT", idURL+"/rule", map[string]any{"rule": rule, "version": num(v["version"])}); code != 422 || out["error"] != "invalid_rule" {
		t.Fatalf("invalid rule edit: %d %v", code, out)
	}
}

func TestHealthMetricsMeta(t *testing.T) {
	srv := newServer(t, llm.NewFake())
	if code, out := do(t, "GET", srv.URL+"/healthz", nil); code != 200 || out["db"] != "ok" {
		t.Fatalf("healthz: %d %v", code, out)
	}
	if _, out := do(t, "GET", srv.URL+"/api/meta", nil); out["llm"] != "mock" {
		t.Fatalf("meta: %v", out)
	}
	resp, err := http.Get(srv.URL + "/metrics")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if !strings.Contains(string(b), "queue_depth") || !strings.Contains(string(b), "messages_sent_total") {
		t.Fatalf("metrics:\n%s", b)
	}
}

func hasPath(errs any, path string) bool {
	list, _ := errs.([]any)
	for _, e := range list {
		if m, _ := e.(map[string]any); m["path"] == path {
			return true
		}
	}
	return false
}

func itoa(n int) string { b, _ := json.Marshal(n); return string(b) }

func TestGenerateErrorsArriveAsSSE(t *testing.T) {
	srv := newServer(t, llm.NewFake(llm.Reply{Text: `{"conditions":[{"field":"city","op":"eq","value":"Atlantis"}],"channels":["sms"],"unsupported":[],"name":"Test"}`}))
	_, c := do(t, "POST", srv.URL+"/api/campaigns", map[string]any{"brief": "Atlantis"})
	names, data := sse(t, srv.URL+"/api/campaigns/"+itoa(num(c["id"]))+"/generate", "done")
	if len(names) != 1 || names[0] != "error" || data[0]["error"] != "empty_audience" {
		t.Fatalf("names=%v data=%v", names, data)
	}
}

func raw(t *testing.T, method, url, ctype, origin, body string) int {
	t.Helper()
	req, _ := http.NewRequest(method, url, strings.NewReader(body))
	if ctype != "" {
		req.Header.Set("Content-Type", ctype)
	}
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	return resp.StatusCode
}

func TestCrossSiteRequestsRejected(t *testing.T) {
	srv := newServer(t, llm.NewFake())
	api := srv.URL + "/api/campaigns"
	body := `{"brief":"` + brief + `"}`
	if code := raw(t, "POST", api, "text/plain", "", body); code != 415 {
		t.Fatalf("text/plain POST: %d, want 415", code)
	}
	if code := raw(t, "POST", api, "application/json", "https://evil.example", body); code != 403 {
		t.Fatalf("cross-origin POST: %d, want 403", code)
	}
	if code := raw(t, "POST", api, "application/json", srv.URL, body); code != 201 {
		t.Fatalf("same-origin POST: %d, want 201", code)
	}
	if code := raw(t, "GET", api+"/1/generate", "", "https://evil.example", ""); code != 403 {
		t.Fatalf("cross-origin generate: %d, want 403", code)
	}
	if code := raw(t, "POST", api, "application/json", "", `{"brief":"x"} trailing`); code != 400 {
		t.Fatalf("trailing data: %d, want 400", code)
	}
}

func TestRebindingAndCrossSiteFetchRejected(t *testing.T) {
	srv := newServer(t, llm.NewFake())
	api := srv.URL + "/api/campaigns"
	// DNS rebinding: attacker domain resolves to us, so Host and Origin agree but are not ours.
	req, _ := http.NewRequest("POST", api, strings.NewReader(`{"brief":"x"}`))
	req.Host = "evil.example:8080"
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "http://evil.example:8080")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 403 {
		t.Fatalf("rebinding host: %d, want 403", resp.StatusCode)
	}
	// <img src=…/generate> from another site sends no Origin, but browsers mark it cross-site.
	req, _ = http.NewRequest("GET", api+"/1/generate", nil)
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 403 {
		t.Fatalf("cross-site fetch of generate: %d, want 403", resp.StatusCode)
	}
	// Another localhost port (e.g. a dev server on :3000) is "same-site", not "same-origin".
	req, _ = http.NewRequest("GET", api+"/1/generate", nil)
	req.Header.Set("Sec-Fetch-Site", "same-site")
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 403 {
		t.Fatalf("same-site fetch of generate: %d, want 403", resp.StatusCode)
	}
	// Writing a B variant also spends a model call and saves: same rule as generate.
	req, _ = http.NewRequest("GET", api+"/1/variant", nil)
	req.Header.Set("Sec-Fetch-Site", "cross-site")
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != 403 {
		t.Fatalf("cross-site fetch of variant: %d, want 403", resp.StatusCode)
	}
}

// readyCampaign creates a campaign with generated content and returns its URL and version.
func readyCampaign(t *testing.T, srv *httptest.Server) (string, int) {
	t.Helper()
	_, c := do(t, "POST", srv.URL+"/api/campaigns", map[string]any{"brief": brief})
	idURL := srv.URL + "/api/campaigns/" + itoa(num(c["id"]))
	_, data := sse(t, idURL+"/generate", "done")
	return idURL, num(data[len(data)-1]["version"])
}

func TestScheduleViaAPI(t *testing.T) {
	srv := newServer(t, llm.NewFake())
	idURL, v := readyCampaign(t, srv)
	at := time.Now().Add(2 * time.Hour).Truncate(time.Second)
	local := at.In(time.FixedZone("TRT", 3*3600)).Format(time.RFC3339) // e.g. ...T14:00:00+03:00
	code, out := do(t, "POST", idURL+"/approve", map[string]any{"version": v, "send_at": local})
	if code != 202 || out["status"] != "scheduled" || num(out["created"]) == 0 {
		t.Fatalf("approve: %d %v", code, out)
	}
	_, c := do(t, "GET", idURL, nil)
	got, err := time.Parse(time.RFC3339, c["send_at"].(string))
	if c["status"] != "scheduled" || err != nil || !got.Equal(at) {
		t.Fatalf("campaign: status=%v send_at=%v (%v), want scheduled %v", c["status"], c["send_at"], err, at.UTC())
	}
	names, data := sse(t, idURL+"/events", "status")
	if names[0] != "status" || data[0]["campaign_status"] != "scheduled" || data[0]["send_at"] == nil {
		t.Fatalf("events: %v", data[0])
	}
}

func TestScheduleRejectsBadTime(t *testing.T) {
	srv := newServer(t, llm.NewFake())
	idURL, v := readyCampaign(t, srv)
	past := time.Now().Add(-time.Hour).Format(time.RFC3339)
	if code, out := do(t, "POST", idURL+"/approve", map[string]any{"version": v, "send_at": past}); code != 422 || out["error"] != "bad_send_at" {
		t.Fatalf("past send_at: %d %v", code, out)
	}
	if code, _ := do(t, "POST", idURL+"/approve", map[string]any{"version": v, "send_at": "tomorrow"}); code != 400 {
		t.Fatalf("unparseable send_at: %d, want 400", code)
	}
	if code, out := do(t, "POST", idURL+"/approve", map[string]any{"version": v, "send_at": "0001-01-01T00:00:00Z"}); code != 422 || out["error"] != "bad_send_at" {
		t.Fatalf("zero send_at must not mean send now: %d %v", code, out)
	}
}

func TestCancelViaAPI(t *testing.T) {
	srv := newServer(t, llm.NewFake())
	idURL, v := readyCampaign(t, srv)
	do(t, "POST", idURL+"/approve", map[string]any{"version": v, "send_at": time.Now().Add(time.Hour).Format(time.RFC3339)})
	code, c := do(t, "POST", idURL+"/cancel", map[string]any{"version": v + 1})
	if code != 200 || c["status"] != "draft" {
		t.Fatalf("cancel: %d %v", code, c)
	}
	if code, out := do(t, "POST", idURL+"/cancel", map[string]any{"version": num(c["version"])}); code != 409 || out["error"] != "conflict" {
		t.Fatalf("second cancel: %d %v", code, out)
	}
}

func TestUpdateBriefKeepsTheCampaign(t *testing.T) {
	fake := llm.NewFake()
	srv := newServer(t, fake)
	idURL, v := readyCampaign(t, srv)

	code, c := do(t, "PUT", idURL+"/brief", map[string]any{"brief": "Ankara'daki kullanıcılara %20 indirim", "version": v})
	if code != 200 || c["brief"] != "Ankara'daki kullanıcılara %20 indirim" || c["content"] != nil || num(c["version"]) != v+1 {
		t.Fatalf("update brief: %d brief=%v content=%v version=%v", code, c["brief"], c["content"], c["version"])
	}
	if !strings.HasSuffix(idURL, "/"+itoa(num(c["id"]))) {
		t.Fatalf("update created a different campaign: %v", c["id"])
	}
	req, _ := http.NewRequest("GET", srv.URL+"/api/campaigns", nil)
	resp, _ := http.DefaultClient.Do(req)
	var list []map[string]any
	json.NewDecoder(resp.Body).Decode(&list)
	resp.Body.Close()
	if len(list) != 1 {
		t.Fatalf("campaigns = %d, want 1", len(list))
	}
	if code, _ := do(t, "PUT", idURL+"/brief", map[string]any{"brief": "x", "version": v}); code != 409 {
		t.Fatalf("stale version: %d, want 409", code)
	}
	if code, _ := do(t, "PUT", idURL+"/brief", map[string]any{"brief": "  ", "version": v + 1}); code != 400 {
		t.Fatalf("empty brief: %d, want 400", code)
	}
}

func TestUpdateBriefUnsupportedLeavesCampaignAlone(t *testing.T) {
	fake := llm.NewFake()
	srv := newServer(t, fake)
	idURL, v := readyCampaign(t, srv)
	_, before := do(t, "GET", idURL, nil)
	fake.Script(llm.Reply{Text: `{"conditions":[],"channels":["sms"],"unsupported":["ayakkabı seven"],"name":"Test"}`})
	code, out := do(t, "PUT", idURL+"/brief", map[string]any{"brief": "ayakkabı seven kullanıcılar", "version": v})
	if code != 422 || out["error"] != "unsupported" {
		t.Fatalf("unsupported: %d %v", code, out)
	}
	_, after := do(t, "GET", idURL, nil)
	if after["brief"] != before["brief"] || num(after["version"]) != num(before["version"]) {
		t.Fatalf("campaign changed on a refused brief: %v → %v", before["brief"], after["brief"])
	}
}

func TestUpdateBriefAfterApproveConflicts(t *testing.T) {
	srv := newServer(t, llm.NewFake())
	idURL, v := readyCampaign(t, srv)
	if code, _ := do(t, "POST", idURL+"/approve", map[string]any{"version": v}); code != 202 {
		t.Fatalf("approve: %d", code)
	}
	if code, _ := do(t, "PUT", idURL+"/brief", map[string]any{"brief": "yeni brief", "version": v + 1}); code != 409 {
		t.Fatalf("brief after approve: %d, want 409", code)
	}
}

// withB writes a B variant for the campaign and returns the new version.
func withB(t *testing.T, idURL string) int {
	t.Helper()
	_, data := sse(t, idURL+"/variant", "done")
	return num(data[len(data)-1]["version"])
}

func TestGenerateWritesNoB(t *testing.T) {
	srv := newServer(t, llm.NewFake())
	idURL, _ := readyCampaign(t, srv)
	_, c := do(t, "GET", idURL, nil)
	if c["content"] == nil || c["content_b"] != nil {
		t.Fatalf("campaign = %v, want drafts without an A/B variant", c)
	}
	if errs := c["errors"].([]any); len(errs) != 0 {
		t.Fatalf("canned copy has errors: %v", errs)
	}
}

func TestVariantWritesOneElementPerChannel(t *testing.T) {
	srv := newServer(t, llm.NewFake())
	idURL, v := readyCampaign(t, srv)
	names, data := sse(t, idURL+"/variant", "done")
	done := data[len(data)-1]
	if names[0] != "delta" || num(done["version"]) != v+1 || len(done["errors"].([]any)) != 0 {
		t.Fatalf("events %v, done = %v", names, done)
	}
	_, c := do(t, "GET", idURL, nil)
	b, _ := c["content_b"].(map[string]any)
	if b == nil || toJSON(b["varies"]) != `["sms_body","email_subject"]` || len(c["errors"].([]any)) != 0 {
		t.Fatalf("campaign = %v", c)
	}
}

func TestVariantStartsFromTheEditedA(t *testing.T) {
	srv := newServer(t, llm.NewFake())
	idURL, v := readyCampaign(t, srv)
	_, c := do(t, "GET", idURL, nil)
	a := c["content"].(map[string]any)
	for _, l := range a {
		l.(map[string]any)["email"].(map[string]any)["body"] = "Benim yazdığım gövde."
	}
	if code, out := do(t, "PUT", idURL+"/content", map[string]any{"content": a, "version": v}); code != 200 {
		t.Fatalf("put: %d %v", code, out)
	}
	withB(t, idURL)
	_, c = do(t, "GET", idURL, nil)
	for _, l := range c["content_b"].(map[string]any)["content"].(map[string]any) {
		if body := l.(map[string]any)["email"].(map[string]any)["body"]; body != "Benim yazdığım gövde." {
			t.Fatalf("B email body = %q, want A's edited body", body)
		}
	}
}

func TestVariantNeedsDrafts(t *testing.T) {
	srv := newServer(t, llm.NewFake())
	_, c := do(t, "POST", srv.URL+"/api/campaigns", map[string]any{"brief": brief})
	names, data := sse(t, srv.URL+"/api/campaigns/"+itoa(num(c["id"]))+"/variant", "error")
	if names[len(names)-1] != "error" || data[len(data)-1]["error"] != "no_content" {
		t.Fatalf("events %v %v", names, data)
	}
}

func TestRegenerateDropsB(t *testing.T) {
	srv := newServer(t, llm.NewFake())
	idURL, _ := readyCampaign(t, srv)
	withB(t, idURL)
	_, data := sse(t, idURL+"/generate", "done")
	if done := data[len(data)-1]; done["content_b"] != nil || len(done["errors"].([]any)) != 0 {
		t.Fatalf("regenerate done = %v", done)
	}
}

// A B written for other channels cannot test the new ones; the rule change turns it off.
func TestChangingChannelsDropsB(t *testing.T) {
	srv := newServer(t, llm.NewFake())
	idURL, _ := readyCampaign(t, srv)
	v := withB(t, idURL)
	_, c := do(t, "GET", idURL, nil)
	rule := c["rule"].(map[string]any)
	rule["channels"] = []any{"email"}
	code, out := do(t, "PUT", idURL+"/rule", map[string]any{"rule": rule, "version": v})
	if code != 200 || out["content_b"] != nil || out["content"] == nil {
		t.Fatalf("put rule: %d content_b=%v", code, out["content_b"])
	}
	// The same channels keep B: only the audience changed.
	v = withB(t, idURL)
	_, c = do(t, "GET", idURL, nil)
	code, out = do(t, "PUT", idURL+"/rule", map[string]any{"rule": c["rule"], "version": v})
	if code != 200 || out["content_b"] == nil {
		t.Fatalf("same channels: %d content_b=%v", code, out["content_b"])
	}
}

func TestPutContentWithoutBMakesAOnly(t *testing.T) {
	srv := newServer(t, llm.NewFake())
	idURL, v := readyCampaign(t, srv)
	_, c := do(t, "GET", idURL, nil)
	code, out := do(t, "PUT", idURL+"/content", map[string]any{"content": c["content"], "version": v})
	if code != 200 || out["content_b"] != nil {
		t.Fatalf("put: %d content_b=%v", code, out["content_b"])
	}
}

func TestPutContentBreakingOneVariableShowsErrors(t *testing.T) {
	srv := newServer(t, llm.NewFake())
	idURL, _ := readyCampaign(t, srv)
	v := withB(t, idURL)
	_, c := do(t, "GET", idURL, nil)
	b := c["content_b"].(map[string]any)
	tr := b["content"].(map[string]any)["tr"].(map[string]any)
	tr["email"].(map[string]any)["body"] = "Başka bir gövde"
	code, out := do(t, "PUT", idURL+"/content", map[string]any{"content": c["content"], "content_b": b, "version": v})
	if code != 200 || !hasPath(out["errors"], "b.content.tr.email.body") {
		t.Fatalf("put: %d errors=%v", code, out["errors"])
	}
}

func TestPutBriefClearsB(t *testing.T) {
	fake := llm.NewFake()
	srv := newServer(t, fake)
	idURL, v := readyCampaign(t, srv)
	code, out := do(t, "PUT", idURL+"/brief", map[string]any{"brief": brief + " Kısa olsun.", "version": v})
	if code != 200 || out["content_b"] != nil || out["content"] != nil {
		t.Fatalf("put brief: %d content=%v content_b=%v", code, out["content"], out["content_b"])
	}
}

// The live view compares A and B on each channel, against the element B changed there.
func TestEventsCarryABPerChannel(t *testing.T) {
	srv := newServer(t, llm.NewFake())
	idURL, _ := readyCampaign(t, srv)
	v := withB(t, idURL)
	if code, out := do(t, "POST", idURL+"/approve", map[string]any{"version": v}); code != 202 {
		t.Fatalf("approve: %d %v", code, out)
	}
	_, data := sse(t, idURL+"/events", "status")
	ab, _ := data[0]["ab"].([]any)
	if len(ab) != 2 {
		t.Fatalf("ab = %v, want one comparison per channel", data[0]["ab"])
	}
	for i, want := range [][2]string{{"sms", "sms_body"}, {"email", "email_subject"}} {
		r := ab[i].(map[string]any)
		if r["channel"] != want[0] || r["varies"] != want[1] || r["verdict"] != "not significant yet" {
			t.Fatalf("ab[%d] = %v", i, r)
		}
		if vs := r["variants"].(map[string]any); vs["a"] == nil || vs["b"] == nil {
			t.Fatalf("variants = %v", vs)
		}
	}
}

func TestEventsNoABForAOnly(t *testing.T) {
	srv := newServer(t, llm.NewFake())
	idURL, v := readyCampaign(t, srv)
	_, c := do(t, "GET", idURL, nil)
	_, out := do(t, "PUT", idURL+"/content", map[string]any{"content": c["content"], "version": v})
	if code, out := do(t, "POST", idURL+"/approve", map[string]any{"version": num(out["version"])}); code != 202 {
		t.Fatalf("approve: %d %v", code, out)
	}
	_, data := sse(t, idURL+"/events", "status")
	if data[0]["ab"] != nil {
		t.Fatalf("ab = %v, want null for an A-only campaign", data[0]["ab"])
	}
}

func TestDeleteCampaignsViaAPI(t *testing.T) {
	srv := newServer(t, llm.NewFake())
	draftURL, _ := readyCampaign(t, srv)
	schedURL, v := readyCampaign(t, srv)
	do(t, "POST", schedURL+"/approve", map[string]any{"version": v, "send_at": time.Now().Add(time.Hour).Format(time.RFC3339)})
	_, d := do(t, "GET", draftURL, nil)
	_, s := do(t, "GET", schedURL, nil)

	code, out := do(t, "POST", srv.URL+"/api/campaigns/delete", map[string]any{"ids": []any{d["id"], s["id"]}})
	if code != 200 {
		t.Fatalf("delete: %d %v", code, out)
	}
	if got := out["deleted"].([]any); len(got) != 1 || num(got[0]) != num(d["id"]) {
		t.Fatalf("deleted %v, want only the draft %v", got, d["id"])
	}
	if got := out["kept"].([]any); len(got) != 1 || num(got[0]) != num(s["id"]) {
		t.Fatalf("kept %v, want the scheduled %v", got, s["id"])
	}
	if code, _ := do(t, "GET", draftURL, nil); code != 404 {
		t.Fatalf("deleted draft still served: %d", code)
	}
	if code, out := do(t, "POST", srv.URL+"/api/campaigns/delete", map[string]any{"ids": []any{}}); code != 400 {
		t.Fatalf("empty ids: %d %v", code, out)
	}
}
