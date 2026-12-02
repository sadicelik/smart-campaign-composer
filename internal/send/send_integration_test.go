package send_test

import (
	"context"
	"encoding/json"
	"errors"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"net/mail"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sadicelik/smart-campaign-composer/internal/audience"
	"github.com/sadicelik/smart-campaign-composer/internal/content"
	"github.com/sadicelik/smart-campaign-composer/internal/mockprovider"
	"github.com/sadicelik/smart-campaign-composer/internal/send"
	"github.com/sadicelik/smart-campaign-composer/internal/store"
	"github.com/sadicelik/smart-campaign-composer/internal/testutil"
	"golang.org/x/time/rate"
)

var copyAll = content.Content{
	"tr": {SMS: content.SMS{Body: "Merhaba {{first_name}}, %30 indirim seni bekliyor."},
		Email: content.Email{Subject: "{{first_name}}, sepetine %30 indirim", Body: "Merhaba {{first_name}}, {{city}} için indirim."}},
	"en": {SMS: content.SMS{Body: "Hi {{first_name}}, 30% off is waiting."},
		Email: content.Email{Subject: "{{first_name}}, 30% off your cart", Body: "Hi {{first_name}}, a deal for {{city}}."}},
	"de": {SMS: content.SMS{Body: "Hallo {{first_name}}, 30% Rabatt warten."},
		Email: content.Email{Subject: "{{first_name}}, 30% auf deinen Warenkorb", Body: "Hallo {{first_name}}, ein Angebot für {{city}}."}},
}

// approvedCampaign seeds n users, creates a campaign for everyone on both channels and returns its id/version.
func draftCampaign(t *testing.T, db *pgxpool.Pool, n int, channels ...string) (id int64, version int, eligible int) {
	t.Helper()
	ctx := context.Background()
	if err := store.Seed(ctx, db, n, rand.New(rand.NewPCG(7, 8))); err != nil {
		t.Fatal(err)
	}
	if len(channels) == 0 {
		channels = []string{"sms", "email"}
	}
	r := audience.Rule{Channels: channels}
	id, version, err := store.CreateCampaign(ctx, db, "", "test brief", r)
	if err != nil {
		t.Fatal(err)
	}
	version, err = store.SetContent(ctx, db, id, version, copyAll, nil)
	if err != nil {
		t.Fatal(err)
	}
	c, err := audience.Count(ctx, db, r)
	if err != nil {
		t.Fatal(err)
	}
	return id, version, c.SMS + c.Email
}

type harness struct {
	db      *pgxpool.Pool
	mock    *httptest.Server
	workers *send.Workers
}

func newHarness(t *testing.T, db *pgxpool.Pool, cfg mockprovider.Config, timeout time.Duration) *harness {
	srv := httptest.NewServer(mockprovider.New(cfg))
	t.Cleanup(srv.Close)
	return &harness{db: db, mock: srv, workers: &send.Workers{
		DB: db, P: send.NewHTTPProvider(srv.URL, timeout), PerChannel: 4, Lease: 5 * time.Second,
		Limiters: map[string]*rate.Limiter{"sms": rate.NewLimiter(send.RatePerChannel, 1), "email": rate.NewLimiter(send.RatePerChannel, 1)},
		Metrics:  send.NewMetrics(),
	}}
}

// runUntilDone runs workers until the campaign is done or the deadline passes.
func (h *harness) runUntilDone(t *testing.T, id int64, deadline time.Duration) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- h.workers.Run(ctx) }()
	defer func() { cancel(); <-done }()
	end := time.Now().Add(deadline)
	for time.Now().Before(end) {
		var status string
		h.db.QueryRow(context.Background(), `SELECT status FROM campaigns WHERE id=$1`, id).Scan(&status)
		if status == "done" {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("campaign %d not done within %v", id, deadline)
}

func (h *harness) stats(t *testing.T) mockprovider.Stats {
	resp, err := http.Get(h.mock.URL + "/stats")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var s mockprovider.Stats
	json.NewDecoder(resp.Body).Decode(&s)
	return s
}

func assertNoDuplicates(t *testing.T, s mockprovider.Stats) {
	t.Helper()
	for k, n := range s.ByRecipient {
		if n > 1 {
			t.Fatalf("%s received %d messages", k, n)
		}
	}
}

func TestSendHappyPath(t *testing.T) {
	ctx := context.Background()
	db := testutil.DB(t)
	id, v, eligible := draftCampaign(t, db, 200)
	created, err := send.Approve(ctx, db, id, v, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	if created != eligible {
		t.Fatalf("created %d, want %d eligible", created, eligible)
	}
	h := newHarness(t, db, mockprovider.Config{}, 2*time.Second)
	h.runUntilDone(t, id, 30*time.Second)

	s := h.stats(t)
	if len(s.ByRecipient) != eligible {
		t.Fatalf("delivered to %d recipients, want %d", len(s.ByRecipient), eligible)
	}
	assertNoDuplicates(t, s)

	// Nobody without consent got anything on that channel.
	var leaks int
	db.QueryRow(ctx, `SELECT count(*) FROM messages m JOIN users u ON u.id=m.user_id
		WHERE (m.channel='sms' AND NOT u.sms_opt_in) OR (m.channel='email' AND NOT u.email_opt_in)`).Scan(&leaks)
	if leaks != 0 {
		t.Fatalf("%d messages to users without consent", leaks)
	}
	// Placeholders were rendered per user language.
	var raw int
	db.QueryRow(ctx, `SELECT count(*) FROM messages WHERE body LIKE '%{{%' OR subject LIKE '%{{%'`).Scan(&raw)
	if raw != 0 {
		t.Fatalf("%d messages with unrendered placeholders", raw)
	}
	var wrongLang int
	db.QueryRow(ctx, `SELECT count(*) FROM messages m JOIN users u ON u.id=m.user_id
		WHERE m.channel='sms' AND ((u.language='tr' AND m.body NOT LIKE 'Merhaba%') OR (u.language='en' AND m.body NOT LIKE 'Hi%'))`).Scan(&wrongLang)
	if wrongLang != 0 {
		t.Fatalf("%d messages in the wrong language", wrongLang)
	}
}

func TestApproveConcurrent(t *testing.T) {
	ctx := context.Background()
	db := testutil.DB(t)
	id, v, eligible := draftCampaign(t, db, 100)

	var wg sync.WaitGroup
	results := make([]int, 10)
	errs := make([]error, 10)
	for i := range 10 {
		wg.Add(1)
		go func() { defer wg.Done(); results[i], errs[i] = send.Approve(ctx, db, id, v, time.Time{}) }()
	}
	wg.Wait()
	wins := 0
	for i := range 10 {
		switch {
		case errs[i] == nil && results[i] > 0:
			wins++
		case errors.Is(errs[i], send.ErrConflict):
		default:
			t.Fatalf("goroutine %d: created=%d err=%v", i, results[i], errs[i])
		}
	}
	var rows int
	db.QueryRow(ctx, `SELECT count(*) FROM messages WHERE campaign_id=$1`, id).Scan(&rows)
	if wins != 1 || rows != eligible {
		t.Fatalf("wins=%d rows=%d eligible=%d", wins, rows, eligible)
	}
}

func TestApproveRejectsInvalidContentAndEmptyAudience(t *testing.T) {
	ctx := context.Background()
	db := testutil.DB(t)
	id, v, _ := draftCampaign(t, db, 50)
	bad := content.Content{"tr": copyAll["tr"], "en": {SMS: content.SMS{Body: "Hi {{last_name}}"}, Email: copyAll["en"].Email}}
	v, err := store.SetContent(ctx, db, id, v, bad, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := send.Approve(ctx, db, id, v, time.Time{}); !errors.Is(err, send.ErrInvalidContent) {
		t.Fatalf("err = %v, want ErrInvalidContent", err)
	}

	empty := audience.Rule{Conditions: []audience.Condition{{Field: "city", Op: "eq", Value: json.RawMessage(`"Atlantis"`)}}, Channels: []string{"sms"}}
	id2, v2, err := store.CreateCampaign(ctx, db, "", "nobody", empty)
	if err != nil {
		t.Fatal(err)
	}
	if v2, err = store.SetContent(ctx, db, id2, v2, content.Content{}, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := send.Approve(ctx, db, id2, v2, time.Time{}); !errors.Is(err, send.ErrEmptyAudience) {
		t.Fatalf("err = %v, want ErrEmptyAudience", err)
	}
}

func TestFaultyProvider(t *testing.T) {
	ctx := context.Background()
	db := testutil.DB(t)
	id, v, eligible := draftCampaign(t, db, 150)
	if _, err := send.Approve(ctx, db, id, v, time.Time{}); err != nil {
		t.Fatal(err)
	}
	h := newHarness(t, db, mockprovider.Config{FailRate: 0.3, RateLimitRate: 0.2, TimeoutRate: 0.1,
		TimeoutSleep: time.Second, Seed: 42}, 200*time.Millisecond)
	h.runUntilDone(t, id, 60*time.Second)

	var notFinal int
	db.QueryRow(ctx, `SELECT count(*) FROM messages WHERE campaign_id=$1 AND status NOT IN ('sent','failed')`, id).Scan(&notFinal)
	if notFinal != 0 {
		t.Fatalf("%d messages not in a final state", notFinal)
	}
	s := h.stats(t)
	assertNoDuplicates(t, s)
	var sent int
	db.QueryRow(ctx, `SELECT count(*) FROM messages WHERE campaign_id=$1 AND status='sent'`, id).Scan(&sent)
	if sent < eligible*9/10 {
		t.Fatalf("only %d/%d sent despite retries", sent, eligible)
	}
	if s.RateLimited == 0 || s.Failed == 0 || s.Replayed == 0 {
		t.Fatalf("faults not exercised: %+v", s)
	}
}

func TestLeaseRecovery(t *testing.T) {
	ctx := context.Background()
	db := testutil.DB(t)
	id, v, eligible := draftCampaign(t, db, 60, "sms")
	if _, err := send.Approve(ctx, db, id, v, time.Time{}); err != nil {
		t.Fatal(err)
	}
	// A "crashed" worker claims everything and never reports back.
	claimed, err := store.ClaimBatch(ctx, db, "sms", 1000, 500*time.Millisecond)
	if err != nil || len(claimed) != eligible {
		t.Fatalf("claimed %d err %v, want %d", len(claimed), err, eligible)
	}
	h := newHarness(t, db, mockprovider.Config{}, 2*time.Second)
	h.runUntilDone(t, id, 20*time.Second)
	s := h.stats(t)
	if len(s.ByRecipient) != eligible {
		t.Fatalf("delivered %d, want %d", len(s.ByRecipient), eligible)
	}
	assertNoDuplicates(t, s)
}

func TestRateLimit(t *testing.T) {
	if testing.Short() {
		t.Skip("takes ~15s")
	}
	ctx := context.Background()
	db := testutil.DB(t)
	id, v, eligible := draftCampaign(t, db, 2200, "sms")
	if eligible < 1500 {
		t.Fatalf("fixture too small: %d", eligible)
	}
	if _, err := send.Approve(ctx, db, id, v, time.Time{}); err != nil {
		t.Fatal(err)
	}
	h := newHarness(t, db, mockprovider.Config{}, 2*time.Second)
	start := time.Now()
	h.runUntilDone(t, id, 60*time.Second)
	elapsed := time.Since(start)
	if min := time.Duration(eligible-100) * 10 * time.Millisecond; elapsed < min {
		t.Fatalf("%d SMS in %v: faster than 100/s (min %v)", eligible, elapsed, min)
	}
}

func TestApproveIgnoresContentOfUnsentChannel(t *testing.T) {
	ctx := context.Background()
	db := testutil.DB(t)
	id, v, _ := draftCampaign(t, db, 50, "sms")
	c := content.Content{}
	for l, x := range copyAll {
		x.Email.Subject = "" // empty email: would fail, but email is not being sent
		c[l] = x
	}
	v, err := store.SetContent(ctx, db, id, v, c, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := send.Approve(ctx, db, id, v, time.Time{}); err != nil {
		t.Fatalf("SMS-only approve blocked by email fields: %v", err)
	}
}

func TestStaleLeaseCannotUpdate(t *testing.T) {
	ctx := context.Background()
	db := testutil.DB(t)
	id, v, _ := draftCampaign(t, db, 20, "sms")
	if _, err := send.Approve(ctx, db, id, v, time.Time{}); err != nil {
		t.Fatal(err)
	}
	old, err := store.ClaimBatch(ctx, db, "sms", 1, 200*time.Millisecond)
	if err != nil || len(old) != 1 {
		t.Fatalf("claim: %v %d", err, len(old))
	}
	time.Sleep(300 * time.Millisecond) // lease expires; another worker takes the row
	fresh, err := store.ClaimBatch(ctx, db, "sms", 1, time.Minute)
	if err != nil || len(fresh) != 1 || fresh[0].ID != old[0].ID {
		t.Fatalf("reclaim: %v %+v", err, fresh)
	}
	if ok, err := store.Renew(ctx, db, old[0], time.Minute); ok || err != nil {
		t.Fatalf("stale Renew = %v, %v; want false", ok, err)
	}
	if err := store.MarkSent(ctx, db, old[0], "prov-x"); !errors.Is(err, store.ErrLeaseLost) {
		t.Fatalf("stale MarkSent err = %v, want ErrLeaseLost", err)
	}
	var status, provider string
	db.QueryRow(ctx, `SELECT status, COALESCE(provider_message_id,'') FROM messages WHERE id=$1`, old[0].ID).Scan(&status, &provider)
	if status != "sending" || provider != "" {
		t.Fatalf("row changed by stale worker: %s %q", status, provider)
	}
	if ok, err := store.Renew(ctx, db, fresh[0], time.Minute); !ok || err != nil {
		t.Fatalf("owner Renew = %v, %v; want true", ok, err)
	}
}

func campaignStatus(t *testing.T, db *pgxpool.Pool, id int64) string {
	t.Helper()
	var s string
	if err := db.QueryRow(context.Background(), `SELECT status FROM campaigns WHERE id=$1`, id).Scan(&s); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestScheduledSendWaits(t *testing.T) {
	ctx := context.Background()
	db := testutil.DB(t)
	id, v, eligible := draftCampaign(t, db, 40)
	if _, err := send.Approve(ctx, db, id, v, time.Now().Add(2*time.Second)); !errors.Is(err, send.ErrBadSendAt) {
		t.Fatalf("2s ahead is inside the 1-minute guard; err = %v, want ErrBadSendAt", err)
	}
	// The window starts at 1 minute; move the stored schedule back afterwards to keep the test fast.
	if _, err := send.Approve(ctx, db, id, v, time.Now().Add(2*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if s := campaignStatus(t, db, id); s != "scheduled" {
		t.Fatalf("status = %s, want scheduled", s)
	}
	db.Exec(ctx, `UPDATE messages SET next_attempt_at = now() + interval '2 seconds' WHERE campaign_id=$1`, id)

	h := newHarness(t, db, mockprovider.Config{}, 2*time.Second)
	wctx, cancel := context.WithCancel(ctx)
	done := make(chan error, 1)
	go func() { done <- h.workers.Run(wctx) }()
	time.Sleep(time.Second)
	if s := h.stats(t); len(s.ByRecipient) != 0 || campaignStatus(t, db, id) != "scheduled" {
		cancel()
		<-done
		t.Fatalf("sent before send_at: %d deliveries, status %s", len(s.ByRecipient), campaignStatus(t, db, id))
	}
	cancel()
	<-done
	h.runUntilDone(t, id, 20*time.Second)
	s := h.stats(t)
	if len(s.ByRecipient) != eligible {
		t.Fatalf("delivered %d, want %d", len(s.ByRecipient), eligible)
	}
	assertNoDuplicates(t, s)
}

func TestWithdrawnConsentIsSkipped(t *testing.T) {
	ctx := context.Background()
	db := testutil.DB(t)
	id, v, eligible := draftCampaign(t, db, 40, "sms")
	if _, err := send.Approve(ctx, db, id, v, time.Now().Add(2*time.Minute)); err != nil {
		t.Fatal(err)
	}
	var uid int64
	var phone string
	db.QueryRow(ctx, `SELECT user_id, recipient FROM messages WHERE campaign_id=$1 LIMIT 1`, id).Scan(&uid, &phone)
	db.Exec(ctx, `UPDATE users SET sms_opt_in = false WHERE id=$1`, uid)
	db.Exec(ctx, `UPDATE messages SET next_attempt_at = now() WHERE campaign_id=$1`, id)

	h := newHarness(t, db, mockprovider.Config{}, 2*time.Second)
	h.runUntilDone(t, id, 20*time.Second)
	s := h.stats(t)
	if s.ByRecipient["sms:"+phone] != 0 || len(s.ByRecipient) != eligible-1 {
		t.Fatalf("withdrawn user got %d, total %d want %d", s.ByRecipient["sms:"+phone], len(s.ByRecipient), eligible-1)
	}
	var status, reason string
	db.QueryRow(ctx, `SELECT status, COALESCE(last_error,'') FROM messages WHERE campaign_id=$1 AND user_id=$2`, id, uid).Scan(&status, &reason)
	if status != "skipped" || reason != "consent withdrawn" {
		t.Fatalf("row = %s %q, want skipped \"consent withdrawn\"", status, reason)
	}
}

func TestApproveRejectsBadSendAt(t *testing.T) {
	ctx := context.Background()
	db := testutil.DB(t)
	id, v, _ := draftCampaign(t, db, 20)
	for _, at := range []time.Time{time.Now().Add(-time.Minute), time.Now().Add(30 * time.Second), time.Now().Add(31 * 24 * time.Hour)} {
		if _, err := send.Approve(ctx, db, id, v, at); !errors.Is(err, send.ErrBadSendAt) {
			t.Fatalf("send_at %v: err = %v, want ErrBadSendAt", at, err)
		}
	}
	var n int
	db.QueryRow(ctx, `SELECT count(*) FROM messages WHERE campaign_id=$1`, id).Scan(&n)
	if n != 0 || campaignStatus(t, db, id) != "draft" {
		t.Fatalf("rows=%d status=%s after rejected schedules", n, campaignStatus(t, db, id))
	}
}

func TestCancelBeforeSend(t *testing.T) {
	ctx := context.Background()
	db := testutil.DB(t)
	id, v, eligible := draftCampaign(t, db, 40)
	if _, err := send.Approve(ctx, db, id, v, time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	v++ // approve bumps the version
	nv, err := send.Cancel(ctx, db, id, v)
	if err != nil {
		t.Fatal(err)
	}
	var rows int
	db.QueryRow(ctx, `SELECT count(*) FROM messages WHERE campaign_id=$1`, id).Scan(&rows)
	if rows != 0 || campaignStatus(t, db, id) != "draft" || nv != v+1 {
		t.Fatalf("after cancel: rows=%d status=%s version=%d want 0 draft %d", rows, campaignStatus(t, db, id), nv, v+1)
	}
	// Re-approve with the returned version and send now: one message per recipient.
	if _, err := send.Approve(ctx, db, id, nv, time.Time{}); err != nil {
		t.Fatal(err)
	}
	h := newHarness(t, db, mockprovider.Config{}, 2*time.Second)
	h.runUntilDone(t, id, 20*time.Second)
	s := h.stats(t)
	if len(s.ByRecipient) != eligible {
		t.Fatalf("delivered %d, want %d", len(s.ByRecipient), eligible)
	}
	assertNoDuplicates(t, s)
}

func TestCancelAfterClaim(t *testing.T) {
	ctx := context.Background()
	db := testutil.DB(t)
	id, v, _ := draftCampaign(t, db, 40, "sms")
	if _, err := send.Approve(ctx, db, id, v, time.Now().Add(2*time.Minute)); err != nil {
		t.Fatal(err)
	}
	db.Exec(ctx, `UPDATE messages SET next_attempt_at = now() WHERE campaign_id=$1`, id)
	if claimed, err := store.ClaimBatch(ctx, db, "sms", 1, time.Minute); err != nil || len(claimed) != 1 {
		t.Fatalf("claim: %v %d", err, len(claimed))
	}
	var before int
	db.QueryRow(ctx, `SELECT count(*) FROM messages WHERE campaign_id=$1`, id).Scan(&before)
	// The claim already moved the campaign to "sending", so this is refused either way;
	// force "scheduled" back to prove the all-queued check itself.
	db.Exec(ctx, `UPDATE campaigns SET status='scheduled' WHERE id=$1`, id)
	if _, err := send.Cancel(ctx, db, id, v+1); !errors.Is(err, send.ErrAlreadySending) {
		t.Fatalf("err = %v, want ErrAlreadySending", err)
	}
	var after int
	db.QueryRow(ctx, `SELECT count(*) FROM messages WHERE campaign_id=$1`, id).Scan(&after)
	if after != before || campaignStatus(t, db, id) != "scheduled" {
		t.Fatalf("cancel changed things: rows %d→%d status %s", before, after, campaignStatus(t, db, id))
	}
}

func TestCancelNotScheduled(t *testing.T) {
	ctx := context.Background()
	db := testutil.DB(t)
	id, v, _ := draftCampaign(t, db, 20)
	if _, err := send.Cancel(ctx, db, id, v); !errors.Is(err, send.ErrConflict) {
		t.Fatalf("cancel draft: err = %v, want ErrConflict", err)
	}
	if _, err := send.Approve(ctx, db, id, v, time.Time{}); err != nil {
		t.Fatal(err)
	}
	if _, err := send.Cancel(ctx, db, id, v+1); !errors.Is(err, send.ErrConflict) {
		t.Fatalf("cancel send-now campaign: err = %v, want ErrConflict", err)
	}
}

func TestCancelRacingClaimNeverErrors(t *testing.T) {
	ctx := context.Background()
	db := testutil.DB(t)
	if err := store.Seed(ctx, db, 60, rand.New(rand.NewPCG(9, 9))); err != nil {
		t.Fatal(err)
	}
	for round := range 15 {
		r := audience.Rule{Channels: []string{"sms"}}
		id, v, err := store.CreateCampaign(ctx, db, "", "race", r)
		if err != nil {
			t.Fatal(err)
		}
		if v, err = store.SetContent(ctx, db, id, v, copyAll, nil); err != nil {
			t.Fatal(err)
		}
		if _, err := send.Approve(ctx, db, id, v, time.Now().Add(2*time.Minute)); err != nil {
			t.Fatal(err)
		}
		db.Exec(ctx, `UPDATE messages SET next_attempt_at = now() WHERE campaign_id=$1`, id)
		var wg sync.WaitGroup
		var claimErr, cancelErr error
		wg.Add(2)
		go func() { defer wg.Done(); _, claimErr = store.ClaimBatch(ctx, db, "sms", 5, time.Minute) }()
		go func() { defer wg.Done(); _, cancelErr = send.Cancel(ctx, db, id, v+1) }()
		wg.Wait()
		if claimErr != nil {
			t.Fatalf("round %d: claim failed: %v", round, claimErr)
		}
		if cancelErr != nil && !errors.Is(cancelErr, send.ErrAlreadySending) && !errors.Is(cancelErr, send.ErrConflict) {
			t.Fatalf("round %d: cancel failed with %v, want nil, ErrAlreadySending or ErrConflict", round, cancelErr)
		}
		db.Exec(ctx, `UPDATE messages SET status='sent' WHERE campaign_id=$1`, id) // keep later rounds' claims to their own rows
	}
}

func TestSendNowUsesDatabaseClock(t *testing.T) {
	ctx := context.Background()
	db := testutil.DB(t)
	id, v, _ := draftCampaign(t, db, 20)
	if _, err := send.Approve(ctx, db, id, v, time.Time{}); err != nil {
		t.Fatal(err)
	}
	var mismatched int // now() is fixed within the approve transaction, so rows and approved_at must agree
	db.QueryRow(ctx, `SELECT count(*) FROM messages m JOIN campaigns c ON c.id = m.campaign_id
		WHERE m.campaign_id=$1 AND m.next_attempt_at <> c.approved_at`, id).Scan(&mismatched)
	if mismatched != 0 {
		t.Fatalf("%d send-now rows use the app clock instead of the database's now()", mismatched)
	}
}

// copyB varies one element per channel of copyAll: the SMS body and the email subject.
var copyB = func() content.B {
	b := content.Content{}
	for l, v := range copyAll {
		v.SMS.Body = "B " + v.SMS.Body
		v.Email.Subject = "B " + v.Email.Subject
		b[l] = v
	}
	return content.B{Varies: []string{"sms_body", "email_subject"}, Content: b}
}()

func TestABSplit(t *testing.T) {
	ctx := context.Background()
	db := testutil.DB(t)
	id, v, eligible := draftCampaign(t, db, 400)
	v, err := store.SetContent(ctx, db, id, v, copyAll, &copyB)
	if err != nil {
		t.Fatal(err)
	}
	if n, err := send.Approve(ctx, db, id, v, time.Time{}); err != nil || n != eligible {
		t.Fatalf("created %d, err %v, want %d", n, err, eligible)
	}
	var users, a, mixed, wrongBody int
	db.QueryRow(ctx, `SELECT count(DISTINCT user_id), count(DISTINCT user_id) FILTER (WHERE variant='a') FROM messages WHERE campaign_id=$1`, id).Scan(&users, &a)
	if share := float64(a) / float64(users); share < 0.4 || share > 0.6 {
		t.Fatalf("variant a got %d of %d users (%.2f), want 40–60%%", a, users, share)
	}
	db.QueryRow(ctx, `SELECT count(*) FROM (SELECT user_id FROM messages WHERE campaign_id=$1 GROUP BY user_id HAVING count(DISTINCT variant) > 1) x`, id).Scan(&mixed)
	if mixed != 0 {
		t.Fatalf("%d users got both variants", mixed)
	}
	// B rows carry B's SMS body and B's email subject; the email body is the same for both.
	db.QueryRow(ctx, `SELECT count(*) FROM messages WHERE campaign_id=$1 AND (
		channel='sms' AND (variant='b') <> (body LIKE 'B %') OR
		channel='email' AND (variant='b') <> (subject LIKE 'B %'))`, id).Scan(&wrongBody)
	if wrongBody != 0 {
		t.Fatalf("%d rows carry the other variant's copy", wrongBody)
	}
	var emailB int
	db.QueryRow(ctx, `SELECT count(*) FROM messages WHERE campaign_id=$1 AND channel='email' AND variant='b'`, id).Scan(&emailB)
	if emailB == 0 {
		t.Fatal("no email went to variant B: the email channel is not tested")
	}
	var en string
	db.QueryRow(ctx, `SELECT m.body FROM messages m JOIN users u ON u.id=m.user_id WHERE m.campaign_id=$1 AND m.channel='sms' AND m.variant='b' AND u.language='en' LIMIT 1`, id).Scan(&en)
	if len(en) < 5 || en[:5] != "B Hi " {
		t.Fatalf("en B body = %q", en)
	}
}

func TestAOnlyAllA(t *testing.T) {
	ctx := context.Background()
	db := testutil.DB(t)
	id, v, _ := draftCampaign(t, db, 100)
	if _, err := send.Approve(ctx, db, id, v, time.Time{}); err != nil {
		t.Fatal(err)
	}
	var b int
	db.QueryRow(ctx, `SELECT count(*) FROM messages WHERE campaign_id=$1 AND variant<>'a'`, id).Scan(&b)
	if b != 0 {
		t.Fatalf("%d rows not in variant a", b)
	}
}

func TestApproveRejectsBrokenB(t *testing.T) {
	ctx := context.Background()
	db := testutil.DB(t)
	id, v, _ := draftCampaign(t, db, 50)
	bad := content.B{Varies: []string{"sms_body", "email_subject"}, Content: copyAll} // identical to A
	v, err := store.SetContent(ctx, db, id, v, copyAll, &bad)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := send.Approve(ctx, db, id, v, time.Time{}); !errors.Is(err, send.ErrInvalidContent) {
		t.Fatalf("err = %v, want ErrInvalidContent", err)
	}
}

func TestClicksRecordedOnce(t *testing.T) {
	ctx := context.Background()
	db := testutil.DB(t)
	id, v, _ := draftCampaign(t, db, 60)
	v, err := store.SetContent(ctx, db, id, v, copyAll, &copyB)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := send.Approve(ctx, db, id, v, time.Time{}); err != nil {
		t.Fatal(err)
	}
	h := newHarness(t, db, mockprovider.Config{ClickRate: 1, TimeoutRate: 0.2, TimeoutSleep: 3 * time.Second}, time.Second)
	h.runUntilDone(t, id, 30*time.Second)

	m := send.NewMetrics()
	if err := (&send.ClickPoller{DB: db, BaseURL: h.mock.URL, Metrics: m}).Poll(ctx); err != nil {
		t.Fatal(err)
	}
	// A fresh poller starts again at cursor 0: every event is seen twice, recorded once.
	if err := (&send.ClickPoller{DB: db, BaseURL: h.mock.URL, Metrics: m}).Poll(ctx); err != nil {
		t.Fatal(err)
	}
	var sent, clicked int
	db.QueryRow(ctx, `SELECT count(*) FILTER (WHERE status='sent'), count(clicked_at) FROM messages WHERE campaign_id=$1`, id).Scan(&sent, &clicked)
	if clicked != sent || sent == 0 {
		t.Fatalf("clicked %d of %d sent, want all (lost responses included)", clicked, sent)
	}
	var total float64
	for k, n := range m.Snapshot() {
		if strings.HasPrefix(k, "messages_clicked_total") {
			total += n
		}
	}
	if int(total) != clicked {
		t.Fatalf("metric = %v, want %d", total, clicked)
	}
}

func TestClickCursorResetsWhenProviderRestarts(t *testing.T) {
	ctx := context.Background()
	db := testutil.DB(t)
	id, v, _ := draftCampaign(t, db, 60)
	v, err := store.SetContent(ctx, db, id, v, copyAll, &copyB)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := send.Approve(ctx, db, id, v, time.Time{}); err != nil {
		t.Fatal(err)
	}
	h := newHarness(t, db, mockprovider.Config{ClickRate: 1}, time.Second)
	h.runUntilDone(t, id, 30*time.Second)
	p := &send.ClickPoller{DB: db, BaseURL: h.mock.URL, Metrics: send.NewMetrics()}
	if err := p.Poll(ctx); err != nil {
		t.Fatal(err)
	}
	// The provider restarts (state lost); a new, smaller campaign's clicks must still be recorded.
	if _, err := http.Post(h.mock.URL+"/reset", "", nil); err != nil {
		t.Fatal(err)
	}
	id2, v2, err := store.CreateCampaign(ctx, db, "", "second", audience.Rule{Channels: []string{"sms"}, Conditions: []audience.Condition{{Field: "city", Op: "eq", Value: json.RawMessage(`"İzmir"`)}}})
	if err != nil {
		t.Fatal(err)
	}
	if v2, err = store.SetContent(ctx, db, id2, v2, copyAll, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := send.Approve(ctx, db, id2, v2, time.Time{}); err != nil {
		t.Fatal(err)
	}
	h.runUntilDone(t, id2, 30*time.Second)
	if err := p.Poll(ctx); err != nil {
		t.Fatal(err)
	}
	var sent, clicked int
	db.QueryRow(ctx, `SELECT count(*) FILTER (WHERE status='sent'), count(clicked_at) FROM messages WHERE campaign_id=$1`, id2).Scan(&sent, &clicked)
	if sent == 0 || clicked != sent {
		t.Fatalf("after restart: clicked %d of %d sent", clicked, sent)
	}
	cursor := clicked // the poller's cursor now
	// Another restart, then more clicks than the cursor before the next poll: the new list's
	// `last` is not below the old cursor, so only the restart id tells the poller to re-read.
	if _, err := http.Post(h.mock.URL+"/reset", "", nil); err != nil {
		t.Fatal(err)
	}
	id3, v3, err := store.CreateCampaign(ctx, db, "", "third", audience.Rule{Channels: []string{"sms"}})
	if err != nil {
		t.Fatal(err)
	}
	if v3, err = store.SetContent(ctx, db, id3, v3, copyAll, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := send.Approve(ctx, db, id3, v3, time.Time{}); err != nil {
		t.Fatal(err)
	}
	h.runUntilDone(t, id3, 30*time.Second)
	if err := p.Poll(ctx); err != nil {
		t.Fatal(err)
	}
	db.QueryRow(ctx, `SELECT count(*) FILTER (WHERE status='sent'), count(clicked_at) FROM messages WHERE campaign_id=$1`, id3).Scan(&sent, &clicked)
	if sent <= cursor || clicked != sent {
		t.Fatalf("after a restart with a burst: clicked %d of %d sent", clicked, sent)
	}
}

// Settings changed mid-send never change what an approved campaign sends as.
func TestSenderTravelsAndIsSnapshotted(t *testing.T) {
	ctx := context.Background()
	db := testutil.DB(t)
	first := store.Settings{WorkspaceName: "W", SMSSender: "FIRST", EmailFromName: "First", EmailFromAddress: "a@first.example.com"}
	if _, err := store.PutSettings(ctx, db, first); err != nil {
		t.Fatal(err)
	}
	id, v, _ := draftCampaign(t, db, 120)
	if _, err := send.Approve(ctx, db, id, v, time.Time{}); err != nil {
		t.Fatal(err)
	}
	second := first
	second.SMSSender, second.EmailFromName = "SECOND", "Second"
	if _, err := store.PutSettings(ctx, db, second); err != nil {
		t.Fatal(err)
	}
	h := newHarness(t, db, mockprovider.Config{}, 2*time.Second)
	h.runUntilDone(t, id, 30*time.Second)

	var smsSent, emailSent int
	db.QueryRow(ctx, `SELECT count(*) FILTER (WHERE channel='sms'), count(*) FILTER (WHERE channel='email') FROM messages WHERE campaign_id=$1 AND status='sent'`, id).Scan(&smsSent, &emailSent)
	s := h.stats(t)
	if s.BySender["sms:FIRST"] != smsSent || s.BySender["email:"+(&mail.Address{Name: "First", Address: "a@first.example.com"}).String()] != emailSent || smsSent == 0 || emailSent == 0 {
		t.Fatalf("by_sender = %v, sent sms=%d email=%d", s.BySender, smsSent, emailSent)
	}
	for k := range s.BySender {
		if strings.Contains(k, "SECOND") || strings.Contains(k, "Second") {
			t.Fatalf("message sent with the edited sender: %s", k)
		}
	}
	assertNoDuplicates(t, s)
}

// A campaign approved before migration 005 has no snapshot; the backfill gives it the default sender.
func TestPreMigrationCampaignStillSends(t *testing.T) {
	ctx := context.Background()
	db := testutil.DB(t)
	id, v, eligible := draftCampaign(t, db, 60, "sms")
	if _, err := send.Approve(ctx, db, id, v, time.Time{}); err != nil {
		t.Fatal(err)
	}
	db.Exec(ctx, `UPDATE campaigns SET sender=NULL WHERE id=$1`, id)
	if _, err := db.Exec(ctx, store.BackfillSenderSQL); err != nil {
		t.Fatal(err)
	}
	h := newHarness(t, db, mockprovider.Config{}, 2*time.Second)
	h.runUntilDone(t, id, 30*time.Second)
	if s := h.stats(t); s.BySender["sms:SHOP"] != eligible {
		t.Fatalf("by_sender = %v, want sms:SHOP=%d", s.BySender, eligible)
	}
}

// A campaign with no sender snapshot (approved by an older binary after migration 005)
// sends as the current settings on both channels, never as an empty or broken sender.
func TestNullSenderFallsBackToSettings(t *testing.T) {
	ctx := context.Background()
	db := testutil.DB(t)
	id, v, _ := draftCampaign(t, db, 80)
	if _, err := send.Approve(ctx, db, id, v, time.Time{}); err != nil {
		t.Fatal(err)
	}
	db.Exec(ctx, `UPDATE campaigns SET sender=NULL WHERE id=$1`, id)
	h := newHarness(t, db, mockprovider.Config{}, 2*time.Second)
	h.runUntilDone(t, id, 30*time.Second)
	var smsSent, emailSent, failed int
	db.QueryRow(ctx, `SELECT count(*) FILTER (WHERE channel='sms' AND status='sent'), count(*) FILTER (WHERE channel='email' AND status='sent'),
		count(*) FILTER (WHERE status='failed') FROM messages WHERE campaign_id=$1`, id).Scan(&smsSent, &emailSent, &failed)
	s := h.stats(t)
	if failed != 0 || s.BySender["sms:SHOP"] != smsSent || s.BySender["email:"+(&mail.Address{Name: "Shop", Address: "news@shop.example.com"}).String()] != emailSent {
		t.Fatalf("failed=%d by_sender=%v sms=%d email=%d", failed, s.BySender, smsSent, emailSent)
	}
}

// The email sender is built as a proper address, so a display name cannot smuggle in a second address.
func TestEmailSenderIsAQuotedAddress(t *testing.T) {
	ctx := context.Background()
	db := testutil.DB(t)
	odd := store.Settings{WorkspaceName: "W", SMSSender: "SHOP", EmailFromName: "Shop, Inc <x@evil.com>", EmailFromAddress: "news@shop.example.com"}
	if _, err := store.PutSettings(ctx, db, odd); err != nil {
		t.Fatal(err)
	}
	id, v, _ := draftCampaign(t, db, 60, "email")
	if _, err := send.Approve(ctx, db, id, v, time.Time{}); err != nil {
		t.Fatal(err)
	}
	h := newHarness(t, db, mockprovider.Config{}, 2*time.Second)
	h.runUntilDone(t, id, 30*time.Second)
	for k := range h.stats(t).BySender {
		a, err := mail.ParseAddress(strings.TrimPrefix(k, "email:"))
		if err != nil || a.Address != "news@shop.example.com" || a.Name != "Shop, Inc <x@evil.com>" {
			t.Fatalf("sender %q parsed as %+v, %v", k, a, err)
		}
	}
}
