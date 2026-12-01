package mockprovider

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
)

func post(t *testing.T, srv *httptest.Server, path, key, body string) *http.Response {
	t.Helper()
	req, _ := http.NewRequest("POST", srv.URL+path, strings.NewReader(body))
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	return resp
}

func stats(t *testing.T, srv *httptest.Server) Stats {
	t.Helper()
	resp, err := http.Get(srv.URL + "/stats")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var s Stats
	json.NewDecoder(resp.Body).Decode(&s)
	return s
}

const sms = `{"to":"+905550000001","from":"SHOP","body":"Merhaba"}`

func TestDuplicateKeyDeliversOnce(t *testing.T) {
	srv := httptest.NewServer(New(Config{}))
	defer srv.Close()
	for range 3 {
		if r := post(t, srv, "/sms", "msg-1", sms); r.StatusCode != 202 {
			t.Fatalf("status = %d", r.StatusCode)
		}
	}
	s := stats(t, srv)
	if s.Deliveries["msg-1"] != 1 || s.ByRecipient["sms:+905550000001"] != 1 {
		t.Fatalf("stats = %+v", s)
	}
}

func TestMissingKeyOrBadBody(t *testing.T) {
	srv := httptest.NewServer(New(Config{}))
	defer srv.Close()
	if r := post(t, srv, "/sms", "", sms); r.StatusCode != 400 {
		t.Fatalf("no key: status = %d", r.StatusCode)
	}
	if r := post(t, srv, "/email", "k", `{"to":"a@example.com","body":"x"}`); r.StatusCode != 400 {
		t.Fatalf("email without subject: status = %d", r.StatusCode)
	}
}

// A message without a sender is still delivered (an older API mid-deploy must not lose it for good),
// and counted under "(none)" so a test can see it.
func TestMissingFromCounted(t *testing.T) {
	srv := httptest.NewServer(New(Config{}))
	defer srv.Close()
	if r := post(t, srv, "/sms", "k1", `{"to":"+905550000001","body":"x"}`); r.StatusCode != 202 {
		t.Fatalf("no from: status = %d", r.StatusCode)
	}
	if r := post(t, srv, "/sms", "k2", sms); r.StatusCode != 202 {
		t.Fatalf("with from: status = %d", r.StatusCode)
	}
	if s := stats(t, srv); s.BySender["sms:SHOP"] != 1 || s.BySender["sms:(none)"] != 1 {
		t.Fatalf("by_sender = %v", s.BySender)
	}
}

func TestFailRate(t *testing.T) {
	srv := httptest.NewServer(New(Config{FailRate: 1}))
	defer srv.Close()
	if r := post(t, srv, "/sms", "k", sms); r.StatusCode < 500 {
		t.Fatalf("status = %d, want 5xx", r.StatusCode)
	}
	if s := stats(t, srv); s.Deliveries["k"] != 0 {
		t.Fatal("failed request must not count as delivered")
	}
}

func TestRateLimitRate(t *testing.T) {
	srv := httptest.NewServer(New(Config{RateLimitRate: 1}))
	defer srv.Close()
	r := post(t, srv, "/sms", "k", sms)
	if r.StatusCode != 429 || r.Header.Get("Retry-After") == "" {
		t.Fatalf("status = %d retry-after = %q", r.StatusCode, r.Header.Get("Retry-After"))
	}
}

func TestMaxRPS(t *testing.T) {
	srv := httptest.NewServer(New(Config{MaxRPS: 5}))
	defer srv.Close()
	limited := 0
	for i := range 20 {
		if post(t, srv, "/sms", "k"+string(rune('a'+i)), sms).StatusCode == 429 {
			limited++
		}
	}
	if limited == 0 {
		t.Fatal("20 instant requests at MaxRPS 5 must hit 429")
	}
}

func TestTimeoutStillDelivers(t *testing.T) {
	srv := httptest.NewServer(New(Config{TimeoutRate: 1, TimeoutSleep: 300 * time.Millisecond}))
	defer srv.Close()
	client := http.Client{Timeout: 50 * time.Millisecond}
	req, _ := http.NewRequest("POST", srv.URL+"/sms", strings.NewReader(sms))
	req.Header.Set("Idempotency-Key", "slow")
	if _, err := client.Do(req); err == nil {
		t.Fatal("want client timeout")
	}
	if s := stats(t, srv); s.Deliveries["slow"] != 1 {
		t.Fatalf("lost-response request must still be delivered: %+v", s)
	}
}

func TestReplaysAreCounted(t *testing.T) {
	srv := httptest.NewServer(New(Config{}))
	defer srv.Close()
	for range 3 {
		post(t, srv, "/sms", "msg-r", sms)
	}
	if s := stats(t, srv); s.Replayed != 2 {
		t.Fatalf("Replayed = %d, want 2", s.Replayed)
	}
}

type eventsPage struct {
	Events []Event `json:"events"`
}

func events(t *testing.T, srv *httptest.Server, after int) []Event {
	t.Helper()
	resp, err := http.Get(srv.URL + "/events?after=" + strconv.Itoa(after))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var p eventsPage
	json.NewDecoder(resp.Body).Decode(&p)
	return p.Events
}

func tagged(campaign, variant string) string {
	return `{"to":"+905550000001","from":"SHOP","body":"Merhaba","tags":{"campaign":"` + campaign + `","variant":"` + variant + `"}}`
}

func TestClickRateStablePerVariant(t *testing.T) {
	if ClickRateFor("7", "a") != ClickRateFor("7", "a") {
		t.Fatal("rate not stable")
	}
	differ := false
	for c := 1; c <= 20; c++ {
		r := ClickRateFor(strconv.Itoa(c), "a")
		if r < 0.02 || r > 0.12 {
			t.Fatalf("rate %v outside 2–12%%", r)
		}
		differ = differ || r != ClickRateFor(strconv.Itoa(c), "b")
	}
	if !differ {
		t.Fatal("a and b never differ")
	}
}

func TestReplayIsNeverClickedTwice(t *testing.T) {
	srv := httptest.NewServer(New(Config{ClickRate: 1}))
	defer srv.Close()
	for range 3 {
		post(t, srv, "/sms", "k1", tagged("1", "a"))
	}
	ev := events(t, srv, 0)
	if len(ev) != 1 || ev[0].Seq != 1 || ev[0].IdempotencyKey != "k1" {
		t.Fatalf("events = %+v, want one click", ev)
	}
	if s := stats(t, srv); s.Clicks != 1 {
		t.Fatalf("clicks = %d", s.Clicks)
	}
}

func TestEventsPageAfter(t *testing.T) {
	srv := httptest.NewServer(New(Config{ClickRate: 1}))
	defer srv.Close()
	for i := range 5 {
		post(t, srv, "/sms", "k"+strconv.Itoa(i), tagged("1", "b"))
	}
	if ev := events(t, srv, 0); len(ev) != 5 {
		t.Fatalf("got %d events, want 5", len(ev))
	}
	ev := events(t, srv, 3)
	if len(ev) != 2 || ev[0].Seq != 4 || ev[1].Seq != 5 {
		t.Fatalf("after=3: %+v", ev)
	}
}

func TestClickWaitsForDelay(t *testing.T) {
	srv := httptest.NewServer(New(Config{ClickRate: 1, ClickDelayMin: time.Hour, ClickDelayMax: time.Hour}))
	defer srv.Close()
	post(t, srv, "/sms", "k1", tagged("1", "a"))
	if ev := events(t, srv, 0); len(ev) != 0 {
		t.Fatalf("click visible before its delay: %+v", ev)
	}
}
