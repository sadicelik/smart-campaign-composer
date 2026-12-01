package send

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/sadicelik/smart-campaign-composer/internal/store"
)

type Provider interface {
	Send(ctx context.Context, m store.Message) Outcome
}

type httpProvider struct {
	base   string
	client *http.Client
}

func NewHTTPProvider(baseURL string, timeout time.Duration) Provider {
	return &httpProvider{base: baseURL, client: &http.Client{Timeout: timeout}}
}

func (p *httpProvider) Send(ctx context.Context, m store.Message) Outcome {
	payload := map[string]any{"to": m.Recipient, "from": m.From, "body": m.Body,
		// Metadata, like real providers' tags; the mock uses it to simulate clicks per variant.
		"tags": map[string]string{"campaign": strconv.FormatInt(m.CampaignID, 10), "variant": m.Variant}}
	if m.Subject != nil {
		payload["subject"] = *m.Subject
	}
	b, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.base+"/"+m.Channel, bytes.NewReader(b))
	if err != nil {
		return Outcome{Err: err}
	}
	req.Header.Set("Content-Type", "application/json")
	// The message id is stable across retries, so a retry after a lost response is a no-op at the provider.
	req.Header.Set("Idempotency-Key", fmt.Sprintf("msg-%d", m.ID))
	resp, err := p.client.Do(req)
	if err != nil {
		return Outcome{Err: err}
	}
	defer resp.Body.Close()
	o := Outcome{Status: resp.StatusCode}
	if secs, err := strconv.Atoi(resp.Header.Get("Retry-After")); err == nil {
		o.RetryAfter = time.Duration(secs) * time.Second
	}
	var body struct{ ID string }
	json.NewDecoder(resp.Body).Decode(&body)
	o.ProviderID = body.ID
	return o
}
