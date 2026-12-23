package engine

import (
	"context"
	"time"
)

// Engine defines a search provider capable of executing dork queries.
type Engine interface {
	Name() string
	Search(ctx context.Context, query, targetDomain string) ([]string, error)
}

// Stats tracks per-engine atomic counters.
type Stats struct {
	Name      string
	Processed uint64
	Links     uint64
	Errors    uint64
}

// sleepRetryBackoff waits with exponential backoff (500ms * 2^(attempt-1)) for retry attempts > 0.
func sleepRetryBackoff(ctx context.Context, attempt int) error {
	if attempt <= 0 {
		return nil
	}
	backoff := time.Duration(500*(1<<(attempt-1))) * time.Millisecond
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(backoff):
		return nil
	}
}
