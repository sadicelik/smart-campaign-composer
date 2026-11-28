package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/sadicelik/smart-campaign-composer/internal/audience"
	"github.com/sadicelik/smart-campaign-composer/internal/content"
	"github.com/sadicelik/smart-campaign-composer/internal/send"
	"github.com/sadicelik/smart-campaign-composer/internal/store"
)

type sseWriter struct {
	w http.ResponseWriter
	f http.Flusher
}

func startSSE(w http.ResponseWriter) *sseWriter {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Accel-Buffering", "no") // nginx: don't buffer the stream
	w.WriteHeader(200)
	f, _ := w.(http.Flusher)
	s := &sseWriter{w, f}
	if f != nil {
		f.Flush()
	}
	return s
}

func (s *sseWriter) send(event string, v any) {
	b, _ := json.Marshal(v)
	fmt.Fprintf(s.w, "event: %s\ndata: %s\n\n", event, b)
	if s.f != nil {
		s.f.Flush()
	}
}

// generate streams content from the LLM; closing the tab cancels the model call via r.Context().
func (s *Server) generate(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	// Every outcome, including early ones, is an SSE event: a plain JSON error would
	// surface in the browser's EventSource only as an anonymous connection error.
	out := startSSE(w)
	ctx := r.Context()
	c, err := store.GetCampaign(ctx, s.DB, id)
	if err != nil {
		out.send("error", apiError{Error: "not_found", Message: "no such campaign"})
		return
	}
	if c.Status != "draft" {
		out.send("error", apiError{Error: "conflict", Message: "campaign is already approved"})
		return
	}
	langs, longest, err := audience.Stats(ctx, s.DB, c.Rule)
	if err != nil {
		log.Printf("generate stats: %v", err)
		out.send("error", apiError{Error: "internal", Message: "could not read the audience"})
		return
	}
	if len(langs) == 0 {
		out.send("error", apiError{Error: "empty_audience", Message: "Nobody matches this audience. Loosen the rule, then write drafts."})
		return
	}
	pair, err := s.Gen.Content(ctx, c.Brief, c.Rule, langs, longest, func(attempt int, text string) {
		out.send("delta", map[string]any{"attempt": attempt, "text": text})
	})
	if _, e := s.llmError("content", err); e != nil {
		out.send("error", e)
		return
	}
	version, err := store.SetContent(ctx, s.DB, id, c.Version, pair.A, &pair.B)
	if errors.Is(err, store.ErrStale) {
		out.send("error", apiError{Error: "conflict", Message: "campaign changed while generating; reload"})
		return
	} else if err != nil {
		out.send("error", apiError{Error: "internal", Message: "could not save content"})
		return
	}
	c.Content, c.ContentB, c.Version = pair.A, &pair.B, version
	v, err := s.view(ctx, c)
	if err != nil {
		out.send("error", apiError{Error: "internal", Message: "could not validate content"})
		return
	}
	out.send("done", map[string]any{"content": pair.A, "content_b": pair.B, "version": version, "errors": v.Errors})
}

// events pushes campaign progress every second until the client leaves.
func (s *Server) events(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	c, err := store.GetCampaign(r.Context(), s.DB, id)
	if err != nil {
		internal(w, err)
		return
	}
	out := startSSE(w)
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		st, err := store.CampaignProgress(r.Context(), s.DB, id)
		if err != nil {
			return // client gone or DB down; the browser's EventSource reconnects
		}
		ab, err := s.abResult(r.Context(), c)
		if err != nil {
			return
		}
		out.send("status", struct {
			store.Progress
			AB *abResult `json:"ab"`
		}{st, ab})
		select {
		case <-r.Context().Done():
			return
		case <-tick.C:
		}
	}
}

// abResult is the live A/B comparison; nil when the campaign has no B.
type abResult struct {
	Channel  string                       `json:"channel"` // only the varied element's channel is compared
	Varies   string                       `json:"varies"`
	Variants map[string]store.VariantStat `json:"variants"`
	Lift     float64                      `json:"lift"`
	P        float64                      `json:"p_value"`
	Verdict  string                       `json:"verdict"`
}

func (s *Server) abResult(ctx context.Context, c store.Campaign) (*abResult, error) {
	if c.ContentB == nil {
		return nil, nil
	}
	ch := content.ChannelOf(c.ContentB.Varies)
	vs, err := store.VariantTotals(ctx, s.DB, c.ID, ch)
	if err != nil {
		return nil, err
	}
	res := &abResult{Channel: ch, Varies: c.ContentB.Varies, Variants: vs}
	res.Lift, res.P, res.Verdict = send.ZTest(vs["a"].Sent, vs["a"].Clicked, vs["b"].Sent, vs["b"].Clicked)
	return res, nil
}

// statsStream pushes global messages/sec per channel, from the sent counters.
func (s *Server) statsStream(w http.ResponseWriter, r *http.Request) {
	out := startSSE(w)
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	prev := s.Metrics.Snapshot()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-tick.C:
		}
		cur := s.Metrics.Snapshot()
		rate := func(ch string) float64 {
			k := fmt.Sprintf(`messages_sent_total{channel=%q}`, ch)
			return cur[k] - prev[k]
		}
		out.send("rate", map[string]any{"t": time.Now().Unix(), "sms_rps": rate("sms"), "email_rps": rate("email")})
		prev = cur
	}
}
