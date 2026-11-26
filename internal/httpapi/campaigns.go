package httpapi

import (
	"context"
	"errors"
	"fmt"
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
		v.Errors = append(v.Errors, content.ValidateChannels(c.Content, v.Languages, c.Rule.Channels, v.Longest, hasLink(c.Brief))...)
	}
	return v, nil
}

func hasLink(brief string) bool {
	return strings.Contains(brief, "http://") || strings.Contains(brief, "https://")
}

func (s *Server) createCampaign(w http.ResponseWriter, r *http.Request) {
	var in struct{ Brief string }
	if !readJSON(w, r, &in) {
		return
	}
	in.Brief = strings.TrimSpace(in.Brief)
	if in.Brief == "" || utf8.RuneCountInString(in.Brief) > maxBrief {
		fail(w, 400, "bad_brief", fmt.Sprintf("brief must be 1-%d characters", maxBrief), nil)
		return
	}
	rule, err := s.Gen.Rule(r.Context(), in.Brief)
	if s.llmFailed(w, "rule", err) {
		return
	}
	id, _, err := store.CreateCampaign(r.Context(), s.DB, in.Brief, rule)
	if err != nil {
		internal(w, err)
		return
	}
	s.respond(w, r.Context(), 201, id, nil)
}

// llmFailed maps generator errors to HTTP answers and counts outcomes.
func (s *Server) llmFailed(w http.ResponseWriter, kind string, err error) bool {
	var ue *compose.UnsupportedError
	var ve *compose.ValidationError
	outcome := "ok"
	switch {
	case err == nil:
	case errors.As(err, &ue):
		outcome = "unsupported"
		fail(w, 422, "unsupported", "Bu kısmı anlayamadım: "+strings.Join(ue.Parts, "; "), ue.Parts)
	case errors.As(err, &ve):
		outcome = "invalid"
		s.count("llm_validation_failures_total", fmt.Sprintf("kind=%q", kind))
		fail(w, 422, "invalid_"+kind, "the model's answer did not pass validation", ve.Errors)
	case errors.Is(err, llm.ErrRefused):
		outcome = "refused"
		fail(w, 502, "llm_refused", "the model declined this brief", nil)
	default:
		outcome = "error"
		fail(w, 502, "llm_error", "the model could not be reached; try again", nil)
	}
	s.count("llm_requests_total", fmt.Sprintf("kind=%q,outcome=%q", kind, outcome))
	return err != nil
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
		Brief     string         `json:"brief"`
		Status    string         `json:"status"`
		CreatedAt time.Time      `json:"created_at"`
		Totals    map[string]int `json:"totals"`
	}
	totals, err := store.StatusTotals(r.Context(), s.DB)
	if err != nil {
		internal(w, err)
		return
	}
	out := make([]item, 0, len(cs))
	for _, c := range cs {
		out = append(out, item{c.ID, c.Brief, c.Status, c.CreatedAt, totals[c.ID]})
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
		Content content.Content
		Version int
	}
	if !ok || !readJSON(w, r, &in) {
		return
	}
	// Saved even when invalid so edits are never lost; approve re-validates and blocks.
	if _, err := store.SetContent(r.Context(), s.DB, id, in.Version, in.Content); errors.Is(err, store.ErrStale) {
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
	var in struct{ Version int }
	if !ok || !readJSON(w, r, &in) {
		return
	}
	created, err := send.Approve(r.Context(), s.DB, id, in.Version)
	switch {
	case err == nil:
		writeJSON(w, 202, map[string]int{"created": created})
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
