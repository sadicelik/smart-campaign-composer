package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/sadicelik/smart-campaign-composer/internal/audience"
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
	cont, err := s.Gen.Content(ctx, c.Brief, c.Rule, langs, longest, func(attempt int, text string) {
		out.send("delta", map[string]any{"attempt": attempt, "text": text})
	})
	if err != nil {
		rec := errorRecorder{}
		s.llmFailed(&rec, "content", err)
		out.send("error", rec.body)
		return
	}
	version, err := store.SetContent(ctx, s.DB, id, c.Version, cont)
	if errors.Is(err, store.ErrStale) {
		out.send("error", apiError{Error: "conflict", Message: "campaign changed while generating; reload"})
		return
	} else if err != nil {
		out.send("error", apiError{Error: "internal", Message: "could not save content"})
		return
	}
	c.Content, c.Version = cont, version
	v, err := s.view(ctx, c)
	if err != nil {
		out.send("error", apiError{Error: "internal", Message: "could not validate content"})
		return
	}
	out.send("done", map[string]any{"content": cont, "version": version, "errors": v.Errors})
}

// errorRecorder captures the JSON body llmFailed would write, to reuse it as an SSE event.
type errorRecorder struct {
	h    http.Header
	body json.RawMessage
}

func (r *errorRecorder) Header() http.Header {
	if r.h == nil {
		r.h = http.Header{}
	}
	return r.h
}
func (r *errorRecorder) Write(b []byte) (int, error) {
	r.body = append(r.body, b...)
	return len(b), nil
}
func (r *errorRecorder) WriteHeader(int) {}

// events pushes campaign progress every second until the client leaves.
func (s *Server) events(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if _, err := store.GetCampaign(r.Context(), s.DB, id); err != nil {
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
		out.send("status", st)
		select {
		case <-r.Context().Done():
			return
		case <-tick.C:
		}
	}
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
