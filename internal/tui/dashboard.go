package tui

import (
	"fmt"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"nyxdorktools/internal/engine"
	"nyxdorktools/internal/ratelimit"
)

const maxLogBuffer = 200

// LogEntry represents a single event displayed in the live TUI right-hand table.
type LogEntry struct {
	Kind   string // "hit", "err", "warn"
	Engine string
	Dork   string
	Hits   int
	Detail string
}

// EngineView exposes a single engine's live stats and rate limiter to the TUI.
type EngineView struct {
	Name    string
	Stats   *engine.Stats
	Limiter *ratelimit.RateLimiter
}

// Counters holds global atomic scan counters shared between scanner and TUI.
type Counters struct {
	ProcessedQueries     uint64
	HitQueries           uint64
	TotalDiscoveredLinks uint64
	FailedQueries        uint64
	ActiveWorkers        int64
}

// Dashboard manages the split-screen live terminal UI and final summary rendering.
type Dashboard struct {
	mu              sync.Mutex
	logs            []LogEntry
	startTime       time.Time
	termW           int
	termH           int
	lastResizeCheck time.Time
	tuiExited       bool
	done            chan struct{}

	hitsFile     string
	totalQueries uint64
	counters     *Counters
	engines      []EngineView
}

// NewDashboard constructs a new live TUI dashboard.
func NewDashboard(hitsFile string, totalQueries uint64, counters *Counters) *Dashboard {
	w, h := GetTermSize()
	return &Dashboard{
		startTime:       time.Now(),
		termW:           w,
		termH:           h,
		lastResizeCheck: time.Now(),
		hitsFile:        hitsFile,
		totalQueries:    totalQueries,
		counters:        counters,
	}
}

// SetEngines registers the enabled engines to display in the left panel and summary table.
func (d *Dashboard) SetEngines(engines []EngineView) {
	d.mu.Lock()
	d.engines = engines
	d.mu.Unlock()
}

// AddLog appends a log entry to the rolling live event buffer.
func (d *Dashboard) AddLog(entry LogEntry) {
	d.mu.Lock()
	d.logs = append(d.logs, entry)
	if len(d.logs) > maxLogBuffer {
		d.logs = d.logs[len(d.logs)-maxLogBuffer:]
	}
	d.mu.Unlock()
}

// Start enters the alternate screen buffer and begins periodic TUI refreshes.
func (d *Dashboard) Start() {
	d.mu.Lock()
	d.startTime = time.Now()
	d.tuiExited = false
	d.done = make(chan struct{})
	done := d.done
	d.mu.Unlock()

	_, _ = os.Stdout.WriteString("\033[?1049h\033[?25l\033[2J")

	go func() {
		ticker := time.NewTicker(150 * time.Millisecond)
		defer ticker.Stop()

		for {
			select {
			case <-done:
				return
			case <-ticker.C:
				d.mu.Lock()
				d.renderLocked()
				d.mu.Unlock()
			}
		}
	}()
}

// Stop halts TUI refreshes and restores the normal terminal screen and cursor.
func (d *Dashboard) Stop() {
	d.mu.Lock()
	if d.done != nil {
		select {
		case <-d.done:
		default:
			close(d.done)
		}
	}
	if !d.tuiExited {
		d.tuiExited = true
		_, _ = os.Stdout.WriteString("\033[?25h\033[?1049l")
	}
	d.mu.Unlock()
}

func (d *Dashboard) renderLocked() {
	if time.Since(d.lastResizeCheck) > time.Second {
		d.termW, d.termH = GetTermSize()
		d.lastResizeCheck = time.Now()
	}

	W, H := d.termW, d.termH
	if W < 80 {
		W = 80
	}
	if H < 18 {
		H = 18
	}

	// Left pane: 1/3 width (clamped); Right pane: ~2/3 width
	leftW := W / 3
	if leftW < 40 {
		leftW = 40
	}
	if leftW > 46 {
		leftW = 46
	}
	rightW := W - leftW - 3 // 3 chars for " │ "
	if rightW < 40 {
		rightW = 40
	}

	curr := atomic.LoadUint64(&d.counters.ProcessedQueries)
	hQueries := atomic.LoadUint64(&d.counters.HitQueries)
	totalHits := atomic.LoadUint64(&d.counters.TotalDiscoveredLinks)
	errCount := atomic.LoadUint64(&d.counters.FailedQueries)
	workersCount := atomic.LoadInt64(&d.counters.ActiveWorkers)
	elapsed := time.Since(d.startTime).Seconds()
	if elapsed <= 0 {
		elapsed = 0.001
	}

	rate := float64(curr) / elapsed
	percent := 0.0
	if d.totalQueries > 0 {
		percent = (float64(curr) / float64(d.totalQueries)) * 100
	}
	if percent > 100 {
		percent = 100
	}
	eta := -1.0
	if rate > 0 && curr < d.totalQueries {
		eta = float64(d.totalQueries-curr) / rate
	}
	hitQueryPct := 0.0
	avgHitsPerQ := 0.0
	if curr > 0 {
		hitQueryPct = (float64(hQueries) / float64(curr)) * 100
		avgHitsPerQ = float64(totalHits) / float64(curr)
	}

	// Build Left Pane lines (compact top stats so all 5 engines fit with full labels)
	barW := leftW - 18
	if barW < 8 {
		barW = 8
	}
	filled := int((percent / 100) * float64(barW))
	if filled > barW {
		filled = barW
	}
	bar := ColorPink + strings.Repeat("█", filled) + ColorGray + strings.Repeat("░", barW-filled) + ColorReset
	errColor := ColorGreen
	if errCount > 0 {
		errColor = ColorRed
	}

	leftLines := []string{
		fmt.Sprintf("📌 Queries:%s%d%s/%d  🎯 HITS:%s%d%s", ColorBlue, curr, ColorReset, d.totalQueries, ColorGreen, totalHits, ColorReset),
		fmt.Sprintf("📈 Rate:%s%.1f%%%s (%.1f/q) 🚨 Err:%s%d%s", ColorGreen, hitQueryPct, ColorReset, avgHitsPerQ, errColor, errCount, ColorReset),
		fmt.Sprintf("🤖 Workers:%s%d%s  🔥 %s%.1fq/s%s  🕐 %s", ColorCyan, workersCount, ColorReset, ColorYellow, rate, ColorReset, FormatDurationShort(elapsed)),
		fmt.Sprintf("⏳ ETA:%s  💾 %s%s%s", FormatDurationShort(eta), ColorGray, d.hitsFile, ColorReset),
		ColorGray + strings.Repeat("─", leftW) + ColorReset,
		fmt.Sprintf("%s%s%s %s│%s %s%7s%s %s│%s %s%6s%s %s│%s %s%4s%s",
			ColorCyan, PadRightVisible("🔌 ENGINE", 13), ColorReset, ColorGray, ColorReset,
			ColorCyan, "QUERIES", ColorReset, ColorGray, ColorReset,
			ColorCyan, "HITS", ColorReset, ColorGray, ColorReset,
			ColorCyan, "ERR", ColorReset),
		ColorGray + "──────────────┼─────────┼────────┼─────" + ColorReset,
	}

	for _, ev := range d.engines {
		engC, engI := EngineStyle(ev.Name)
		q := atomic.LoadUint64(&ev.Stats.Processed)
		h := atomic.LoadUint64(&ev.Stats.Links)
		e := atomic.LoadUint64(&ev.Stats.Errors)
		label := engC + engI + " " + ev.Name + ColorReset
		eCell := fmt.Sprintf("%s%4d%s", ColorGreen, e, ColorReset)
		if e > 0 {
			eCell = fmt.Sprintf("%s%4d%s", ColorRed, e, ColorReset)
		}
		if ev.Limiter != nil {
			if rem := ev.Limiter.Remaining(); rem > 0 {
				eCell = fmt.Sprintf("%s429%s ", ColorYellow, ColorReset)
			}
		}
		leftLines = append(leftLines,
			fmt.Sprintf("%s %s│%s %s%7d%s %s│%s %s%6d%s %s│%s %s",
				PadRightVisible(label, 13), ColorGray, ColorReset,
				ColorBlue, q, ColorReset, ColorGray, ColorReset,
				ColorGreen, h, ColorReset, ColorGray, ColorReset,
				eCell),
		)
	}

	leftLines = append(leftLines,
		ColorGray+strings.Repeat("─", leftW)+ColorReset,
		fmt.Sprintf("📊 [%s] %s%5.1f%%%s", bar, ColorPink, percent, ColorReset),
	)

	// Build Right Pane (4-column table: ENGINE | TARGET/PATH | HITS | URL / DEBUG)
	engColW := 13
	hitsColW := 7
	dorkColW := (rightW - engColW - hitsColW - 9) * 34 / 100
	if dorkColW < 18 {
		dorkColW = 18
	}
	if dorkColW > 28 {
		dorkColW = 28
	}
	urlColW := rightW - engColW - dorkColW - hitsColW - 9 // three " │ " separators
	if urlColW < 15 {
		urlColW = 15
	}

	rightHeader := fmt.Sprintf("%s%s%s %s│%s %s%s%s %s│%s %s%s%s %s│%s %s%s%s",
		ColorCyan, PadRightVisible("🔌 ENGINE", engColW), ColorReset,
		ColorGray, ColorReset,
		ColorCyan, PadRightVisible("🎯 TARGET / PATH", dorkColW), ColorReset,
		ColorGray, ColorReset,
		ColorCyan, PadRightVisible("🏆 HITS", hitsColW), ColorReset,
		ColorGray, ColorReset,
		ColorCyan, PadRightVisible("💎 URL / DEBUG", urlColW), ColorReset,
	)
	rightSep := strings.Repeat("─", engColW) + "─┼─" + strings.Repeat("─", dorkColW) + "─┼─" + strings.Repeat("─", hitsColW) + "─┼─" + strings.Repeat("─", urlColW)

	bodyRows := H - 3 // 1 top bar + 1 top divider + 1 bottom margin
	if bodyRows < 10 {
		bodyRows = 10
	}
	maxLogRows := bodyRows - 2 // minus rightHeader and rightSep
	if maxLogRows < 1 {
		maxLogRows = 1
	}

	rightLines := []string{rightHeader, ColorGray + rightSep + ColorReset}
	startIdx := 0
	if len(d.logs) > maxLogRows {
		startIdx = len(d.logs) - maxLogRows
	}
	for _, entry := range d.logs[startIdx:] {
		engC, engI := EngineStyle(entry.Engine)
		col1 := engC + engI + " " + entry.Engine + ColorReset
		col2 := entry.Dork
		var colHits, colURL string
		switch entry.Kind {
		case "hit":
			colHits = fmt.Sprintf("%s%5d%s", ColorGreen, entry.Hits, ColorReset)
			colURL = entry.Detail
		case "err":
			colHits = fmt.Sprintf("%s  ERR%s", ColorRed, ColorReset)
			colURL = fmt.Sprintf("🚨 %s%s%s", ColorRed, entry.Detail, ColorReset)
		default:
			colHits = fmt.Sprintf("%s  429%s", ColorYellow, ColorReset)
			colURL = fmt.Sprintf("🚦 %s%s%s", ColorYellow, entry.Detail, ColorReset)
		}
		row := fmt.Sprintf("%s %s│%s %s %s│%s %s %s│%s %s",
			PadRightVisible(col1, engColW),
			ColorGray, ColorReset,
			PadRightVisible(col2, dorkColW),
			ColorGray, ColorReset,
			PadRightVisible(colHits, hitsColW),
			ColorGray, ColorReset,
			PadRightVisible(colURL, urlColW),
		)
		rightLines = append(rightLines, row)
	}

	// Compose entire frame into a single buffer (zero flicker)
	var frame strings.Builder
	frame.WriteString("\033[H")
	title := fmt.Sprintf(" 🛸 %sNyx Dork Tool%s %sV0.0.6%s %s│%s 📡 %sLive Multi-Engine Scanner%s %s│%s 💾 %s%s%s %s│%s 🛑 Ctrl+C",
		ColorRoyalBlue, ColorReset, ColorOrangeB, ColorReset,
		ColorGray, ColorReset, ColorCyan, ColorReset,
		ColorGray, ColorReset, ColorYellow, d.hitsFile, ColorReset,
		ColorGray, ColorReset)
	frame.WriteString(PadRightVisible(title, W) + "\033[K\n")
	frame.WriteString(ColorCyan + strings.Repeat("═", leftW) + "═╤═" + strings.Repeat("═", rightW) + ColorReset + "\033[K\n")

	for i := 0; i < bodyRows; i++ {
		lStr := ""
		if i < len(leftLines) {
			lStr = leftLines[i]
		}
		rStr := ""
		if i < len(rightLines) {
			rStr = rightLines[i]
		}
		frame.WriteString(PadRightVisible(lStr, leftW))
		frame.WriteString(ColorCyan + " │ " + ColorReset)
		frame.WriteString(PadRightVisible(rStr, rightW))
		frame.WriteString("\033[K")
		if i < bodyRows-1 {
			frame.WriteByte('\n')
		}
	}

	_, _ = os.Stdout.WriteString(frame.String())
}
