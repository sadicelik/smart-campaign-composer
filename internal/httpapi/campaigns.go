package httpapi

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/sadicelik/smart-campaign-composer/internal/audience"
	"github.com/sadicelik/smart-campaign-composer/internal/compose"
	"github.com/sadicelik/smart-campaign-composer/internal/content"
	"github.com/sadicelik/smart-campaign-composer/internal/llm"
	"github.com/sadicelik/smart-campaign-composer/internal/send"
	"github.com/sadicelik/smart-campaign-composer/internal/store"
)

const maxBrief = 2000

// campaignView is everything the composer screen needs in one response.
type campaignView struct {
	store.Campaign
	Description         []string              `json:"description"`
	Counts              audience.Counts       `json:"counts"`
	Languages           []string              `json:"languages"`
	Longest             content.Longest       `json:"longest"`
	Errors              []audience.FieldError `json:"errors"`
	RegenerateSuggested bool                  `json:"regenerate_suggested,omitempty"`
}

func (s *Server) view(ctx context.Context, c store.Campaign) (campaignView, error) {
	v := campaignView{Campaign: c, Description: audience.Describe(c.Rule), Errors: []audience.FieldError{}}
	var err error
	if v.Counts, err = audience.Count(ctx, s.DB, c.Rule); err != nil {
		return v, err
	}
	if v.Languages, v.Longest, err = audience.Stats(ctx, s.DB, c.Rule); err != nil {
		return v, err
	}
	if c.Content != nil {
		v.Errors = append(v.Errors, content.ValidateChannels(c.Content, v.Languages, c.Rule.Channels, v.Longest, c.Brief)...)
		if c.ContentB != nil {
			v.Errors = append(v.Errors, content.ValidateB(c.Content, *c.ContentB, v.Languages, c.Rule.Channels, v.Longest, c.Brief)...)
		}
	}
	return v, nil
}

// briefRule validates a brief and asks the model for its rule and a proposed name; false means the answer was written.
func (s *Server) briefRule(w http.ResponseWriter, r *http.Request, brief *string) (audience.Rule, string, bool) {
	*brief = strings.TrimSpace(*brief)
	if *brief == "" || utf8.RuneCountInString(*brief) > maxBrief {
		fail(w, 400, "bad_brief", fmt.Sprintf("brief must be 1-%d characters", maxBrief), nil)
		return audience.Rule{}, "", false
	}
	rule, name, err := s.Gen.Rule(r.Context(), *brief)
	return rule, name, !s.llmFailed(w, "rule", err)
}

func (s *Server) createCampaign(w http.ResponseWriter, r *http.Request) {
	var in struct{ Brief string }
	if !readJSON(w, r, &in) {
		return
	}
	rule, name, ok := s.briefRule(w, r, &in.Brief)
	if !ok {
		return
	}
	id, _, err := store.CreateCampaign(r.Context(), s.DB, name, in.Brief, rule)
	if err != nil {
		internal(w, err)
		return
	}
	s.respond(w, r.Context(), 201, id, nil)
}

// llmError counts the outcome of a generator call and maps a failure to an HTTP
// status and body; it returns nil on success. Used for JSON and SSE answers alike.
func (s *Server) llmError(kind string, err error) (int, *apiError) {
	var ue *compose.UnsupportedError
	var ve *compose.ValidationError
	outcome, status, e := "ok", 0, (*apiError)(nil)
	switch {
	case err == nil:
	case errors.As(err, &ue):
		outcome, status = "unsupported", 422
		e = &apiError{Error: "unsupported", Message: "Bu kısmı anlayamadım: " + strings.Join(ue.Parts, "; "), Details: ue.Parts}
	case errors.As(err, &ve):
		outcome, status = "invalid", 422
		s.count("llm_validation_failures_total", fmt.Sprintf("kind=%q", kind))
		e = &apiError{Error: "invalid_" + kind, Message: "the model's answer did not pass validation", Details: ve.Errors}
	case errors.Is(err, llm.ErrRefused):
		outcome, status = "refused", 502
		e = &apiError{Error: "llm_refused", Message: "the model declined this brief"}
	case errors.Is(err, llm.ErrTruncated):
		outcome, status = "truncated", 502
		e = &apiError{Error: "llm_truncated", Message: "the model's answer was too long and got cut off; shorten the brief and try again"}
	default:
		log.Printf("llm %s: %v", kind, err) // the answer stays generic; the cause (e.g. an API 400) belongs in the log
		outcome, status = "error", 502
		e = &apiError{Error: "llm_error", Message: "the model could not be reached; try again"}
	}
	s.count("llm_requests_total", fmt.Sprintf("kind=%q,outcome=%q", kind, outcome))
	return status, e
}

func (s *Server) llmFailed(w http.ResponseWriter, kind string, err error) bool {
	status, e := s.llmError(kind, err)
	if e != nil {
		writeJSON(w, status, e)
	}
	return e != nil
}

func (s *Server) respond(w http.ResponseWriter, ctx context.Context, status int, id int64, prevLangs []string) {
	c, err := store.GetCampaign(ctx, s.DB, id)
	if err != nil {
		internal(w, err)
		return
	}
	v, err := s.view(ctx, c)
	if err != nil {
		internal(w, err)
		return
	}
	v.RegenerateSuggested = prevLangs != nil && c.Content != nil && !slices.Equal(prevLangs, v.Languages)
	writeJSON(w, status, v)
}

func (s *Server) getCampaign(w http.ResponseWriter, r *http.Request) {
	if id, ok := pathID(w, r); ok {
		s.respond(w, r.Context(), 200, id, nil)
	}
}

func (s *Server) listCampaigns(w http.ResponseWriter, r *http.Request) {
	cs, err := store.ListCampaigns(r.Context(), s.DB)
	if err != nil {
		internal(w, err)
		return
	}
	type item struct {
		ID        int64          `json:"id"`
		Name      string         `json:"name"`
		Brief     string         `json:"brief"`
		Status    string         `json:"status"`
		CreatedAt time.Time      `json:"created_at"`
		Totals    map[string]int `json:"totals"`
		Channels  []string       `json:"channels"`
	}
	totals, err := store.StatusTotals(r.Context(), s.DB)
	if err != nil {
		internal(w, err)
		return
	}
	out := make([]item, 0, len(cs))
	for _, c := range cs {
		out = append(out, item{c.ID, c.Name, c.Brief, c.Status, c.CreatedAt, totals[c.ID], c.Rule.Channels})
	}
	writeJSON(w, 200, out)
}

func (s *Server) putRule(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	var in struct {
		Rule    audience.Rule
		Version int
	}
	if !ok || !readJSON(w, r, &in) {
		return
	}
	if len(in.Rule.Unsupported) > 0 {
		fail(w, 422, "unsupported", "remove unsupported parts first", in.Rule.Unsupported)
		return
	}
	if errs := audience.Validate(in.Rule); len(errs) > 0 {
		fail(w, 422, "invalid_rule", "the rule is not valid", errs)
		return
	}
	old, err := store.GetCampaign(r.Context(), s.DB, id)
	if err != nil {
		internal(w, err)
		return
	}
	prevLangs, _, err := audience.Stats(r.Context(), s.DB, old.Rule)
	if err != nil {
		internal(w, err)
		return
	}
	if _, err := store.SetRule(r.Context(), s.DB, id, in.Version, in.Rule); errors.Is(err, store.ErrStale) {
		fail(w, 409, "conflict", "campaign changed or is already approved; reload", nil)
		return
	} else if err != nil {
		internal(w, err)
		return
	}
	s.respond(w, r.Context(), 200, id, prevLangs)
}

func (s *Server) putContent(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	var in struct {
		Content  content.Content
		ContentB *content.B `json:"content_b"` // omitted or null: send A only
		Version  int
	}
	if !ok || !readJSON(w, r, &in) {
		return
	}
	// Saved even when invalid so edits are never lost; approve re-validates and blocks.
	if _, err := store.SetContent(r.Context(), s.DB, id, in.Version, in.Content, in.ContentB); errors.Is(err, store.ErrStale) {
		fail(w, 409, "conflict", "campaign changed or is already approved; reload", nil)
		return
	} else if err != nil {
		internal(w, err)
		return
	}
	s.respond(w, r.Context(), 200, id, nil)
}

func (s *Server) approve(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	var in struct {
		Version int
		SendAt  *time.Time `json:"send_at"` // optional; absent means send now
	}
	if !ok || !readJSON(w, r, &in) {
		return
	}
	var sendAt time.Time
	if in.SendAt != nil {
		if in.SendAt.IsZero() { // Approve reads a zero time as "send now"; a client that sent one meant a date
			fail(w, 422, "bad_send_at", send.ErrBadSendAt.Error(), nil)
			return
		}
		sendAt = *in.SendAt
	}
	created, err := send.Approve(r.Context(), s.DB, id, in.Version, sendAt)
	switch {
	case err == nil:
		status := "approved"
		if !sendAt.IsZero() {
			status = "scheduled"
		}
		writeJSON(w, 202, map[string]any{"created": created, "status": status})
	case errors.Is(err, send.ErrBadSendAt):
		fail(w, 422, "bad_send_at", err.Error(), nil)
	case errors.Is(err, send.ErrConflict):
		fail(w, 409, "conflict", err.Error(), nil)
	case errors.Is(err, send.ErrEmptyAudience):
		fail(w, 422, "empty_audience", err.Error(), nil)
	case errors.Is(err, send.ErrInvalidContent):
		fail(w, 422, "invalid_content", err.Error(), nil)
	case errors.Is(err, send.ErrInvalidRule):
		fail(w, 422, "invalid_rule", err.Error(), nil)
	default:
		internal(w, err)
	}
}

func (s *Server) cancel(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	var in struct{ Version int }
	if !ok || !readJSON(w, r, &in) {
		return
	}
	_, err := send.Cancel(r.Context(), s.DB, id, in.Version)
	switch {
	case err == nil:
		s.respond(w, r.Context(), 200, id, nil)
	case errors.Is(err, send.ErrAlreadySending):
		fail(w, 409, "already_sending", err.Error(), nil)
	case errors.Is(err, send.ErrConflict):
		fail(w, 409, "conflict", "campaign is not scheduled or was changed; reload", nil)
	default:
		internal(w, err)
	}
}

// putName renames a draft.
func (s *Server) putName(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	var in struct {
		Name    string
		Version int
	}
	if !ok || !readJSON(w, r, &in) {
		return
	}
	if !validName(in.Name) {
		fail(w, 400, "bad_name", fmt.Sprintf("name must be 1-%d characters on one line", maxName), nil)
		return
	}
	if _, err := store.SetName(r.Context(), s.DB, id, in.Version, strings.TrimSpace(in.Name)); errors.Is(err, store.ErrStale) {
		fail(w, 409, "conflict", "campaign changed or is no longer a draft; reload", nil)
		return
	} else if err != nil {
		internal(w, err)
		return
	}
	s.respond(w, r.Context(), 200, id, nil)
}

// putBrief re-reads an edited brief into the same draft campaign.
func (s *Server) putBrief(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	var in struct {
		Brief   string
		Version int
	}
	if !ok || !readJSON(w, r, &in) {
		return
	}
	rule, name, ok := s.briefRule(w, r, &in.Brief)
	if !ok {
		return
	}
	if _, err := store.SetBrief(r.Context(), s.DB, id, in.Version, in.Brief, rule, name); errors.Is(err, store.ErrStale) {
		fail(w, 409, "conflict", "campaign changed or is no longer a draft; reload", nil)
		return
	} else if err != nil {
		internal(w, err)
		return
	}
	s.respond(w, r.Context(), 200, id, nil)
}

// deleteCampaigns deletes drafts and finished campaigns by id. Live ones (approved,
// scheduled, sending) come back in "kept"; the list shows at most 100, so that is the cap.
func (s *Server) deleteCampaigns(w http.ResponseWriter, r *http.Request) {
	var in struct{ IDs []int64 }
	if !readJSON(w, r, &in) {
		return
	}
	if len(in.IDs) == 0 || len(in.IDs) > 100 {
		fail(w, 400, "bad_request", "ids must list 1 to 100 campaigns", nil)
		return
	}
	deleted, err := store.DeleteCampaigns(r.Context(), s.DB, in.IDs)
	if err != nil {
		internal(w, err)
		return
	}
	kept := []int64{}
	for _, id := range in.IDs {
		if !slices.Contains(deleted, id) && !slices.Contains(kept, id) {
			kept = append(kept, id)
		}
	}
	writeJSON(w, 200, map[string][]int64{"deleted": append([]int64{}, deleted...), "kept": kept})
}
