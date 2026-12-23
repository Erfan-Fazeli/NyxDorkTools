package ratelimit

import (
	"context"
	"strconv"
	"strings"
	"sync"
	"time"
)

// RateLimiter coordinates per-engine request pacing and 429 cooldown pauses.
type RateLimiter struct {
	mu           sync.Mutex
	engine       string
	blockedUntil time.Time
	lastRequest  time.Time
	minInterval  time.Duration
	cooldown     time.Duration
	needsResume  bool
	onPause      func(engine string, d time.Duration)
	onResume     func(engine string)
}

// New creates a RateLimiter for the given engine name and default cooldown duration.
func New(engine string, defaultCooldown time.Duration, onPause func(string, time.Duration), onResume func(string)) *RateLimiter {
	return &RateLimiter{
		engine:   engine,
		cooldown: defaultCooldown,
		onPause:  onPause,
		onResume: onResume,
	}
}

// SetMinInterval configures minimum spacing between consecutive requests.
func (rl *RateLimiter) SetMinInterval(d time.Duration) {
	rl.mu.Lock()
	rl.minInterval = d
	rl.mu.Unlock()
}

// Wait blocks until any active cooldown and minimum request interval have elapsed.
func (rl *RateLimiter) Wait(ctx context.Context) error {
	for {
		rl.mu.Lock()
		until := rl.blockedUntil
		needsResume := rl.needsResume
		rl.mu.Unlock()

		remaining := time.Until(until)
		if remaining <= 0 {
			if needsResume {
				shouldNotify := false
				rl.mu.Lock()
				if rl.needsResume && time.Now().After(rl.blockedUntil) {
					rl.needsResume = false
					shouldNotify = true
				}
				cb := rl.onResume
				eng := rl.engine
				rl.mu.Unlock()
				if shouldNotify && cb != nil {
					cb(eng)
				}
			}
			// Enforce polite per-engine request spacing (e.g. Brave ~1 req/s)
			rl.mu.Lock()
			if rl.minInterval > 0 {
				wait := rl.minInterval - time.Since(rl.lastRequest)
				if wait > 0 {
					rl.mu.Unlock()
					select {
					case <-ctx.Done():
						return ctx.Err()
					case <-time.After(wait):
					}
					continue
				}
			}
			rl.lastRequest = time.Now()
			rl.mu.Unlock()
			return nil
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(remaining):
		}
	}
}

// Trigger initiates a cooldown pause if one is not already active.
func (rl *RateLimiter) Trigger(retryAfter time.Duration) {
	rl.mu.Lock()
	now := time.Now()
	if now.Before(rl.blockedUntil) {
		rl.mu.Unlock()
		return // Already paused by another worker
	}

	d := retryAfter
	if d <= 0 {
		d = rl.cooldown
	}
	rl.blockedUntil = now.Add(d)
	rl.needsResume = true
	cb := rl.onPause
	eng := rl.engine
	rl.mu.Unlock()

	if cb != nil {
		cb(eng, d)
	}
}

// Remaining returns the remaining cooldown time, or 0 if not paused.
func (rl *RateLimiter) Remaining() time.Duration {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	rem := time.Until(rl.blockedUntil)
	if rem < 0 {
		return 0
	}
	return rem
}

// ParseRetryAfter parses an integer Retry-After HTTP header into a duration.
func ParseRetryAfter(h string) time.Duration {
	if h == "" {
		return 0
	}
	if secs, err := strconv.Atoi(strings.TrimSpace(h)); err == nil && secs > 0 {
		return time.Duration(secs) * time.Second
	}
	return 0
}
