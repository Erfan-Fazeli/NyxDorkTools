package tui

import (
	"fmt"
	"strings"
	"sync/atomic"
	"time"
)

// PrintSummary renders the final boxed run summary and comparative engine table.
func (d *Dashboard) PrintSummary() {
	duration := time.Since(d.startTime)
	processed := atomic.LoadUint64(&d.counters.ProcessedQueries)
	totalHits := atomic.LoadUint64(&d.counters.TotalDiscoveredLinks)
	totalErrs := atomic.LoadUint64(&d.counters.FailedQueries)
	elapsedSec := duration.Seconds()
	if elapsedSec <= 0 {
		elapsedSec = 0.001
	}
	avgRate := float64(processed) / elapsedSec
	pct := 0.0
	if d.totalQueries > 0 {
		pct = (float64(processed) / float64(d.totalQueries)) * 100
		if pct > 100 {
			pct = 100
		}
	}
	avgHitsQ := 0.0
	if processed > 0 {
		avgHitsQ = float64(totalHits) / float64(processed)
	}

	const boxW = 76
	fullBarW := boxW - 23
	filledSum := int((pct / 100) * float64(fullBarW))
	if filledSum > fullBarW {
		filledSum = fullBarW
	}
	sumBar := ColorPink + strings.Repeat("█", filledSum) + ColorGray + strings.Repeat("░", fullBarW-filledSum) + ColorReset
	errCol := ColorGreen
	if totalErrs > 0 {
		errCol = ColorRed
	}

	rowBox := func(content string) {
		fmt.Printf("%s║%s %s %s║%s\n", ColorCyan, ColorReset, PadRightVisible(content, boxW-2), ColorCyan, ColorReset)
	}
	hitQ := atomic.LoadUint64(&d.counters.HitQueries)
	hitPct := 0.0
	if processed > 0 {
		hitPct = (float64(hitQ) / float64(processed)) * 100
	}

	s1, s2, s3 := 32, 22, 14 // 32 + 3 + 22 + 3 + 14 = 74 (= boxW - 2)
	row3Col := func(a, b, c string) {
		line := PadRightVisible(a, s1) + ColorGray + " │ " + ColorReset +
			PadRightVisible(b, s2) + ColorGray + " │ " + ColorReset +
			PadRightVisible(c, s3)
		rowBox(line)
	}

	fmt.Println()
	fmt.Printf("%s╔%s╗%s\n", ColorCyan, strings.Repeat("═", boxW), ColorReset)
	artLines := []string{
		`    _   _               ____             _        _____           _`,
		`   | \ | |_   ___  __  |  _ \  ___  _ __| | __   |_   _|__   ___ | |`,
		`   |  \| | | | \ \/ /  | | | |/ _ \| '__| |/ /     | |/ _ \ / _ \| |`,
		`   | |\  | |_| |>  <   | |_| | (_) | |  |   <      | | (_) | (_) | |`,
		`   |_| \_|\__, /_/\_\  |____/ \___/|_|  |_|\_\     |_|\___/ \___/|_|`,
		`          |___/`,
	}
	for _, al := range artLines {
		rowBox(ColorRoyalBlue + al + ColorReset)
	}
	rowBox(fmt.Sprintf("     %s◆ High-Speed & Multi-Engine All-In-One Automated Dork Scanner ◆%s", ColorOrangeB, ColorReset))
	fmt.Printf("%s╠%s╣%s\n", ColorCyan, strings.Repeat("═", boxW), ColorReset)
	rowBox(fmt.Sprintf("🏁 %sNyx Dork Tool%s %sV0.0.6%s  %s│%s  📋 %sRun Summary & Engine Comparison%s", ColorRoyalBlue, ColorReset, ColorOrangeB, ColorReset, ColorGray, ColorReset, ColorCyan, ColorReset))
	fmt.Printf("%s╠%s╣%s\n", ColorCyan, strings.Repeat("═", boxW), ColorReset)
	row3Col(
		fmt.Sprintf("🎯 HITS   : %s%d%s (%s%.2f/q%s)", ColorGreen, totalHits, ColorReset, ColorYellow, avgHitsQ, ColorReset),
		fmt.Sprintf("📌 Queries: %s%d%s/%d", ColorBlue, processed, ColorReset, d.totalQueries),
		fmt.Sprintf("🔥 %s%.1f q/s%s", ColorYellow, avgRate, ColorReset),
	)
	row3Col(
		fmt.Sprintf("💾 Output : %s%s%s", ColorYellow, d.hitsFile, ColorReset),
		fmt.Sprintf("🚨 Errors : %s%d%s", errCol, totalErrs, ColorReset),
		fmt.Sprintf("🕐 %s%s%s", ColorCyan, FormatDurationShort(elapsedSec), ColorReset),
	)
	row3Col(
		fmt.Sprintf("📈 HitRate: %s%.1f%%%s (%d ok)", ColorGreen, hitPct, ColorReset, hitQ),
		fmt.Sprintf("🔌 Engines: %s%d%s", ColorCyan, len(d.engines), ColorReset),
		"🤖 Done",
	)

	// Comparative Engine Table (columns total = 15 + 9 + 9 + 8 + 10 + 18 + 5 separators = 74)
	c1, c2, c3, c4, c5, c6 := 14, 7, 7, 6, 8, 17
	fmt.Printf("%s╠%s╤%s╤%s╤%s╤%s╤%s╣%s\n",
		ColorCyan,
		strings.Repeat("═", c1+2),
		strings.Repeat("═", c2+2),
		strings.Repeat("═", c3+2),
		strings.Repeat("═", c4+2),
		strings.Repeat("═", c5+2),
		strings.Repeat("═", c6+2),
		ColorReset)
	fmt.Printf("%s║%s %s %s│%s %s %s│%s %s %s│%s %s %s│%s %s %s│%s %s %s║%s\n",
		ColorCyan, ColorReset,
		ColorCyan+PadRightVisible("ENGINE", c1)+ColorReset, ColorGray, ColorReset,
		ColorCyan+PadRightVisible("QUERIES", c2)+ColorReset, ColorGray, ColorReset,
		ColorCyan+PadRightVisible("HITS", c3)+ColorReset, ColorGray, ColorReset,
		ColorCyan+PadRightVisible("ERRORS", c4)+ColorReset, ColorGray, ColorReset,
		ColorCyan+PadRightVisible("HITS / Q", c5)+ColorReset, ColorGray, ColorReset,
		ColorCyan+PadRightVisible("SHARE OF HITS", c6)+ColorReset,
		ColorCyan, ColorReset)
	fmt.Printf("%s╟%s┼%s┼%s┼%s┼%s┼%s╢%s\n",
		ColorCyan,
		strings.Repeat("─", c1+2),
		strings.Repeat("─", c2+2),
		strings.Repeat("─", c3+2),
		strings.Repeat("─", c4+2),
		strings.Repeat("─", c5+2),
		strings.Repeat("─", c6+2),
		ColorReset)

	for _, ev := range d.engines {
		engC, engI := EngineStyle(ev.Name)
		q := atomic.LoadUint64(&ev.Stats.Processed)
		h := atomic.LoadUint64(&ev.Stats.Links)
		e := atomic.LoadUint64(&ev.Stats.Errors)
		hq := 0.0
		if q > 0 {
			hq = float64(h) / float64(q)
		}
		share := 0.0
		if totalHits > 0 {
			share = (float64(h) / float64(totalHits)) * 100
		}
		miniW := 8
		miniFill := int((share / 100) * float64(miniW))
		if miniFill > miniW {
			miniFill = miniW
		}
		miniBar := engC + strings.Repeat("█", miniFill) + ColorGray + strings.Repeat("░", miniW-miniFill) + ColorReset
		eCol := ColorGreen
		if e > 0 {
			eCol = ColorRed
		}

		fmt.Printf("%s║%s %s %s│%s %s %s│%s %s %s│%s %s %s│%s %s %s│%s %s %s║%s\n",
			ColorCyan, ColorReset,
			PadRightVisible(engC+engI+" "+ev.Name+ColorReset, c1), ColorGray, ColorReset,
			PadRightVisible(fmt.Sprintf("%s%7d%s", ColorBlue, q, ColorReset), c2), ColorGray, ColorReset,
			PadRightVisible(fmt.Sprintf("%s%7d%s", ColorGreen, h, ColorReset), c3), ColorGray, ColorReset,
			PadRightVisible(fmt.Sprintf("%s%6d%s", eCol, e, ColorReset), c4), ColorGray, ColorReset,
			PadRightVisible(fmt.Sprintf("%s%8.2f%s", ColorYellow, hq, ColorReset), c5), ColorGray, ColorReset,
			PadRightVisible(fmt.Sprintf("%5.1f%%  %s", share, miniBar), c6),
			ColorCyan, ColorReset)
	}

	fmt.Printf("%s╠%s╧%s╧%s╧%s╧%s╧%s╣%s\n",
		ColorCyan,
		strings.Repeat("═", c1+2),
		strings.Repeat("═", c2+2),
		strings.Repeat("═", c3+2),
		strings.Repeat("═", c4+2),
		strings.Repeat("═", c5+2),
		strings.Repeat("═", c6+2),
		ColorReset)
	rowBox(fmt.Sprintf("📊 Progress [%s] %s%5.1f%%%s", sumBar, ColorPink, pct, ColorReset))
	fmt.Printf("%s╚%s╝%s\n", ColorCyan, strings.Repeat("═", boxW), ColorReset)
}
