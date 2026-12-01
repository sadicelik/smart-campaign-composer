package store

import (
	"context"
	"encoding/json"
	"errors"
	"net/mail"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Message struct {
	ID               int64
	CampaignID       int64
	Channel          string
	Recipient        string
	Subject          *string
	Body             string
	Attempts         int
	ThrottleAttempts int
	LeaseToken       string
	Consent          bool   // the user's consent for this channel at claim time
	Variant          string // "a" or "b"
	SenderJSON       []byte // the campaign's sender snapshot, or the current settings when it has none
	From             string `db:"-"` // derived from SenderJSON: SMS sender ID, or a quoted "Name <address>" for email
}

// ClaimBatch leases up to n due messages of one channel. SKIP LOCKED lets many
// workers claim concurrently; an expired lease (crashed worker) makes a row claimable again.
func ClaimBatch(ctx context.Context, db *pgxpool.Pool, channel string, n int, lease time.Duration) ([]Message, error) {
	rows, err := db.Query(ctx, `
		WITH due AS (
			SELECT id FROM messages
			WHERE channel = $1 AND next_attempt_at <= now()
			  AND (status IN ('queued', 'retrying') OR (status = 'sending' AND lease_until < now()))
			ORDER BY next_attempt_at, id
			LIMIT $2
			FOR UPDATE SKIP LOCKED
		), claimed AS (
			UPDATE messages m SET status = 'sending', lease_until = now() + $3::interval,
				lease_token = gen_random_uuid(), updated_at = now()
			FROM due WHERE m.id = due.id
			RETURNING m.id, m.campaign_id, m.channel, m.recipient, m.subject, m.body, m.attempts, m.throttle_attempts, m.lease_token::text,
				(SELECT CASE m.channel WHEN 'sms' THEN u.sms_opt_in ELSE u.email_opt_in END FROM users u WHERE u.id = m.user_id),
				m.variant,
				-- No snapshot (approved by an older binary): fall back to the current settings, never to an empty sender.
				(SELECT COALESCE(c.sender, (SELECT jsonb_build_object('sms_sender', sms_sender, 'email_from_name', email_from_name,
					'email_from_address', email_from_address) FROM settings)) FROM campaigns c WHERE c.id = m.campaign_id)
		), started AS (
			UPDATE campaigns SET status = 'sending'
			WHERE status IN ('approved', 'scheduled') AND id IN (SELECT campaign_id FROM claimed)
		)
		SELECT * FROM claimed`, channel, n, lease)
	if err != nil {
		return nil, err
	}
	ms, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Message])
	for i := range ms {
		ms[i].From = senderFor(ms[i].Channel, ms[i].SenderJSON)
	}
	return ms, err
}

// senderFor turns a sender snapshot into what the provider gets. The email form is built by
// net/mail, so a display name is quoted (or RFC 2047-encoded) and can never add an address.
func senderFor(channel string, raw []byte) string {
	var s Sender
	json.Unmarshal(raw, &s)
	if channel == "sms" {
		return s.SMSSender
	}
	return (&mail.Address{Name: s.EmailFromName, Address: s.EmailFromAddress}).String()
}

// ErrLeaseLost means another worker reclaimed the row after this worker's lease expired.
var ErrLeaseLost = errors.New("store: lease lost")

// Renew extends the caller's lease; false means the lease was lost and the row must not be sent.
func Renew(ctx context.Context, db *pgxpool.Pool, m Message, lease time.Duration) (bool, error) {
	tag, err := db.Exec(ctx, `UPDATE messages SET lease_until=now()+$3::interval
		WHERE id=$1 AND lease_token=$2::uuid AND status='sending'`, m.ID, m.LeaseToken, lease)
	return err == nil && tag.RowsAffected() == 1, err
}

func leased(tag pgconn.CommandTag, err error) error {
	if err == nil && tag.RowsAffected() == 0 {
		return ErrLeaseLost
	}
	return err
}

// The Mark* updates apply only while the caller still holds the lease.

func MarkSent(ctx context.Context, db *pgxpool.Pool, m Message, providerID string) error {
	return leased(db.Exec(ctx, `UPDATE messages SET status='sent', provider_message_id=$3, attempts=attempts+1,
		lease_until=NULL, updated_at=now() WHERE id=$1 AND lease_token=$2::uuid AND status='sending'`, m.ID, m.LeaseToken, providerID))
}

func MarkRetry(ctx context.Context, db *pgxpool.Pool, m Message, delay time.Duration, throttle bool, lastErr string) error {
	return leased(db.Exec(ctx, `UPDATE messages SET status='retrying', next_attempt_at=now()+$3::interval,
		attempts=attempts+CASE WHEN $4 THEN 0 ELSE 1 END, throttle_attempts=throttle_attempts+CASE WHEN $4 THEN 1 ELSE 0 END,
		last_error=$5, lease_until=NULL, updated_at=now() WHERE id=$1 AND lease_token=$2::uuid AND status='sending'`,
		m.ID, m.LeaseToken, delay, throttle, lastErr))
}

func MarkFailed(ctx context.Context, db *pgxpool.Pool, m Message, lastErr string) error {
	return leased(db.Exec(ctx, `UPDATE messages SET status='failed', attempts=attempts+1, last_error=$3,
		lease_until=NULL, updated_at=now() WHERE id=$1 AND lease_token=$2::uuid AND status='sending'`, m.ID, m.LeaseToken, lastErr))
}

// MarkSkipped ends a message without sending it, e.g. when consent was withdrawn after approval.
func MarkSkipped(ctx context.Context, db *pgxpool.Pool, m Message, reason string) error {
	return leased(db.Exec(ctx, `UPDATE messages SET status='skipped', last_error=$3,
		lease_until=NULL, updated_at=now() WHERE id=$1 AND lease_token=$2::uuid AND status='sending'`, m.ID, m.LeaseToken, reason))
}

// Release hands unsent leased rows back to the queue on shutdown.
func Release(ctx context.Context, db *pgxpool.Pool, ms []Message) error {
	for _, m := range ms {
		if _, err := db.Exec(ctx, `UPDATE messages SET status=CASE WHEN attempts+throttle_attempts > 0 THEN 'retrying' ELSE 'queued' END,
			lease_until=NULL, updated_at=now() WHERE id=$1 AND lease_token=$2::uuid AND status='sending'`, m.ID, m.LeaseToken); err != nil {
			return err
		}
	}
	return nil
}

// FinishCampaigns marks sending campaigns done when no message is still pending.
func FinishCampaigns(ctx context.Context, db *pgxpool.Pool) error {
	_, err := db.Exec(ctx, `UPDATE campaigns c SET status='done' WHERE status IN ('approved', 'scheduled', 'sending')
		AND NOT EXISTS (SELECT 1 FROM messages m WHERE m.campaign_id = c.id AND m.status IN ('queued', 'sending', 'retrying'))`)
	return err
}

var statuses = []string{"queued", "sending", "sent", "retrying", "failed", "skipped"}

// StatusTotals returns message counts by status for every campaign.
func StatusTotals(ctx context.Context, db *pgxpool.Pool) (map[int64]map[string]int, error) {
	rows, err := db.Query(ctx, `SELECT campaign_id, status, count(*) FROM messages GROUP BY 1, 2`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int64]map[string]int{}
	for rows.Next() {
		var id int64
		var st string
		var n int
		if err := rows.Scan(&id, &st, &n); err != nil {
			return nil, err
		}
		if out[id] == nil {
			out[id] = map[string]int{}
		}
		out[id][st] = n
	}
	return out, rows.Err()
}

type Failure struct {
	Channel       string     `json:"channel"`
	UserID        int64      `json:"user_id"`
	Status        string     `json:"status"`
	Reason        string     `json:"reason"`
	Attempts      int        `json:"attempts"`
	Throttles     int        `json:"throttles"`
	NextAttemptAt *time.Time `json:"next_attempt_at"`
}

type Progress struct {
	CampaignStatus string                    `json:"campaign_status"`
	SendAt         *time.Time                `json:"send_at"`
	PerChannel     map[string]map[string]int `json:"per_channel"`
	RecentFailures []Failure                 `json:"recent_failures"`
}

// CampaignProgress feeds the live dashboard.
func CampaignProgress(ctx context.Context, db *pgxpool.Pool, id int64) (Progress, error) {
	p := Progress{PerChannel: map[string]map[string]int{}, RecentFailures: []Failure{}}
	if err := db.QueryRow(ctx, `SELECT status, send_at FROM campaigns WHERE id=$1`, id).Scan(&p.CampaignStatus, &p.SendAt); err != nil {
		return p, err
	}
	rows, err := db.Query(ctx, `SELECT channel, status, count(*) FROM messages WHERE campaign_id=$1 GROUP BY 1, 2`, id)
	if err != nil {
		return p, err
	}
	for rows.Next() {
		var ch, st string
		var n int
		if err := rows.Scan(&ch, &st, &n); err != nil {
			return p, err
		}
		if p.PerChannel[ch] == nil {
			p.PerChannel[ch] = map[string]int{}
			for _, s := range statuses {
				p.PerChannel[ch][s] = 0
			}
		}
		p.PerChannel[ch][st] = n
	}
	if err := rows.Err(); err != nil {
		return p, err
	}
	rows, err = db.Query(ctx, `SELECT channel, user_id, status, last_error, attempts, throttle_attempts,
		CASE WHEN status='retrying' THEN next_attempt_at END
		FROM messages WHERE campaign_id=$1 AND last_error IS NOT NULL AND status IN ('retrying','failed')
		ORDER BY updated_at DESC LIMIT 20`, id)
	if err != nil {
		return p, err
	}
	fails, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Failure])
	if fails != nil {
		p.RecentFailures = fails
	}
	return p, err
}

// QueueDepth counts messages not yet in a final state, per channel.
func QueueDepth(ctx context.Context, db *pgxpool.Pool) (map[string]int, error) {
	out := map[string]int{"sms": 0, "email": 0}
	rows, err := db.Query(ctx, `SELECT channel, count(*) FROM messages WHERE status IN ('queued','sending','retrying') GROUP BY 1`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var ch string
		var n int
		if err := rows.Scan(&ch, &n); err != nil {
			return nil, err
		}
		out[ch] = n
	}
	return out, rows.Err()
}

// MarkClicked records a simulated click once. ok is false when the row was already
// clicked (a repeated event) or does not exist.
func MarkClicked(ctx context.Context, db *pgxpool.Pool, messageID int64, at time.Time) (channel, variant string, ok bool, err error) {
	err = db.QueryRow(ctx, `UPDATE messages SET clicked_at=$2 WHERE id=$1 AND clicked_at IS NULL RETURNING channel, variant`,
		messageID, at).Scan(&channel, &variant)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", false, nil
	}
	return channel, variant, err == nil, err
}

// VariantStat counts one A/B variant's delivered and (simulated) clicked messages.
type VariantStat struct {
	Sent    int `json:"sent"`
	Clicked int `json:"clicked"`
}

// VariantTotals counts sent and clicked messages per variant on one channel; a click
// counts only once its message is marked sent, so CTR never exceeds 100%.
func VariantTotals(ctx context.Context, db *pgxpool.Pool, campaignID int64, channel string) (map[string]VariantStat, error) {
	out := map[string]VariantStat{"a": {}, "b": {}}
	rows, err := db.Query(ctx, `SELECT variant, count(*), count(clicked_at) FROM messages
		WHERE campaign_id=$1 AND channel=$2 AND status='sent' GROUP BY variant`, campaignID, channel)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var v string
		var s VariantStat
		if err := rows.Scan(&v, &s.Sent, &s.Clicked); err != nil {
			return nil, err
		}
		out[v] = s
	}
	return out, rows.Err()
}
