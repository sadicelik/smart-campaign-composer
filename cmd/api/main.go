// Command api runs the HTTP API and the send workers in one process.
package main

import (
	"context"
	"errors"
	"log"
	"math/rand/v2"
	"net"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sadicelik/smart-campaign-composer/internal/compose"
	"github.com/sadicelik/smart-campaign-composer/internal/config"
	"github.com/sadicelik/smart-campaign-composer/internal/httpapi"
	"github.com/sadicelik/smart-campaign-composer/internal/llm"
	"github.com/sadicelik/smart-campaign-composer/internal/send"
	"github.com/sadicelik/smart-campaign-composer/internal/store"
	"golang.org/x/time/rate"
)

func main() {
	cfg := config.Load()
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	db := connect(ctx, cfg.DatabaseURL)
	defer db.Close()
	if err := store.Migrate(ctx, db); err != nil {
		log.Fatalf("migrate: %v", err)
	}
	if err := store.Seed(ctx, db, 5000, rand.New(rand.NewPCG(2026, 11))); err != nil {
		log.Fatalf("seed: %v", err)
	}

	var model llm.LLM
	if cfg.AnthropicKey == "" {
		fake := llm.NewFake()
		fake.Delay = 15 * time.Millisecond // looks like streaming in the demo
		model = fake
		log.Print("ANTHROPIC_API_KEY empty: using the mock LLM")
	} else {
		model = llm.NewClaude(cfg.AnthropicKey, cfg.Model, "")
	}

	metrics := send.NewMetrics()
	// 16 goroutines per channel keep ~100/s in flight against 20-200ms provider latency; the limiter caps it.
	workers := &send.Workers{
		DB: db, P: send.NewHTTPProvider(cfg.ProviderURL, 3*time.Second), PerChannel: 16, Lease: 30 * time.Second,
		Limiters: map[string]*rate.Limiter{"sms": rate.NewLimiter(send.RatePerChannel, 1), "email": rate.NewLimiter(send.RatePerChannel, 1)},
		Metrics:  metrics,
	}
	workersDone := make(chan struct{})
	go func() { workers.Run(ctx); close(workersDone) }()
	clicks := &send.ClickPoller{DB: db, BaseURL: cfg.ProviderURL, Metrics: metrics, Client: &http.Client{Timeout: 5 * time.Second}}
	go clicks.Run(ctx, 2*time.Second)

	api := &httpapi.Server{DB: db, Gen: compose.Generator{LLM: model}, LLMName: model.Name(), Workers: workers, Metrics: metrics, AllowedHosts: cfg.AllowedHosts}
	// BaseContext: the signal cancels every request context, so open SSE streams end and Shutdown can drain.
	srv := &http.Server{Addr: cfg.Addr, Handler: api.Handler(), ReadHeaderTimeout: 10 * time.Second,
		BaseContext: func(net.Listener) context.Context { return ctx }}
	go func() {
		log.Printf("api listening on %s (llm: %s)", cfg.Addr, model.Name())
		if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()

	<-ctx.Done()
	log.Print("shutting down: draining HTTP and in-flight sends")
	shutdown, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	srv.Shutdown(shutdown)
	<-workersDone
}

// connect retries while Postgres starts up.
func connect(ctx context.Context, url string) *pgxpool.Pool {
	for i := 0; ; i++ {
		db, err := store.Open(ctx, url)
		if err == nil {
			return db
		}
		if i == 30 {
			log.Fatalf("database: %v", err)
		}
		log.Printf("waiting for database: %v", err)
		time.Sleep(time.Second)
	}
}
