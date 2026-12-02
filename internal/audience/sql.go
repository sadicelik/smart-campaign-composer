package audience

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
)

// Where builds a WHERE clause over users aliased "u". Call only on a validated rule:
// SQL text comes from the whitelist; every value is a $n parameter.
func Where(r Rule) (clause string, args []any) {
	parts := []string{"TRUE"}
	arg := func(v any) string {
		args = append(args, v)
		return fmt.Sprintf("$%d", len(args))
	}
	for _, c := range r.Conditions {
		switch c.Field + "." + c.Op {
		case "city.eq":
			var s string
			json.Unmarshal(c.Value, &s)
			parts = append(parts, "u.city_fold = "+arg(FoldTR(s)))
		case "city.in":
			var ss []string
			json.Unmarshal(c.Value, &ss)
			for i := range ss {
				ss[i] = FoldTR(ss[i])
			}
			parts = append(parts, "u.city_fold = ANY("+arg(ss)+")")
		case "age.gte":
			var n int
			json.Unmarshal(c.Value, &n)
			parts = append(parts, "u.age >= "+arg(n))
		case "age.lte":
			var n int
			json.Unmarshal(c.Value, &n)
			parts = append(parts, "u.age <= "+arg(n))
		case "age.between":
			var ns []int
			json.Unmarshal(c.Value, &ns)
			parts = append(parts, "u.age BETWEEN "+arg(ns[0])+" AND "+arg(ns[1]))
		case "language.eq":
			var s string
			json.Unmarshal(c.Value, &s)
			parts = append(parts, "u.language = "+arg(s))
		case "language.in":
			var ss []string
			json.Unmarshal(c.Value, &ss)
			parts = append(parts, "u.language = ANY("+arg(ss)+")")
		}
		if c.Event != "" {
			not := ""
			if c.Op == "did_not" {
				not = "NOT "
			}
			parts = append(parts, fmt.Sprintf(
				"%sEXISTS (SELECT 1 FROM events e WHERE e.user_id = u.id AND e.type = %s AND e.created_at >= now() - make_interval(days => %s))",
				not, arg(c.Event), arg(c.WithinDays)))
		}
	}
	return strings.Join(parts, " AND "), args
}

// Querier is satisfied by *pgxpool.Pool and pgx.Tx, so callers inside a
// transaction reuse its connection instead of taking a second one from the pool.
type Querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

// Person is one matching user as the audience preview shows them, with consent per channel.
type Person struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Age       int    `json:"age"`
	City      string `json:"city"`
	Language  string `json:"language"`
	SMS       bool   `json:"sms"`
	Email     bool   `json:"email"`
}

// Sample returns up to n users who match r, in id order, so the marketer sees real matches.
func Sample(ctx context.Context, db Querier, r Rule, n int) ([]Person, error) {
	where, args := Where(r)
	args = append(args, n)
	rows, err := db.Query(ctx, fmt.Sprintf(`SELECT u.first_name, u.last_name, u.age, u.city, u.language, u.sms_opt_in, u.email_opt_in
		FROM users u WHERE %s ORDER BY u.id LIMIT $%d`, where, len(args)), args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Person])
}

type Counts struct {
	Total int `json:"total"`
	SMS   int `json:"sms"`
	Email int `json:"email"`
}

// Count returns the audience size and, per requested channel, how many users
// consented. Consent is applied here, never by the LLM.
func Count(ctx context.Context, db Querier, r Rule) (Counts, error) {
	where, args := Where(r)
	var c Counts
	err := db.QueryRow(ctx, `SELECT count(*),
		count(*) FILTER (WHERE u.sms_opt_in),
		count(*) FILTER (WHERE u.email_opt_in)
		FROM users u WHERE `+where, args...).Scan(&c.Total, &c.SMS, &c.Email)
	if !slices.Contains(r.Channels, "sms") {
		c.SMS = 0
	}
	if !slices.Contains(r.Channels, "email") {
		c.Email = 0
	}
	return c, err
}

// Stats returns the sorted languages present in the audience and the longest
// rune length of each placeholder value, used to check channel limits.
func Stats(ctx context.Context, db Querier, r Rule) (langs []string, longest map[string]int, err error) {
	where, args := Where(r)
	var fn, city int
	err = db.QueryRow(ctx, `SELECT COALESCE(array_agg(DISTINCT u.language ORDER BY u.language), '{}'),
		COALESCE(max(char_length(u.first_name)), 0), COALESCE(max(char_length(u.city)), 0)
		FROM users u WHERE `+where, args...).Scan(&langs, &fn, &city)
	return langs, map[string]int{"first_name": fn, "city": city}, err
}
