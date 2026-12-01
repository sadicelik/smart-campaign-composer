package send

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sadicelik/smart-campaign-composer/internal/audience"
	"github.com/sadicelik/smart-campaign-composer/internal/content"
)

var (
	ErrConflict       = errors.New("campaign is not a draft or was changed; reload and retry")
	ErrEmptyAudience  = errors.New("no consenting users in the audience")
	ErrInvalidContent = errors.New("content does not pass validation")
	ErrInvalidRule    = errors.New("rule does not pass validation")
	ErrBadSendAt      = errors.New("send time must be between 1 minute and 30 days from now")
)

// MinScheduleLead and MaxScheduleAhead bound a scheduled send time.
const (
	MinScheduleLead  = time.Minute
	MaxScheduleAhead = 30 * 24 * time.Hour
)

// Approve freezes a draft and creates one message row per consenting (user, channel).
// A zero sendAt sends now; otherwise the rows wait until sendAt and the campaign is "scheduled".
// The row lock + version check make concurrent approvals safe; UNIQUE(campaign_id,
// user_id, channel) with ON CONFLICT DO NOTHING makes duplicate rows impossible.
func Approve(ctx context.Context, db *pgxpool.Pool, campaignID int64, version int, sendAt time.Time) (int, error) {
	newStatus, due := "approved", any(nil) // nil due → the database's now(), same clock as the claim query
	if !sendAt.IsZero() {
		if d := time.Until(sendAt); d < MinScheduleLead || d > MaxScheduleAhead {
			return 0, ErrBadSendAt
		}
		newStatus, due = "scheduled", sendAt
	}
	tx, err := db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	var r audience.Rule
	var c content.Content
	var b *content.B
	var brief, status string
	var v int
	err = tx.QueryRow(ctx, `SELECT brief, rule, content, content_b, status, version FROM campaigns WHERE id=$1 FOR UPDATE`, campaignID).
		Scan(&brief, &r, &c, &b, &status, &v)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && (status != "draft" || v != version)) {
		return 0, ErrConflict
	}
	if err != nil {
		return 0, err
	}
	if len(audience.Validate(r)) > 0 || len(r.Unsupported) > 0 {
		return 0, ErrInvalidRule
	}
	counts, err := audience.Count(ctx, tx, r)
	if err != nil {
		return 0, err
	}
	if counts.SMS+counts.Email == 0 {
		return 0, ErrEmptyAudience
	}
	langs, longest, err := audience.Stats(ctx, tx, r)
	if err != nil {
		return 0, err
	}
	errs := content.ValidateChannels(c, langs, r.Channels, longest, brief)
	if b != nil {
		errs = append(errs, content.ValidateB(c, *b, langs, r.Channels, longest, brief)...)
	}
	if len(errs) > 0 {
		return 0, fmt.Errorf("%w: %v", ErrInvalidContent, errs)
	}

	created := 0
	for _, ch := range r.Channels {
		where, args := audience.Where(r)
		p := func(v any) string { args = append(args, v); return fmt.Sprintf("$%d", len(args)) }
		// A/B: a stable per-(campaign, user) coin flip, so both channels and every retry agree.
		// "& 1" rather than abs()%2: abs(hashtext) overflows on the minimum int4.
		variant := "'a'"
		if b != nil {
			variant = fmt.Sprintf("(CASE WHEN hashtext(%s::text || ':' || u.id::text) & 1 = 0 THEN 'a' ELSE 'b' END)", p(fmt.Sprint(campaignID)))
		}
		// Render placeholders in SQL so one statement inserts the whole channel.
		render := func(field func(content.Variant) string) string {
			cases := ""
			for _, l := range langs {
				if b == nil {
					cases += fmt.Sprintf(" WHEN u.language = %s::text THEN %s::text", p(l), p(field(c[l])))
					continue
				}
				cases += fmt.Sprintf(" WHEN u.language = %s::text AND %s = 'a' THEN %s::text WHEN u.language = %[1]s::text THEN %[4]s::text",
					p(l), variant, p(field(c[l])), p(field(b.Content[l])))
			}
			return "replace(replace(CASE" + cases + " END, '{{first_name}}', u.first_name), '{{city}}', u.city)"
		}
		var recipient, subject, body string
		if ch == "email" {
			recipient = "u.email"
			subject = render(func(v content.Variant) string { return v.Email.Subject })
			body = render(func(v content.Variant) string { return v.Email.Body })
		} else {
			recipient, subject = "u.phone", "NULL"
			body = render(func(v content.Variant) string { return v.SMS.Body })
		}
		sql := fmt.Sprintf(`INSERT INTO messages (campaign_id, user_id, channel, language, recipient, subject, body, next_attempt_at, variant)
			SELECT %s::bigint, u.id, %s::text, u.language, %s, %s, %s, COALESCE(%s::timestamptz, now()), %s FROM users u WHERE %s AND u.%s_opt_in
			ON CONFLICT DO NOTHING`, p(campaignID), p(ch), recipient, subject, body, p(due), variant, where, ch)
		tag, err := tx.Exec(ctx, sql, args...)
		if err != nil {
			return 0, err
		}
		created += int(tag.RowsAffected())
	}
	// The sender is snapshotted here: editing Settings later never changes an approved send.
	if _, err := tx.Exec(ctx, `UPDATE campaigns SET status=$2, send_at=$3, version=version+1, approved_at=now(),
		sender=(SELECT jsonb_build_object('sms_sender', sms_sender, 'email_from_name', email_from_name, 'email_from_address', email_from_address) FROM settings)
		WHERE id=$1`,
		campaignID, newStatus, due); err != nil {
		return 0, err
	}
	return created, tx.Commit(ctx)
}
