package send

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrAlreadySending = errors.New("sending has started; the schedule can no longer be cancelled")

// Cancel returns a scheduled campaign to draft and deletes its unsent rows. It is
// all-or-nothing: if any row was already claimed by a worker, nothing changes.
func Cancel(ctx context.Context, db *pgxpool.Pool, campaignID int64, version int) (int, error) {
	tx, err := db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	var status string
	var v int
	err = tx.QueryRow(ctx, `SELECT status, version FROM campaigns WHERE id=$1 FOR UPDATE`, campaignID).Scan(&status, &v)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && (status != "scheduled" || v != version)) {
		return 0, ErrConflict
	}
	if err != nil {
		return 0, err
	}
	// ClaimBatch locks message rows first and the campaign second; waiting here for those
	// rows (campaign first) would deadlock. A row we can't lock at once is being claimed.
	if _, err := tx.Exec(ctx, `SELECT 1 FROM messages WHERE campaign_id=$1 FOR UPDATE NOWAIT`, campaignID); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "55P03" { // lock_not_available
			return 0, ErrAlreadySending
		}
		return 0, err
	}
	var total int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM messages WHERE campaign_id=$1`, campaignID).Scan(&total); err != nil {
		return 0, err
	}
	// Rows a worker holds stay locked; their status is no longer 'queued', so they survive the delete.
	tag, err := tx.Exec(ctx, `DELETE FROM messages WHERE campaign_id=$1 AND status='queued'`, campaignID)
	if err != nil {
		return 0, err
	}
	if int(tag.RowsAffected()) != total {
		return 0, ErrAlreadySending // deferred Rollback restores the deleted rows
	}
	var nv int
	err = tx.QueryRow(ctx, `UPDATE campaigns SET status='draft', send_at=NULL, approved_at=NULL, version=version+1
		WHERE id=$1 RETURNING version`, campaignID).Scan(&nv)
	if err != nil {
		return 0, err
	}
	return nv, tx.Commit(ctx)
}
