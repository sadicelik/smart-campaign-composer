package audience_test

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sadicelik/smart-campaign-composer/internal/audience"
	"github.com/sadicelik/smart-campaign-composer/internal/testutil"
)

type fxUser struct {
	city      string
	lang      string
	sms, mail bool
	events    map[string]int // type -> days ago
}

func fixture(t *testing.T, db *pgxpool.Pool, users []fxUser) {
	t.Helper()
	ctx := context.Background()
	for i, u := range users {
		var id int64
		err := db.QueryRow(ctx, `INSERT INTO users (first_name,last_name,email,phone,city,city_fold,age,language,sms_opt_in,email_opt_in)
			VALUES ('Ayşe','Yılmaz',$1,$2,$3,$4,30,$5,$6,$7) RETURNING id`,
			"fx"+string(rune('a'+i))+"@example.com", "+9050000000"+string(rune('0'+i)),
			u.city, audience.FoldTR(u.city), u.lang, u.sms, u.mail).Scan(&id)
		if err != nil {
			t.Fatal(err)
		}
		for typ, days := range u.events {
			if _, err := db.Exec(ctx, `INSERT INTO events (user_id,type,created_at) VALUES ($1,$2,$3)`,
				id, typ, time.Now().Add(-time.Duration(days)*24*time.Hour)); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func sample() audience.Rule {
	return audience.Rule{
		Conditions: []audience.Condition{
			{Field: "city", Op: "eq", Value: json.RawMessage(`"istanbul"`)}, // lower-case on purpose
			{Event: "cart_add", Op: "did", WithinDays: 30},
			{Event: "purchase", Op: "did_not", WithinDays: 30},
		},
		Channels: []string{"sms", "email"},
	}
}

func TestCount(t *testing.T) {
	ctx := context.Background()
	db := testutil.DB(t)
	fixture(t, db, []fxUser{
		{"İstanbul", "tr", true, true, map[string]int{"cart_add": 3}},                 // in, both
		{"İstanbul", "tr", true, false, map[string]int{"cart_add": 10}},               // in, sms only
		{"İstanbul", "en", false, true, map[string]int{"cart_add": 29}},               // in, email only
		{"İstanbul", "tr", false, false, map[string]int{"cart_add": 5}},               // in, no consent
		{"İstanbul", "tr", true, true, map[string]int{"cart_add": 3, "purchase": 2}},  // bought: out
		{"İstanbul", "tr", true, true, map[string]int{"cart_add": 40}},                // too old: out
		{"İstanbul", "tr", true, true, map[string]int{"cart_add": 5, "purchase": 45}}, // old purchase: in, both
		{"Ankara", "tr", true, true, map[string]int{"cart_add": 3}},                   // other city: out
	})

	got, err := audience.Count(ctx, db, sample())
	if err != nil {
		t.Fatal(err)
	}
	want := audience.Counts{Total: 5, SMS: 3, Email: 3}
	if got != want {
		t.Fatalf("Count = %+v, want %+v", got, want)
	}

	smsOnly := sample()
	smsOnly.Channels = []string{"sms"}
	got, err = audience.Count(ctx, db, smsOnly)
	if err != nil {
		t.Fatal(err)
	}
	if got.Email != 0 || got.SMS != 3 {
		t.Fatalf("sms-only Count = %+v, want SMS 3 Email 0", got)
	}
}

func TestCountLanguages(t *testing.T) {
	ctx := context.Background()
	db := testutil.DB(t)
	fixture(t, db, []fxUser{
		{"İstanbul", "tr", true, true, nil},
		{"İstanbul", "en", true, true, nil},
		{"İstanbul", "de", true, true, nil},
	})
	r := audience.Rule{
		Conditions: []audience.Condition{{Field: "language", Op: "in", Value: json.RawMessage(`["tr","de"]`)}},
		Channels:   []string{"sms"},
	}
	got, err := audience.Count(ctx, db, r)
	if err != nil {
		t.Fatal(err)
	}
	if got.Total != 2 {
		t.Fatalf("Count = %+v, want Total 2 (tr and de)", got)
	}
	langs, _, err := audience.Stats(ctx, db, r)
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(langs) != "[de tr]" {
		t.Fatalf("Stats languages = %v, want [de tr]", langs)
	}
}

func TestCountInjectionValue(t *testing.T) {
	ctx := context.Background()
	db := testutil.DB(t)
	fixture(t, db, []fxUser{{"İstanbul", "tr", true, true, nil}})

	r := audience.Rule{
		Conditions: []audience.Condition{{Field: "city", Op: "eq", Value: json.RawMessage(`"İstanbul'; DROP TABLE users;--"`)}},
		Channels:   []string{"sms"},
	}
	if errs := audience.Validate(r); len(errs) != 0 {
		t.Fatalf("value is a plain string and should validate: %v", errs)
	}
	got, err := audience.Count(ctx, db, r)
	if err != nil {
		t.Fatal(err)
	}
	if got.Total != 0 {
		t.Fatalf("Total = %d, want 0", got.Total)
	}
	var n int
	if err := db.QueryRow(ctx, `SELECT count(*) FROM users`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("users table damaged: n=%d err=%v", n, err)
	}
}

func TestStats(t *testing.T) {
	ctx := context.Background()
	db := testutil.DB(t)
	fixture(t, db, []fxUser{
		{"İstanbul", "tr", true, true, nil},
		{"İstanbul", "en", true, true, nil},
		{"Ankara", "tr", true, true, nil},
	})
	r := audience.Rule{
		Conditions: []audience.Condition{{Field: "city", Op: "eq", Value: json.RawMessage(`"İstanbul"`)}},
		Channels:   []string{"sms"},
	}
	langs, longest, err := audience.Stats(ctx, db, r)
	if err != nil {
		t.Fatal(err)
	}
	if len(langs) != 2 || langs[0] != "en" || langs[1] != "tr" {
		t.Fatalf("langs = %v, want [en tr]", langs)
	}
	if longest["first_name"] != 4 || longest["city"] != 8 {
		t.Fatalf("longest = %v, want first_name 4, city 8", longest)
	}
}

// Sample shows the marketer a few real matches, with each person's consent per channel.
func TestSample(t *testing.T) {
	ctx := context.Background()
	db := testutil.DB(t)
	fixture(t, db, []fxUser{
		{"İstanbul", "tr", true, true, map[string]int{"cart_add": 3}},
		{"İstanbul", "en", false, true, map[string]int{"cart_add": 10}},
		{"İstanbul", "tr", true, false, map[string]int{"cart_add": 5}},
		{"Ankara", "tr", true, true, map[string]int{"cart_add": 3}}, // other city: never sampled
	})
	got, err := audience.Sample(ctx, db, sample(), 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("len = %d, want the limit 2", len(got))
	}
	for _, p := range got {
		if p.City != "İstanbul" || p.FirstName == "" || p.Age == 0 {
			t.Fatalf("person %+v does not match the rule", p)
		}
	}
	if !got[0].SMS || !got[0].Email || got[1].SMS || got[1].Language != "en" {
		t.Fatalf("consent or order wrong: %+v", got)
	}
	all, _ := audience.Sample(ctx, db, sample(), 10)
	if len(all) != 3 {
		t.Fatalf("sampled %d, want the 3 matches", len(all))
	}
}
