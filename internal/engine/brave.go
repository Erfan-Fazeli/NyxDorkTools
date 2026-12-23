package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"

	"nyxdorktools/internal/ratelimit"
)

type braveSearchResponse struct {
	Web struct {
		Results []struct {
			URL string `json:"url"`
		} `json:"results"`
	} `json:"web"`
}

// Brave queries the Brave Web Search API.
type Brave struct {
	client      *http.Client
	rl          *ratelimit.RateLimiter
	apiKey      string
	endpointURL string
	maxRetries  int
}

// NewBrave creates a Brave search engine instance.
func NewBrave(client *http.Client, rl *ratelimit.RateLimiter, apiKey, endpointURL string, maxRetries int) *Brave {
	return &Brave{
		client:      client,
		rl:          rl,
		apiKey:      apiKey,
		endpointURL: endpointURL,
		maxRetries:  maxRetries,
	}
}

func (b *Brave) Name() string { return "Brave" }

func (b *Brave) Search(ctx context.Context, query, targetDomain string) ([]string, error) {
	reqURL := fmt.Sprintf("%s?q=%s&count=20", b.endpointURL, url.QueryEscape(query))

	var lastErr error
	for attempt := 0; attempt < b.maxRetries; attempt++ {
		if err := b.rl.Wait(ctx); err != nil {
			return nil, err
		}
		if err := sleepRetryBackoff(ctx, attempt); err != nil {
			return nil, err
		}

		req, err := http.NewRequestWithContext(ctx, "GET", reqURL, nil)
		if err != nil {
			return nil, err
		}

		req.Header.Set("Accept", "application/json")
		req.Header.Set("X-Subscription-Token", b.apiKey)

		resp, err := b.client.Do(req)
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
			b.rl.Trigger(ratelimit.ParseRetryAfter(resp.Header.Get("Retry-After")))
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

		var braveResp braveSearchResponse
		if err := json.Unmarshal(bodyBytes, &braveResp); err != nil {
			return nil, err
		}

		var links []string
		for _, r := range braveResp.Web.Results {
			if r.URL != "" {
				links = append(links, r.URL)
			}
		}
		return links, nil
	}

	return nil, fmt.Errorf("max retries exceeded (%v)", lastErr)
}
