package tui

import (
	"fmt"
	"runtime"
	"strings"
)

// ANSI Terminal Colors
const (
	ColorReset     = "\033[0m"
	ColorCyan      = "\033[1;36m"
	ColorGreen     = "\033[1;32m"
	ColorYellow    = "\033[1;33m"
	ColorBlue      = "\033[1;34m"
	ColorGray      = "\033[0;90m"
	ColorRed       = "\033[1;31m"
	ColorOrange    = "\033[38;5;208m"
	ColorPurple    = "\033[38;5;141m"
	ColorTeal      = "\033[38;5;43m"
	ColorSky       = "\033[38;5;75m"
	ColorPink      = "\033[38;5;205m"
	ColorRoyalBlue = "\033[1;38;5;33m"
	ColorOrangeB   = "\033[1;38;5;208m"
)

// EngineStyle returns the ANSI color code and icon for a search engine name.
func EngineStyle(engine string) (string, string) {
	switch engine {
	case "Bing":
		return ColorBlue, "🔵"
	case "Brave":
		return ColorOrange, "🦁"
	case "Linkup":
		return ColorTeal, "🔗"
	case "LangSearch":
		return ColorSky, "🌐"
	default:
		return ColorPurple, "🔎"
	}
}

// PrintBanner prints the startup ASCII banner and system info.
func PrintBanner(workers int) {
	art := `
      _   _               ____             _        _____           _
     | \ | |_   ___  __  |  _ \  ___  _ __| | __   |_   _|__   ___ | |
     |  \| | | | \ \/ /  | | | |/ _ \| '__| |/ /     | |/ _ \ / _ \| |
     | |\  | |_| |>  <   | |_| | (_) | |  |   <      | | (_) | (_) | |
     |_| \_|\__, /_/\_\  |____/ \___/|_|  |_|\_\     |_|\___/ \___/|_|
            |___/
`
	fmt.Print(ColorRoyalBlue + art + ColorReset)
	fmt.Printf("       %s◆ High-Speed Multi-Engine All-In-One Automated Dork Scanner ◆%s\n\n", ColorOrangeB, ColorReset)
	fmt.Printf("%s[SYSTEM]%s Platform: %s/%s | Cores: %d | Workers: %d\n",
		ColorGray, ColorReset, runtime.GOOS, runtime.GOARCH, runtime.NumCPU(), workers)
	fmt.Println(ColorGray + strings.Repeat("─", 78) + ColorReset)
}
