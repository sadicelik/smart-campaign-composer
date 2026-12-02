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
	Name       string          `json:"name"` // "" on campaigns made before names
	Brief      string          `json:"brief"`
	Rule       audience.Rule   `json:"rule"`
	Content    content.Content `json:"content"`
	ContentB   *content.B      `json:"content_b"` // nil: no A/B test, everyone gets Content
	Status     string          `json:"status"`
	Version    int             `json:"version"`
	ApprovedAt *time.Time      `json:"approved_at"`
	SendAt     *time.Time      `json:"send_at"`
	CreatedAt  time.Time       `json:"created_at"`
	Sender     *Sender         `json:"sender"` // set at approve; nil on drafts
}

func CreateCampaign(ctx context.Context, db *pgxpool.Pool, name, brief string, r audience.Rule) (id int64, version int, err error) {
	rule, _ := json.Marshal(r)
	err = db.QueryRow(ctx, `INSERT INTO campaigns (name, brief, rule) VALUES ($1, $2, $3) RETURNING id, version`, name, brief, rule).Scan(&id, &version)
	return id, version, err
}

func GetCampaign(ctx context.Context, db *pgxpool.Pool, id int64) (Campaign, error) {
	return scanCampaign(db.QueryRow(ctx, `SELECT id, name, brief, rule, content, content_b, status, version, approved_at, send_at, created_at, sender FROM campaigns WHERE id=$1`, id))
}

func ListCampaigns(ctx context.Context, db *pgxpool.Pool) ([]Campaign, error) {
	rows, err := db.Query(ctx, `SELECT id, name, brief, rule, content, content_b, status, version, approved_at, send_at, created_at, sender FROM campaigns ORDER BY id DESC LIMIT 100`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Campaign, error) { return scanCampaign(r) })
}

func scanCampaign(row pgx.Row) (Campaign, error) {
	var c Campaign
	var rule, cont, contB, sender []byte
	if err := row.Scan(&c.ID, &c.Name, &c.Brief, &rule, &cont, &contB, &c.Status, &c.Version, &c.ApprovedAt, &c.SendAt, &c.CreatedAt, &sender); err != nil {
		return c, err
	}
	json.Unmarshal(rule, &c.Rule)
	if cont != nil {
		json.Unmarshal(cont, &c.Content)
	}
	if contB != nil {
		json.Unmarshal(contB, &c.ContentB)
	}
	if sender != nil {
		json.Unmarshal(sender, &c.Sender)
	}
	return c, nil
}

// SetContent and SetRule update a draft and bump its version; ErrStale otherwise.
// SetContent stores the control a and the variant b; a nil b means no A/B test.
func SetContent(ctx context.Context, db *pgxpool.Pool, id int64, version int, a content.Content, b *content.B) (int, error) {
	ja, _ := json.Marshal(a)
	var jb []byte
	if b != nil {
		jb, _ = json.Marshal(b)
	}
	return bump(ctx, db, `UPDATE campaigns SET content=$3, content_b=$4, version=version+1 WHERE id=$1 AND version=$2 AND status='draft' RETURNING version`, id, version, ja, jb)
}

// SetBrief replaces a draft's brief and rule and clears its copy, which was written for the old brief.
// name is Claude's proposal; it fills an empty name but never replaces one already set.
func SetBrief(ctx context.Context, db *pgxpool.Pool, id int64, version int, brief string, r audience.Rule, name string) (int, error) {
	b, _ := json.Marshal(r)
	return bump(ctx, db, `UPDATE campaigns SET brief=$3, rule=$4, content=NULL, content_b=NULL, version=version+1,
		name = CASE WHEN name = '' THEN $5 ELSE name END
		WHERE id=$1 AND version=$2 AND status='draft' RETURNING version`, id, version, brief, b, name)
}

// SetName renames a draft.
func SetName(ctx context.Context, db *pgxpool.Pool, id int64, version int, name string) (int, error) {
	return bump(ctx, db, `UPDATE campaigns SET name=$3, version=version+1 WHERE id=$1 AND version=$2 AND status='draft' RETURNING version`, id, version, name)
}

func SetRule(ctx context.Context, db *pgxpool.Pool, id int64, version int, r audience.Rule) (int, error) {
	b, _ := json.Marshal(r)
	// A B variant tests one element per channel; once the channels change it tests the wrong set, so it goes.
	return bump(ctx, db, `UPDATE campaigns SET rule=$3, version=version+1,
		content_b = CASE WHEN (SELECT array_agg(x ORDER BY x) FROM jsonb_array_elements_text(rule->'channels') x)
			= (SELECT array_agg(x ORDER BY x) FROM jsonb_array_elements_text($3::jsonb->'channels') x) THEN content_b END
		WHERE id=$1 AND version=$2 AND status='draft' RETURNING version`, id, version, b)
}

func bump(ctx context.Context, db *pgxpool.Pool, sql string, args ...any) (int, error) {
	var v int
	err := db.QueryRow(ctx, sql, args...).Scan(&v)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, ErrStale
	}
	return v, err
}

// DeleteCampaigns deletes the given campaigns that are drafts or done, with their messages,
// and returns the ids it deleted. Approved, scheduled and sending campaigns are left alone:
// workers own their messages (cancel a scheduled one first). Locking the campaign rows
// serializes this with Approve, which locks the campaign before it queues messages.
func DeleteCampaigns(ctx context.Context, db *pgxpool.Pool, ids []int64) ([]int64, error) {
	tx, err := db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	rows, err := tx.Query(ctx, `SELECT id FROM campaigns WHERE id = ANY($1) AND status IN ('draft', 'done') FOR UPDATE`, ids)
	if err != nil {
		return nil, err
	}
	gone, err := pgx.CollectRows(rows, pgx.RowTo[int64])
	if err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM messages WHERE campaign_id = ANY($1)`, gone); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM campaigns WHERE id = ANY($1)`, gone); err != nil {
		return nil, err
	}
	return gone, tx.Commit(ctx)
}
