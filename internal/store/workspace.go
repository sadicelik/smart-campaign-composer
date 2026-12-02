package store

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sadicelik/smart-campaign-composer/internal/audience"
)

var (
	ErrNameTaken = errors.New("store: name taken")
	ErrNotFound  = errors.New("store: not found")
)

// BackfillSenderSQL gives campaigns approved before migration 005 the default sender.
// Migration 005 runs this exact statement; a test keeps the two in step.
const BackfillSenderSQL = `UPDATE campaigns SET sender = (SELECT jsonb_build_object('sms_sender', sms_sender, 'email_from_name', email_from_name, 'email_from_address', email_from_address) FROM settings) WHERE status <> 'draft' AND sender IS NULL;`

type Segment struct {
	ID        int64         `json:"id"`
	Name      string        `json:"name"`
	Rule      audience.Rule `json:"rule"`
	CreatedAt time.Time     `json:"created_at"`
	UpdatedAt time.Time     `json:"updated_at"`
}

type Template struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Brief     string    `json:"brief"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Settings struct {
	WorkspaceName    string    `json:"workspace_name"`
	SMSSender        string    `json:"sms_sender"`
	EmailFromName    string    `json:"email_from_name"`
	EmailFromAddress string    `json:"email_from_address"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// Sender is what a campaign sends as, copied from Settings when it is approved.
type Sender struct {
	SMSSender        string `json:"sms_sender"`
	EmailFromName    string `json:"email_from_name"`
	EmailFromAddress string `json:"email_from_address"`
}

const segmentCols = `id, name, rule, created_at, updated_at`

func scanSegment(row pgx.Row) (Segment, error) {
	var s Segment
	var rule []byte
	if err := row.Scan(&s.ID, &s.Name, &rule, &s.CreatedAt, &s.UpdatedAt); err != nil {
		return s, notFound(err)
	}
	json.Unmarshal(rule, &s.Rule)
	return s, nil
}

// notFound maps no-row to ErrNotFound and a unique violation to ErrNameTaken.
func notFound(err error) error {
	var pg *pgconn.PgError
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return ErrNotFound
	case errors.As(err, &pg) && pg.Code == "23505":
		return ErrNameTaken
	}
	return err
}

func ListSegments(ctx context.Context, db *pgxpool.Pool) ([]Segment, error) {
	rows, err := db.Query(ctx, `SELECT `+segmentCols+` FROM segments ORDER BY lower(name)`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Segment, error) { return scanSegment(r) })
}

func CreateSegment(ctx context.Context, db *pgxpool.Pool, name string, r audience.Rule) (Segment, error) {
	rule, _ := json.Marshal(r)
	return scanSegment(db.QueryRow(ctx, `INSERT INTO segments (name, rule) VALUES ($1, $2) RETURNING `+segmentCols, name, rule))
}

func UpdateSegment(ctx context.Context, db *pgxpool.Pool, id int64, name string, r audience.Rule) (Segment, error) {
	rule, _ := json.Marshal(r)
	return scanSegment(db.QueryRow(ctx, `UPDATE segments SET name=$2, rule=$3, updated_at=now() WHERE id=$1 RETURNING `+segmentCols, id, name, rule))
}

func DeleteSegment(ctx context.Context, db *pgxpool.Pool, id int64) error {
	return deleted(db.Exec(ctx, `DELETE FROM segments WHERE id=$1`, id))
}

func deleted(tag pgconn.CommandTag, err error) error {
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

const templateCols = `id, name, brief, created_at, updated_at`

func scanTemplate(row pgx.Row) (Template, error) {
	var t Template
	err := row.Scan(&t.ID, &t.Name, &t.Brief, &t.CreatedAt, &t.UpdatedAt)
	return t, notFound(err)
}

func ListTemplates(ctx context.Context, db *pgxpool.Pool) ([]Template, error) {
	rows, err := db.Query(ctx, `SELECT `+templateCols+` FROM templates ORDER BY id`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Template, error) { return scanTemplate(r) })
}

func CreateTemplate(ctx context.Context, db *pgxpool.Pool, name, brief string) (Template, error) {
	return scanTemplate(db.QueryRow(ctx, `INSERT INTO templates (name, brief) VALUES ($1, $2) RETURNING `+templateCols, name, brief))
}

func UpdateTemplate(ctx context.Context, db *pgxpool.Pool, id int64, name, brief string) (Template, error) {
	return scanTemplate(db.QueryRow(ctx, `UPDATE templates SET name=$2, brief=$3, updated_at=now() WHERE id=$1 RETURNING `+templateCols, id, name, brief))
}

func DeleteTemplate(ctx context.Context, db *pgxpool.Pool, id int64) error {
	return deleted(db.Exec(ctx, `DELETE FROM templates WHERE id=$1`, id))
}

const settingsCols = `workspace_name, sms_sender, email_from_name, email_from_address, updated_at`

func scanSettings(row pgx.Row) (Settings, error) {
	var s Settings
	err := row.Scan(&s.WorkspaceName, &s.SMSSender, &s.EmailFromName, &s.EmailFromAddress, &s.UpdatedAt)
	return s, err
}

func GetSettings(ctx context.Context, db *pgxpool.Pool) (Settings, error) {
	return scanSettings(db.QueryRow(ctx, `SELECT `+settingsCols+` FROM settings`))
}

func PutSettings(ctx context.Context, db *pgxpool.Pool, s Settings) (Settings, error) {
	return scanSettings(db.QueryRow(ctx, `UPDATE settings SET workspace_name=$1, sms_sender=$2, email_from_name=$3, email_from_address=$4, updated_at=now() RETURNING `+settingsCols,
		s.WorkspaceName, s.SMSSender, s.EmailFromName, s.EmailFromAddress))
}

// DuplicateCampaign copies name, brief, rule and both contents into a new draft. No LLM call.
func DuplicateCampaign(ctx context.Context, db *pgxpool.Pool, id int64) (int64, error) {
	var nid int64
	err := db.QueryRow(ctx, `INSERT INTO campaigns (name, brief, rule, content, content_b)
		SELECT name, brief, rule, content, content_b FROM campaigns WHERE id=$1 RETURNING id`, id).Scan(&nid)
	return nid, notFound(err)
}
