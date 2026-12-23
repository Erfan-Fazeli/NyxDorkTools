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

type linkupRequest struct {
	Q              string   `json:"q"`
	Depth          string   `json:"depth"`
	OutputType     string   `json:"outputType"`
	IncludeDomains []string `json:"includeDomains,omitempty"`
}

type linkupResponse struct {
	Results []struct {
		URL string `json:"url"`
	} `json:"results"`
}

// Linkup queries the Linkup AI Search API.
type Linkup struct {
	client      *http.Client
	rl          *ratelimit.RateLimiter
	apiKey      string
	endpointURL string
	maxRetries  int
}

// NewLinkup creates a Linkup search engine instance.
func NewLinkup(client *http.Client, rl *ratelimit.RateLimiter, apiKey, endpointURL string, maxRetries int) *Linkup {
	return &Linkup{
		client:      client,
		rl:          rl,
		apiKey:      apiKey,
		endpointURL: endpointURL,
		maxRetries:  maxRetries,
	}
}

func (l *Linkup) Name() string { return "Linkup" }

func (l *Linkup) Search(ctx context.Context, query, targetDomain string) ([]string, error) {
	// Best benchmarked format: 'inurl:/<path>' + includeDomains (100% domain, 58% raw path accuracy)
	luQuery := query
	var includeDomains []string
	if targetDomain != "" {
		includeDomains = []string{targetDomain}
		if idx := strings.Index(strings.ToLower(luQuery), "inurl:"); idx != -1 {
			kw := strings.TrimSpace(luQuery[idx+len("inurl:"):])
			kw = strings.TrimLeft(kw, "/")
			luQuery = "inurl:/" + kw
		}
	}
	payload := linkupRequest{
		Q:              luQuery,
		Depth:          "standard",
		OutputType:     "searchResults",
		IncludeDomains: includeDomains,
	}
	jsonBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	var lastErr error
	for attempt := 0; attempt < l.maxRetries; attempt++ {
		if err := l.rl.Wait(ctx); err != nil {
			return nil, err
		}
		if err := sleepRetryBackoff(ctx, attempt); err != nil {
			return nil, err
		}

		req, err := http.NewRequestWithContext(ctx, "POST", l.endpointURL, bytes.NewBuffer(jsonBytes))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+l.apiKey)

		resp, err := l.client.Do(req)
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
			l.rl.Trigger(ratelimit.ParseRetryAfter(resp.Header.Get("Retry-After")))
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

		var luResp linkupResponse
		if err := json.Unmarshal(bodyBytes, &luResp); err != nil {
			return nil, err
		}

		var links []string
		for _, r := range luResp.Results {
			if r.URL != "" {
				links = append(links, r.URL)
			}
		}
		return links, nil
	}

	return nil, fmt.Errorf("max retries exceeded (%v)", lastErr)
}
