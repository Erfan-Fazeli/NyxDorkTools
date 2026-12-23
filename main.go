package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"nyxdorktools/internal/config"
	"nyxdorktools/internal/dork"
	"nyxdorktools/internal/scanner"
	"nyxdorktools/internal/tui"
)

func main() {
	tui.InitConsole()
	defer tui.WaitForExitIfStandalone()

	cfg := config.Load()

	// 1. Read input files
	urls, uDupes, err := dork.ReadAndDeduplicate(cfg.URLsFile)
	if err != nil {
		fmt.Printf("%s[ERROR]%s Failed to read %s: %v\n", tui.ColorRed, tui.ColorReset, cfg.URLsFile, err)
		return
	}

	paths, pDupes, err := dork.ReadAndDeduplicate(cfg.PathsFile)
	if err != nil {
		fmt.Printf("%s[ERROR]%s Failed to read %s: %v\n", tui.ColorRed, tui.ColorReset, cfg.PathsFile, err)
		return
	}

	if len(urls) == 0 || len(paths) == 0 {
		fmt.Printf("%s[ABORT]%s Either %s or %s is empty.\n", tui.ColorRed, tui.ColorReset, cfg.URLsFile, cfg.PathsFile)
		return
	}

	fmt.Printf("%s[INPUTS]%s Targets: %s%d%s (dropped %d dupes) | Paths: %s%d%s (dropped %d dupes)\n",
		tui.ColorBlue, tui.ColorReset,
		tui.ColorGreen, len(urls), tui.ColorReset, uDupes,
		tui.ColorGreen, len(paths), tui.ColorReset, pDupes)

	// 2. Synthesize Dorks
	dorks, err := dork.Build(urls, paths, cfg.DorksFile)
	if err != nil {
		fmt.Printf("%s[ERROR]%s Failed to write dorks: %v\n", tui.ColorRed, tui.ColorReset, err)
		return
	}

	// 3. Run multi-engine scanner with graceful signal handling
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := scanner.Run(ctx, cfg, dorks); err != nil {
		fmt.Printf("%s[ERROR]%s %v\n", tui.ColorRed, tui.ColorReset, err)
	}
}
