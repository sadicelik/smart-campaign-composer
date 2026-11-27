package send

import (
	"context"
	"fmt"
	"log"
	"math/rand/v2"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sadicelik/smart-campaign-composer/internal/store"
	"golang.org/x/time/rate"
)

const batchSize = 10

// Workers deliver queued messages. Limiters are per channel and shared by that
// channel's goroutines. shortcut: limiters are in-process, so running several api
// replicas multiplies the rate; move to a DB- or Redis-backed bucket before scaling out.
type Workers struct {
	DB         *pgxpool.Pool
	P          Provider
	PerChannel int
	Limiters   map[string]*rate.Limiter
	Lease      time.Duration
	Metrics    *Metrics
	alive      sync.Map // channel -> last loop time, read by /healthz
}

// Run blocks until ctx is cancelled and every in-flight send has finished.
func (w *Workers) Run(ctx context.Context) error {
	var wg sync.WaitGroup
	for ch := range w.Limiters {
		for range w.PerChannel {
			wg.Add(1)
			go func() { defer wg.Done(); w.loop(ctx, ch) }()
		}
	}
	wg.Add(1)
	go func() { // campaign completion sweep
		defer wg.Done()
		for tick := time.NewTicker(500 * time.Millisecond); ; {
			select {
			case <-ctx.Done():
				tick.Stop()
				return
			case <-tick.C:
				if err := store.FinishCampaigns(ctx, w.DB); err != nil && ctx.Err() == nil {
					log.Printf("finish campaigns: %v", err)
				}
			}
		}
	}()
	wg.Wait()
	return nil
}

// Healthy reports whether every channel loop ran recently.
func (w *Workers) Healthy() bool {
	for ch := range w.Limiters {
		t, ok := w.alive.Load(ch)
		if !ok || time.Since(t.(time.Time)) > 10*time.Second {
			return false
		}
	}
	return true
}

func (w *Workers) loop(ctx context.Context, ch string) {
	for ctx.Err() == nil {
		w.alive.Store(ch, time.Now())
		batch, err := store.ClaimBatch(ctx, w.DB, ch, batchSize, w.Lease)
		if err != nil {
			if ctx.Err() == nil {
				log.Printf("claim %s: %v", ch, err)
			}
			sleep(ctx, time.Second)
			continue
		}
		if len(batch) == 0 {
			sleep(ctx, 200*time.Millisecond)
			continue
		}
		for i, m := range batch {
			if err := w.Limiters[ch].Wait(ctx); err != nil {
				// Shutting down: hand the rest back instead of waiting for leases to expire.
				store.Release(context.WithoutCancel(ctx), w.DB, batch[i:])
				return
			}
			// The limiter wait or a slow provider may have outlived the lease: renew it, and skip
			// the row if another worker already reclaimed it.
			if ok, err := store.Renew(ctx, w.DB, m, w.Lease); !ok {
				if err != nil && ctx.Err() == nil {
					log.Printf("renew message %d: %v", m.ID, err)
				}
				continue
			}
			w.deliver(context.WithoutCancel(ctx), m) // an in-flight send always finishes and is recorded
		}
	}
}

func (w *Workers) deliver(ctx context.Context, m store.Message) {
	if !m.Consent { // withdrawn between approval and send time (scheduled campaigns)
		if err := store.MarkSkipped(ctx, w.DB, m, "consent withdrawn"); err != nil {
			log.Printf("skip message %d: %v", m.ID, err)
			return
		}
		w.Metrics.Add(fmt.Sprintf(`messages_skipped_total{channel=%q}`, m.Channel), 1)
		return
	}
	start := time.Now()
	o := w.P.Send(ctx, m)
	w.Metrics.Add("send_duration_seconds_sum", time.Since(start).Seconds())
	w.Metrics.Add("send_duration_seconds_count", 1)

	var err error
	if o.Err == nil && o.Status >= 200 && o.Status < 300 {
		if err = store.MarkSent(ctx, w.DB, m, o.ProviderID); err == nil {
			w.Metrics.Add(fmt.Sprintf(`messages_sent_total{channel=%q}`, m.Channel), 1)
		}
	} else {
		reason := fmt.Sprintf("HTTP %d", o.Status)
		if o.Err != nil {
			reason = "network: " + o.Err.Error()
		}
		attempt, throttles := m.Attempts+1, m.ThrottleAttempts
		if o.Err == nil && o.Status == 429 {
			attempt, throttles = m.Attempts, m.ThrottleAttempts+1
		}
		d := Decide(o, attempt, throttles, rand.Float64)
		if d.Retry {
			err = store.MarkRetry(ctx, w.DB, m, d.Delay, d.CountsAs == "throttle", reason)
			w.Metrics.Add(fmt.Sprintf(`messages_retried_total{channel=%q,reason=%q}`, m.Channel, d.CountsAs), 1)
		} else {
			err = store.MarkFailed(ctx, w.DB, m, reason)
			w.Metrics.Add(fmt.Sprintf(`messages_failed_total{channel=%q}`, m.Channel), 1)
		}
	}
	if err != nil {
		log.Printf("mark message %d: %v", m.ID, err)
	}
}

func sleep(ctx context.Context, d time.Duration) {
	select {
	case <-ctx.Done():
	case <-time.After(d):
	}
}
