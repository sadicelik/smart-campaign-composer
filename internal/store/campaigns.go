package store

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sadicelik/smart-campaign-composer/internal/audience"
	"github.com/sadicelik/smart-campaign-composer/internal/content"
)

// ErrStale means the campaign is not a draft or its version changed (optimistic locking).
var ErrStale = errors.New("store: campaign changed or is no longer a draft")

type Campaign struct {
	ID         int64           `json:"id"`
	Brief      string          `json:"brief"`
	Rule       audience.Rule   `json:"rule"`
	Content    content.Content `json:"content"`
	Status     string          `json:"status"`
	Version    int             `json:"version"`
	ApprovedAt *time.Time      `json:"approved_at"`
	SendAt     *time.Time      `json:"send_at"`
	CreatedAt  time.Time       `json:"created_at"`
}

func CreateCampaign(ctx context.Context, db *pgxpool.Pool, brief string, r audience.Rule) (id int64, version int, err error) {
	rule, _ := json.Marshal(r)
	err = db.QueryRow(ctx, `INSERT INTO campaigns (brief, rule) VALUES ($1, $2) RETURNING id, version`, brief, rule).Scan(&id, &version)
	return id, version, err
}

func GetCampaign(ctx context.Context, db *pgxpool.Pool, id int64) (Campaign, error) {
	return scanCampaign(db.QueryRow(ctx, `SELECT id, brief, rule, content, status, version, approved_at, send_at, created_at FROM campaigns WHERE id=$1`, id))
}

func ListCampaigns(ctx context.Context, db *pgxpool.Pool) ([]Campaign, error) {
	rows, err := db.Query(ctx, `SELECT id, brief, rule, content, status, version, approved_at, send_at, created_at FROM campaigns ORDER BY id DESC LIMIT 100`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Campaign, error) { return scanCampaign(r) })
}

func scanCampaign(row pgx.Row) (Campaign, error) {
	var c Campaign
	var rule, cont []byte
	if err := row.Scan(&c.ID, &c.Brief, &rule, &cont, &c.Status, &c.Version, &c.ApprovedAt, &c.SendAt, &c.CreatedAt); err != nil {
		return c, err
	}
	json.Unmarshal(rule, &c.Rule)
	if cont != nil {
		json.Unmarshal(cont, &c.Content)
	}
	return c, nil
}

// SetContent and SetRule update a draft and bump its version; ErrStale otherwise.
func SetContent(ctx context.Context, db *pgxpool.Pool, id int64, version int, c content.Content) (int, error) {
	b, _ := json.Marshal(c)
	return bump(ctx, db, `UPDATE campaigns SET content=$3, version=version+1 WHERE id=$1 AND version=$2 AND status='draft' RETURNING version`, id, version, b)
}

// SetBrief replaces a draft's brief and rule and clears its copy, which was written for the old brief.
func SetBrief(ctx context.Context, db *pgxpool.Pool, id int64, version int, brief string, r audience.Rule) (int, error) {
	b, _ := json.Marshal(r)
	return bump(ctx, db, `UPDATE campaigns SET brief=$3, rule=$4, content=NULL, version=version+1
		WHERE id=$1 AND version=$2 AND status='draft' RETURNING version`, id, version, brief, b)
}

func SetRule(ctx context.Context, db *pgxpool.Pool, id int64, version int, r audience.Rule) (int, error) {
	b, _ := json.Marshal(r)
	return bump(ctx, db, `UPDATE campaigns SET rule=$3, version=version+1 WHERE id=$1 AND version=$2 AND status='draft' RETURNING version`, id, version, b)
}

func bump(ctx context.Context, db *pgxpool.Pool, sql string, args ...any) (int, error) {
	var v int
	err := db.QueryRow(ctx, sql, args...).Scan(&v)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrStale
	}
	return v, err
}
