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

type langSearchRequest struct {
	Query          string   `json:"query"`
	Count          int      `json:"count"`
	IncludeDomains []string `json:"includeDomains,omitempty"`
}

type langSearchResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    struct {
		WebPages struct {
			Value []struct {
				URL string `json:"url"`
			} `json:"value"`
		} `json:"webPages"`
	} `json:"data"`
}

// LangSearch queries the LangSearch AI Web Search API.
type LangSearch struct {
	client      *http.Client
	rl          *ratelimit.RateLimiter
	apiKey      string
	endpointURL string
	maxRetries  int
}

// NewLangSearch creates a LangSearch engine instance.
func NewLangSearch(client *http.Client, rl *ratelimit.RateLimiter, apiKey, endpointURL string, maxRetries int) *LangSearch {
	return &LangSearch{
		client:      client,
		rl:          rl,
		apiKey:      apiKey,
		endpointURL: endpointURL,
		maxRetries:  maxRetries,
	}
}

func (l *LangSearch) Name() string { return "LangSearch" }

func (l *LangSearch) Search(ctx context.Context, query, targetDomain string) ([]string, error) {
	lsQuery := query
	var includeDomains []string
	if targetDomain != "" {
		// Strip 'site:domain' and enforce it natively via LangSearch's includeDomains filter
		includeDomains = []string{targetDomain}
		if idx := strings.Index(strings.ToLower(lsQuery), "inurl:"); idx != -1 {
			lsQuery = strings.TrimSpace(lsQuery[idx:])
		}
	}
	payload := langSearchRequest{
		Query:          lsQuery,
		Count:          20,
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

		var lsResp langSearchResponse
		if err := json.Unmarshal(bodyBytes, &lsResp); err != nil {
			return nil, err
		}
		if lsResp.Code == http.StatusTooManyRequests {
			l.rl.Trigger(0)
			lastErr = fmt.Errorf("API 429")
			continue
		}
		if lsResp.Code != 0 && lsResp.Code != http.StatusOK {
			return nil, fmt.Errorf("API %d: %s", lsResp.Code, lsResp.Message)
		}

		var links []string
		for _, r := range lsResp.Data.WebPages.Value {
			if r.URL != "" {
				links = append(links, r.URL)
			}
		}
		return links, nil
	}

	return nil, fmt.Errorf("max retries exceeded (%v)", lastErr)
}
