package engine

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"nyxdorktools/internal/ratelimit"
)

type serperRequest struct {
	Q   string `json:"q"`
	Num int    `json:"num,omitempty"`
}

type serperResponse struct {
	Organic []struct {
		Link string `json:"link"`
	} `json:"organic"`
}

// Google queries Google search results via Serper.dev.
type Google struct {
	client      *http.Client
	rl          *ratelimit.RateLimiter
	apiKey      string
	endpointURL string
	maxRetries  int
}

// NewGoogle creates a Google (Serper.dev) search engine instance.
func NewGoogle(client *http.Client, rl *ratelimit.RateLimiter, apiKey, endpointURL string, maxRetries int) *Google {
	return &Google{
		client:      client,
		rl:          rl,
		apiKey:      apiKey,
		endpointURL: endpointURL,
		maxRetries:  maxRetries,
	}
}

func (g *Google) Name() string { return "Google" }

func (g *Google) Search(ctx context.Context, query, targetDomain string) ([]string, error) {
	// Best benchmarked format on Serper.dev free tier: 'site:<domain>/<path>' (100% raw domain & path accuracy)
	cleanQuery := strings.ReplaceAll(query, " inurl:", "/")
	cleanQuery = strings.ReplaceAll(cleanQuery, `"`, "")
	cleanQuery = strings.Join(strings.Fields(cleanQuery), " ")
	payload := serperRequest{Q: cleanQuery, Num: 10}
	jsonBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	var lastErr error
	for attempt := 0; attempt < g.maxRetries; attempt++ {
		if err := g.rl.Wait(ctx); err != nil {
			return nil, err
		}
		if err := sleepRetryBackoff(ctx, attempt); err != nil {
			return nil, err
		}

		req, err := http.NewRequestWithContext(ctx, "POST", g.endpointURL, bytes.NewBuffer(jsonBytes))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-API-KEY", g.apiKey)

		resp, err := g.client.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		bodyBytes, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			lastErr = err
			continue
		}

		if resp.StatusCode == http.StatusTooManyRequests {
			g.rl.Trigger(ratelimit.ParseRetryAfter(resp.Header.Get("Retry-After")))
			lastErr = fmt.Errorf("HTTP 429")
			continue
		}
		if resp.StatusCode >= 500 {
			lastErr = fmt.Errorf("HTTP %d", resp.StatusCode)
			continue
		}
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(bodyBytes))
		}

		var serperResp serperResponse
		if err := json.Unmarshal(bodyBytes, &serperResp); err != nil {
			return nil, err
		}

		var links []string
		domainLower := strings.ToLower(strings.TrimSpace(targetDomain))
		for _, r := range serperResp.Organic {
			if r.Link == "" || strings.Contains(r.Link, "google.com/goto") {
				continue
			}
			if domainLower != "" && !strings.Contains(strings.ToLower(r.Link), domainLower) {
				continue
			}
			links = append(links, r.Link)
		}
		return links, nil
	}

	return nil, fmt.Errorf("max retries exceeded (%v)", lastErr)
}
