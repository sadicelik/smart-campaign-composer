package store_test

import (
	"context"
	"math/rand/v2"
	"testing"

	"github.com/sadicelik/smart-campaign-composer/internal/store"
	"github.com/sadicelik/smart-campaign-composer/internal/testutil"
)

func TestSeed(t *testing.T) {
	ctx := context.Background()
	db := testutil.DB(t)

	if err := store.Seed(ctx, db, 5000, rand.New(rand.NewPCG(1, 2))); err != nil {
		t.Fatal(err)
	}

	count := func(q string) int {
		t.Helper()
		var n int
		if err := db.QueryRow(ctx, q).Scan(&n); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
		return n
	}

	if n := count(`SELECT count(*) FROM users`); n != 5000 {
		t.Fatalf("users = %d, want 5000", n)
	}
	for name, q := range map[string]string{
		"sms only":   `SELECT count(*) FROM users WHERE sms_opt_in AND NOT email_opt_in`,
		"email only": `SELECT count(*) FROM users WHERE email_opt_in AND NOT sms_opt_in`,
		"both":       `SELECT count(*) FROM users WHERE sms_opt_in AND email_opt_in`,
		"none":       `SELECT count(*) FROM users WHERE NOT sms_opt_in AND NOT email_opt_in`,
	} {
		if count(q) == 0 {
			t.Errorf("no users with consent %q", name)
		}
	}
	if n := count(`SELECT count(*) FROM users WHERE city_fold <> lower(translate(city, 'İIı', 'iii'))`); n != 0 {
		t.Errorf("%d users with wrong city_fold", n)
	}
	tr := float64(count(`SELECT count(*) FROM users WHERE language = 'tr'`)) / 5000
	if tr < 0.72 || tr > 0.82 {
		t.Errorf("tr share = %.2f, want 0.72-0.82", tr)
	}
	if de := count(`SELECT count(*) FROM users WHERE language = 'de'`); de != 500 {
		t.Errorf("de users = %d, want every tenth (500)", de)
	}
	if count(`SELECT count(*) FROM users WHERE language = 'de' AND first_name ~ '[äöüß]'`) == 0 {
		t.Error("no German first_name with umlauts")
	}
	if count(`SELECT count(*) FROM users WHERE first_name ~ '[şğıİçöüŞĞÇÖÜ]'`) == 0 {
		t.Error("no first_name with Turkish characters")
	}
	sample := `SELECT count(*) FROM users u WHERE u.city = 'İstanbul'
		AND EXISTS (SELECT 1 FROM events e WHERE e.user_id = u.id AND e.type = 'cart_add' AND e.created_at >= now() - interval '30 days')
		AND NOT EXISTS (SELECT 1 FROM events e WHERE e.user_id = u.id AND e.type = 'purchase' AND e.created_at >= now() - interval '30 days')`
	if count(sample) == 0 {
		t.Error("sample brief audience is empty")
	}

	if err := store.Seed(ctx, db, 5000, rand.New(rand.NewPCG(3, 4))); err != nil {
		t.Fatal(err)
	}
	if n := count(`SELECT count(*) FROM users`); n != 5000 {
		t.Fatalf("after second seed users = %d, want 5000", n)
	}
}
