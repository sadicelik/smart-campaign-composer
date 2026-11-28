package send

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sadicelik/smart-campaign-composer/internal/store"
)

// ClickPoller copies the provider's (simulated) click events into messages.clicked_at.
// shortcut: real providers push signed webhooks; polling avoids opening an inbound
// endpoint for the demo. The cursor lives in memory: after a restart it re-reads from 0,
// which is safe because MarkClicked records each click once.
type ClickPoller struct {
	DB      *pgxpool.Pool
	BaseURL string
	Metrics *Metrics
	Client  *http.Client // nil: http.DefaultClient
	after   int
	epoch   int64 // the provider's restart id the cursor belongs to
}

type clickEvent struct {
	Seq            int       `json:"seq"`
	IdempotencyKey string    `json:"idempotency_key"`
	At             time.Time `json:"at"`
}

// Poll reads every visible event after the cursor, page by page.
func (p *ClickPoller) Poll(ctx context.Context) error {
	client := p.Client
	if client == nil {
		client = http.DefaultClient
	}
	for {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("%s/events?after=%d", p.BaseURL, p.after), nil)
		if err != nil {
			return err
		}
		resp, err := client.Do(req)
		if err != nil {
			return err
		}
		var page struct {
			Events []clickEvent
			Epoch  int64
		}
		err = json.NewDecoder(resp.Body).Decode(&page)
		resp.Body.Close()
		if err != nil {
			return fmt.Errorf("click events: %w", err)
		}
		if page.Epoch != p.epoch { // the provider (re)started and numbers events from 1 again
			p.epoch, p.after = page.Epoch, 0
			continue
		}
		if len(page.Events) == 0 {
			return nil
		}
		for _, e := range page.Events {
			// Our Idempotency-Key is "msg-<id>"; keys we did not send are ignored.
			id, err := strconv.ParseInt(strings.TrimPrefix(e.IdempotencyKey, "msg-"), 10, 64)
			if err == nil {
				ch, variant, ok, err := store.MarkClicked(ctx, p.DB, id, e.At)
				if err != nil {
					return err
				}
				if ok {
					p.Metrics.Add(fmt.Sprintf(`messages_clicked_total{channel=%q,variant=%q}`, ch, variant), 1)
				}
			}
			p.after = e.Seq
		}
	}
}

// Run polls every `every` until ctx ends.
func (p *ClickPoller) Run(ctx context.Context, every time.Duration) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		if err := p.Poll(ctx); err != nil && ctx.Err() == nil {
			log.Printf("click poller: %v", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}
