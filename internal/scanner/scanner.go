package scanner

import (
	"bufio"
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"nyxdorktools/internal/config"
	"nyxdorktools/internal/dork"
	"nyxdorktools/internal/engine"
	"nyxdorktools/internal/ratelimit"
	"nyxdorktools/internal/tui"
)

type engineRunner struct {
	engine  engine.Engine
	workers int
	stats   *engine.Stats
	limiter *ratelimit.RateLimiter
	tasks   chan dork.Task
}

// Run executes the multi-engine dork scan with live TUI and summary output.
func Run(ctx context.Context, cfg *config.Config, dorks []dork.Task) error {
	_ = os.MkdirAll("hits", 0755)
	hitsFile := filepath.Join("hits", fmt.Sprintf("%s.txt", time.Now().Format("0102_150405")))
	resFile, err := os.OpenFile(hitsFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return fmt.Errorf("cannot open results file: %w", err)
	}
	defer resFile.Close()

	resWriter := bufio.NewWriter(resFile)
	defer resWriter.Flush()

	var counters tui.Counters
	var dash *tui.Dashboard

	onPause := func(eng string, d time.Duration) {
		if dash != nil {
			dash.AddLog(tui.LogEntry{
				Kind:   "warn",
				Engine: eng,
				Dork:   "RATE LIMIT (429)",
				Detail: fmt.Sprintf("Pausing for %v...", d.Round(time.Millisecond)),
			})
		}
	}
	onResume := func(eng string) {
		if dash != nil {
			dash.AddLog(tui.LogEntry{
				Kind:   "warn",
				Engine: eng,
				Dork:   "RATE LIMIT LIFTED",
				Detail: "Resuming workers...",
			})
		}
	}

	runners := initEngines(cfg, len(dorks), onPause, onResume)
	if len(runners) == 0 {
		return fmt.Errorf("no search engine API keys configured in .env")
	}

	totalQueries := uint64(len(dorks)) * uint64(len(runners))
	dash = tui.NewDashboard(hitsFile, totalQueries, &counters)

	views := make([]tui.EngineView, 0, len(runners))
	for _, r := range runners {
		views = append(views, tui.EngineView{
			Name:    r.engine.Name(),
			Stats:   r.stats,
			Limiter: r.limiter,
		})
	}
	dash.SetEngines(views)

	// Populate per-engine work queues
	for _, task := range dorks {
		for _, r := range runners {
			r.tasks <- task
		}
	}
	for _, r := range runners {
		close(r.tasks)
	}

	var wg sync.WaitGroup
	var fileMu sync.Mutex
	seenHits := make(map[string]struct{})

	dash.Start()
	defer dash.Stop()

	runWorker := func(r *engineRunner) {
		defer wg.Done()
		for task := range r.tasks {
			if ctx.Err() != nil {
				return
			}

			atomic.AddInt64(&counters.ActiveWorkers, 1)
			links, err := r.engine.Search(ctx, task.Query, task.Domain)
			atomic.AddInt64(&counters.ActiveWorkers, -1)

			if ctx.Err() != nil {
				return
			}

			if err != nil {
				atomic.AddUint64(&counters.FailedQueries, 1)
				atomic.AddUint64(&r.stats.Errors, 1)
			} else if len(links) > 0 {
				filtered := dork.FilterLinks(links, task)

				var newLinks []string
				fileMu.Lock()
				for _, l := range filtered {
					if _, exists := seenHits[l]; exists {
						continue
					}
					seenHits[l] = struct{}{}
					newLinks = append(newLinks, l)
					_, _ = resWriter.WriteString(l + "\n")
				}
				if len(newLinks) > 0 {
					_ = resWriter.Flush()
					_ = resFile.Sync()
				}
				fileMu.Unlock()

				links = newLinks
				if len(links) > 0 {
					atomic.AddUint64(&counters.HitQueries, 1)
					atomic.AddUint64(&counters.TotalDiscoveredLinks, uint64(len(links)))
					atomic.AddUint64(&r.stats.Links, uint64(len(links)))
				}
			}

			atomic.AddUint64(&counters.ProcessedQueries, 1)
			atomic.AddUint64(&r.stats.Processed, 1)

			shortDork := dork.ShortLabel(task)

			// Only log HITS (>0) and Errors to the right-hand table (hide 0 HIT)
			if err != nil {
				dash.AddLog(tui.LogEntry{
					Kind:   "err",
					Engine: r.engine.Name(),
					Dork:   shortDork,
					Detail: err.Error(),
				})
			} else if len(links) > 0 {
				cleanURL := strings.TrimPrefix(strings.TrimPrefix(links[0], "https://"), "http://")
				dash.AddLog(tui.LogEntry{
					Kind:   "hit",
					Engine: r.engine.Name(),
					Dork:   shortDork,
					Hits:   len(links),
					Detail: cleanURL,
				})
			}
		}
	}

	for _, r := range runners {
		for i := 0; i < r.workers; i++ {
			wg.Add(1)
			go runWorker(r)
		}
	}

	wg.Wait()
	dash.Stop()
	dash.PrintSummary()

	return nil
}

func initEngines(
	cfg *config.Config,
	queueSize int,
	onPause func(string, time.Duration),
	onResume func(string),
) []*engineRunner {
	transport := &http.Transport{
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 100,
		IdleConnTimeout:     90 * time.Second,
	}
	client := &http.Client{
		Timeout:   time.Duration(cfg.HTTPTimeoutSec) * time.Second,
		Transport: transport,
	}
	bingClient := &http.Client{
		Timeout:   45 * time.Second,
		Transport: transport,
	}

	var runners []*engineRunner

	if cfg.SerperAPIKey != "" {
		rl := ratelimit.New("Google", 2*time.Second, onPause, onResume)
		if cfg.GoogleMinIntervalMs > 0 {
			rl.SetMinInterval(time.Duration(cfg.GoogleMinIntervalMs) * time.Millisecond)
		}
		runners = append(runners, &engineRunner{
			engine:  engine.NewGoogle(client, rl, cfg.SerperAPIKey, cfg.SerperEndpointURL, cfg.MaxRetries),
			workers: cfg.GoogleWorkers,
			stats:   &engine.Stats{Name: "Google"},
			limiter: rl,
			tasks:   make(chan dork.Task, queueSize),
		})
	} else {
		fmt.Printf("%s[WARN]%s SERPER_API_KEY not set; Google (Serper.dev) disabled.\n", tui.ColorYellow, tui.ColorReset)
	}

	if cfg.BrightDataAPIKey != "" {
		rl := ratelimit.New("Bing", 2*time.Second, onPause, onResume)
		runners = append(runners, &engineRunner{
			engine:  engine.NewBing(bingClient, rl, cfg.BrightDataAPIKey, cfg.BrightDataZone, cfg.BrightDataEndpointURL, cfg.MaxRetries),
			workers: cfg.BingWorkers,
			stats:   &engine.Stats{Name: "Bing"},
			limiter: rl,
			tasks:   make(chan dork.Task, queueSize),
		})
	} else {
		fmt.Printf("%s[WARN]%s BRIGHTDATA_API_KEY not set; Bing (Bright Data) disabled.\n", tui.ColorYellow, tui.ColorReset)
	}

	if cfg.BraveAPIKey != "" {
		rl := ratelimit.New("Brave", 4*time.Second, onPause, onResume)
		if cfg.BraveMinIntervalMs > 0 {
			rl.SetMinInterval(time.Duration(cfg.BraveMinIntervalMs) * time.Millisecond)
		}
		runners = append(runners, &engineRunner{
			engine:  engine.NewBrave(client, rl, cfg.BraveAPIKey, cfg.BraveEndpointURL, cfg.MaxRetries),
			workers: cfg.BraveWorkers,
			stats:   &engine.Stats{Name: "Brave"},
			limiter: rl,
			tasks:   make(chan dork.Task, queueSize),
		})
	} else {
		fmt.Printf("%s[WARN]%s BRAVE_API_KEY not set; Brave disabled.\n", tui.ColorYellow, tui.ColorReset)
	}

	if cfg.LinkupAPIKey != "" {
		rl := ratelimit.New("Linkup", 2*time.Second, onPause, onResume)
		if cfg.LinkupMinIntervalMs > 0 {
			rl.SetMinInterval(time.Duration(cfg.LinkupMinIntervalMs) * time.Millisecond)
		}
		runners = append(runners, &engineRunner{
			engine:  engine.NewLinkup(client, rl, cfg.LinkupAPIKey, cfg.LinkupEndpointURL, cfg.MaxRetries),
			workers: cfg.LinkupWorkers,
			stats:   &engine.Stats{Name: "Linkup"},
			limiter: rl,
			tasks:   make(chan dork.Task, queueSize),
		})
	} else {
		fmt.Printf("%s[WARN]%s LINKUP_API_KEY not set; Linkup disabled.\n", tui.ColorYellow, tui.ColorReset)
	}

	if cfg.LangSearchAPIKey != "" {
		rl := ratelimit.New("LangSearch", 2*time.Second, onPause, onResume)
		if cfg.LangSearchMinIntervalMs > 0 {
			rl.SetMinInterval(time.Duration(cfg.LangSearchMinIntervalMs) * time.Millisecond)
		}
		runners = append(runners, &engineRunner{
			engine:  engine.NewLangSearch(client, rl, cfg.LangSearchAPIKey, cfg.LangSearchEndpointURL, cfg.MaxRetries),
			workers: cfg.LangSearchWorkers,
			stats:   &engine.Stats{Name: "LangSearch"},
			limiter: rl,
			tasks:   make(chan dork.Task, queueSize),
		})
	} else {
		fmt.Printf("%s[WARN]%s LANGSEARCH_API_KEY not set; LangSearch disabled.\n", tui.ColorYellow, tui.ColorReset)
	}

	return runners
}
