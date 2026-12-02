package store

import (
	"context"
	"fmt"
	"math/rand/v2"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sadicelik/smart-campaign-composer/internal/audience"
)

var (
	trFirst = []string{"Ayşe", "Fatma", "Zeynep", "Elif", "Şule", "Gülşen", "Çağla", "Özge", "Ümran", "Büşra",
		"Mehmet", "Ahmet", "Mustafa", "Emre", "Barış", "Çağrı", "Doğan", "Gökhan", "İbrahim", "Oğuz",
		"Ilgaz", "Ömer", "Şahin", "Ufuk", "Yiğit", "Ece", "Defne", "Irmak", "Kübra", "Selin",
		"Abdurrahmanşükrü"} // deliberately long: exercises the longest-placeholder SMS check
	trLast = []string{"Yılmaz", "Kaya", "Demir", "Şahin", "Çelik", "Yıldız", "Öztürk", "Aydın", "Özdemir", "Arslan",
		"Doğan", "Kılıç", "Aslan", "Çetin", "Koç", "Kurt", "Özkan", "Şimşek", "Polat", "Güneş"}
	enFirst = []string{"Emma", "Olivia", "Liam", "Noah", "James", "Sophia", "Lucas", "Mia", "Ethan", "Grace"}
	enLast  = []string{"Smith", "Brown", "Wilson", "Taylor", "Clark", "Walker", "Hall", "Young"}
	deFirst = []string{"Lukas", "Jonas", "Felix", "Maximilian", "Paul", "Hannah", "Lena", "Sophie", "Marie", "Jürgen", "Björn", "Käthe"}
	deLast  = []string{"Müller", "Schmidt", "Schneider", "Fischer", "Weber", "Meyer", "Wagner", "Becker", "Schäfer", "Groß"}

	// Weighted toward İstanbul so the sample brief hits a realistic audience.
	cities = []struct {
		name   string
		weight int
	}{
		{"İstanbul", 35}, {"Ankara", 14}, {"İzmir", 11}, {"Bursa", 7}, {"Antalya", 7}, {"Adana", 5},
		{"Konya", 5}, {"Gaziantep", 4}, {"Eskişehir", 4}, {"Trabzon", 3}, {"Muğla", 3}, {"Iğdır", 2},
	}
)

// Seed inserts n fake users with events over the last 90 days, unless users exist,
// then makes every tenth user German if no one is yet.
func Seed(ctx context.Context, pool *pgxpool.Pool, n int, rnd *rand.Rand) error {
	var existing int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM users`).Scan(&existing); err != nil {
		return err
	}
	if existing == 0 {
		if err := insertUsers(ctx, pool, n, rnd); err != nil {
			return err
		}
	}
	// German came after the first seed. Converting users, rather than generating them, gives a
	// database seeded before German the same customers as a new one, with ids, consent and events kept.
	_, err := pool.Exec(ctx, `UPDATE users SET language = 'de',
			first_name = ($1::text[])[1 + id % cardinality($1::text[])],
			last_name = ($2::text[])[1 + (id / 10) % cardinality($2::text[])]
		WHERE id % 10 = 7 AND NOT EXISTS (SELECT 1 FROM users WHERE language = 'de')`, deFirst, deLast)
	return err
}

func insertUsers(ctx context.Context, pool *pgxpool.Pool, n int, rnd *rand.Rand) error {
	totalWeight := 0
	for _, c := range cities {
		totalWeight += c.weight
	}
	pickCity := func() string {
		w := rnd.IntN(totalWeight)
		for _, c := range cities {
			if w < c.weight {
				return c.name
			}
			w -= c.weight
		}
		return cities[0].name
	}
	pick := func(s []string) string { return s[rnd.IntN(len(s))] }

	now := time.Now()
	users := make([][]any, 0, n)
	var events [][]any
	for i := 1; i <= n; i++ {
		lang, first, last := "tr", pick(trFirst), pick(trLast)
		if rnd.Float64() >= 0.85 {
			lang, first, last = "en", pick(enFirst), pick(enLast)
		}
		city := pickCity()
		users = append(users, []any{
			int64(i), first, last,
			fmt.Sprintf("user%d@example.com", i),
			fmt.Sprintf("+90555%07d", i),
			city, audience.FoldTR(city), 18 + rnd.IntN(53), lang,
			rnd.Float64() < 0.7, rnd.Float64() < 0.8,
		})
		for range rnd.IntN(9) {
			typ := "product_view"
			switch r := rnd.Float64(); {
			case r < 0.35:
				typ = "cart_add"
			case r < 0.50:
				typ = "purchase"
			}
			at := now.Add(-time.Duration(rnd.Int64N(int64(90 * 24 * time.Hour))))
			events = append(events, []any{int64(i), typ, at})
		}
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.CopyFrom(ctx, pgx.Identifier{"users"},
		[]string{"id", "first_name", "last_name", "email", "phone", "city", "city_fold", "age", "language", "sms_opt_in", "email_opt_in"},
		pgx.CopyFromRows(users)); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `SELECT setval(pg_get_serial_sequence('users', 'id'), $1)`, n); err != nil {
		return err
	}
	if _, err := tx.CopyFrom(ctx, pgx.Identifier{"events"}, []string{"user_id", "type", "created_at"},
		pgx.CopyFromRows(events)); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
