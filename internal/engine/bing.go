package engine

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"nyxdorktools/internal/dork"
	"nyxdorktools/internal/ratelimit"
)

// serpRequest is the payload sent to Bright Data.
type serpRequest struct {
	Zone         string `json:"zone"`
	SearchEngine string `json:"search_engine,omitempty"`
	Query        string `json:"query,omitempty"`
	URL          string `json:"url,omitempty"`
	Format       string `json:"format"`
	DataFormat   string `json:"data_format,omitempty"`
}

// serpResponse parses Bright Data JSON (supports both organic and parsed_bing_api schemas).
type serpResponse struct {
	StatusCode int             `json:"status_code,omitempty"`
	Body       json.RawMessage `json:"body,omitempty"`
	Organic    []struct {
		Link      string `json:"link"`
		Title     string `json:"title"`
		Sitelinks []struct {
			Link string `json:"link"`
		} `json:"sitelinks,omitempty"`
	} `json:"organic"`
	WebPages struct {
		Value []struct {
			URL string `json:"url"`
		} `json:"value"`
	} `json:"webPages"`
	Error string `json:"error,omitempty"`
}

// Bing queries Bing search results via Bright Data SERP API.
type Bing struct {
	client      *http.Client
	rl          *ratelimit.RateLimiter
	apiKey      string
	zone        string
	endpointURL string
	maxRetries  int
}

// NewBing creates a Bing (Bright Data) search engine instance.
func NewBing(client *http.Client, rl *ratelimit.RateLimiter, apiKey, zone, endpointURL string, maxRetries int) *Bing {
	return &Bing{
		client:      client,
		rl:          rl,
		apiKey:      apiKey,
		zone:        zone,
		endpointURL: endpointURL,
		maxRetries:  maxRetries,
	}
}

func (b *Bing) Name() string { return "Bing" }

func (b *Bing) Search(ctx context.Context, query, targetDomain string) ([]string, error) {
	// Bright Data Bing (serp_api4) breaks when 'site:' or 'inurl:' operators are included;
	// plain "<domain> <path>" with cc=US&setLang=en yields real domain & path matches.
	cleanQuery := strings.ReplaceAll(query, "site:", "")
	cleanQuery = strings.ReplaceAll(cleanQuery, "inurl:", "")
	cleanQuery = strings.ReplaceAll(cleanQuery, `"`, "")
	cleanQuery = strings.Join(strings.Fields(cleanQuery), " ")
	searchURL := fmt.Sprintf("https://www.bing.com/search?q=%s&cc=US&setLang=en", url.QueryEscape(cleanQuery))
	payload := serpRequest{
		Zone:   b.zone,
		URL:    searchURL,
		Format: "raw",
	}

	jsonBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	var lastErr error
	for attempt := 0; attempt < b.maxRetries; attempt++ {
		if err := b.rl.Wait(ctx); err != nil {
			return nil, err
		}
		if err := sleepRetryBackoff(ctx, attempt); err != nil {
			return nil, err
		}

		req, err := http.NewRequestWithContext(ctx, "POST", b.endpointURL, bytes.NewBuffer(jsonBytes))
		if err != nil {
			return nil, err
		}

		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+b.apiKey)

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

		if len(bytes.TrimSpace(bodyBytes)) == 0 {
			lastErr = fmt.Errorf("empty response body")
			continue
		}

		var sResp serpResponse
		if err := json.Unmarshal(bodyBytes, &sResp); err != nil {
			lastErr = err
			continue
		}

		if sResp.StatusCode == http.StatusTooManyRequests {
			b.rl.Trigger(0)
			lastErr = fmt.Errorf("SERP status 429")
			continue
		}
		if sResp.StatusCode >= 500 {
			lastErr = fmt.Errorf("SERP status %d", sResp.StatusCode)
			continue
		}
		if sResp.Error != "" {
			return nil, fmt.Errorf("API Error: %s", sResp.Error)
		}

		// If Bright Data wraps parsed JSON inside "body" (either as a JSON string or object)
		if len(sResp.Organic) == 0 && len(sResp.WebPages.Value) == 0 && len(sResp.Body) > 0 {
			var bodyStr string
			if err := json.Unmarshal(sResp.Body, &bodyStr); err == nil && bodyStr != "" {
				_ = json.Unmarshal([]byte(bodyStr), &sResp)
			} else {
				_ = json.Unmarshal(sResp.Body, &sResp)
			}
		}

		var allLinks []string
		for _, item := range sResp.Organic {
			if target := dork.ExtractTargetURL(item.Link); target != "" && dork.MatchesDomain(target, targetDomain) {
				allLinks = append(allLinks, target)
			}
			for _, sl := range item.Sitelinks {
				if target := dork.ExtractTargetURL(sl.Link); target != "" && dork.MatchesDomain(target, targetDomain) {
					allLinks = append(allLinks, target)
				}
			}
		}
		for _, wp := range sResp.WebPages.Value {
			if target := dork.ExtractTargetURL(wp.URL); target != "" && dork.MatchesDomain(target, targetDomain) {
				allLinks = append(allLinks, target)
			}
		}

		return allLinks, nil
	}

	return nil, lastErr
}
