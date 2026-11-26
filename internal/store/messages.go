package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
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
			RETURNING m.id, m.campaign_id, m.channel, m.recipient, m.subject, m.body, m.attempts, m.throttle_attempts, m.lease_token::text
		), started AS (
			UPDATE campaigns SET status = 'sending'
			WHERE status = 'approved' AND id IN (SELECT campaign_id FROM claimed)
		)
		SELECT * FROM claimed`, channel, n, lease)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[Message])
}

// The Mark* updates apply only while the caller still holds the lease.

func MarkSent(ctx context.Context, db *pgxpool.Pool, m Message, providerID string) error {
	_, err := db.Exec(ctx, `UPDATE messages SET status='sent', provider_message_id=$3, attempts=attempts+1,
		lease_until=NULL, updated_at=now() WHERE id=$1 AND lease_token=$2::uuid AND status='sending'`, m.ID, m.LeaseToken, providerID)
	return err
}

func MarkRetry(ctx context.Context, db *pgxpool.Pool, m Message, delay time.Duration, throttle bool, lastErr string) error {
	_, err := db.Exec(ctx, `UPDATE messages SET status='retrying', next_attempt_at=now()+$3::interval,
		attempts=attempts+CASE WHEN $4 THEN 0 ELSE 1 END, throttle_attempts=throttle_attempts+CASE WHEN $4 THEN 1 ELSE 0 END,
		last_error=$5, lease_until=NULL, updated_at=now() WHERE id=$1 AND lease_token=$2::uuid AND status='sending'`,
		m.ID, m.LeaseToken, delay, throttle, lastErr)
	return err
}

func MarkFailed(ctx context.Context, db *pgxpool.Pool, m Message, lastErr string) error {
	_, err := db.Exec(ctx, `UPDATE messages SET status='failed', attempts=attempts+1, last_error=$3,
		lease_until=NULL, updated_at=now() WHERE id=$1 AND lease_token=$2::uuid AND status='sending'`, m.ID, m.LeaseToken, lastErr)
	return err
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
	_, err := db.Exec(ctx, `UPDATE campaigns c SET status='done' WHERE status IN ('approved', 'sending')
		AND NOT EXISTS (SELECT 1 FROM messages m WHERE m.campaign_id = c.id AND m.status IN ('queued', 'sending', 'retrying'))`)
	return err
}
