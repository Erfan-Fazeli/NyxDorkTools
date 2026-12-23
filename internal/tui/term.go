package tui

import (
	"fmt"
	"strings"
)

// GetTermSize queries the terminal dimensions, falling back to 140x34.
func GetTermSize() (int, int) {
	return getPlatformTermSize()
}

// RuneDisplayWidth returns the approximate terminal column width of a rune.
func RuneDisplayWidth(r rune) int {
	// Wide emoji / pictographs commonly occupy 2 terminal columns
	if r >= 0x1F300 && r <= 0x1FAFF {
		return 2
	}
	if r == '⚡' || r == '✅' || r == '❌' || r == '⏸' || r == '▶' || r == '⏳' || r == '✨' {
		return 2
	}
	return 1
}

// VisibleWidth measures the display width of a string, ignoring ANSI escape codes.
func VisibleWidth(s string) int {
	w := 0
	inEsc := false
	for _, r := range s {
		if inEsc {
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
				inEsc = false
			}
			continue
		}
		if r == '\033' {
			inEsc = true
			continue
		}
		w += RuneDisplayWidth(r)
	}
	return w
}

// TruncateVisible truncates a string to maxW visible columns, preserving ANSI sequences.
func TruncateVisible(s string, maxW int) string {
	if maxW <= 0 {
		return ""
	}
	if VisibleWidth(s) <= maxW {
		return s
	}
	var b strings.Builder
	w := 0
	inEsc := false
	hasANSI := false
	limit := maxW - 1
	if limit < 0 {
		limit = 0
	}
	for _, r := range s {
		if inEsc {
			b.WriteRune(r)
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
				inEsc = false
			}
			continue
		}
		if r == '\033' {
			inEsc = true
			hasANSI = true
			b.WriteRune(r)
			continue
		}
		rw := RuneDisplayWidth(r)
		if w+rw > limit {
			break
		}
		b.WriteRune(r)
		w += rw
	}
	b.WriteRune('…')
	if hasANSI {
		b.WriteString(ColorReset)
	}
	return b.String()
}

// PadRightVisible truncates or right-pads a string to targetW visible columns.
func PadRightVisible(s string, targetW int) string {
	t := TruncateVisible(s, targetW)
	vw := VisibleWidth(t)
	if vw < targetW {
		return t + strings.Repeat(" ", targetW-vw)
	}
	return t
}

// FormatDurationShort formats seconds into a compact human-readable string.
func FormatDurationShort(sec float64) string {
	if sec < 0 || sec > 86400*99 {
		return "--"
	}
	s := int(sec)
	if s < 60 {
		return fmt.Sprintf("%ds", s)
	}
	if s < 3600 {
		return fmt.Sprintf("%dm %02ds", s/60, s%60)
	}
	return fmt.Sprintf("%dh %02dm", s/3600, (s%3600)/60)
}
