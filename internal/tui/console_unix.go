//go:build !windows

package tui

import (
	"os"
	"os/exec"
	"strconv"
	"strings"
)

// InitConsole is a no-op on Unix-like systems where terminals natively support ANSI and UTF-8.
func InitConsole() {}

// WaitForExitIfStandalone is a no-op on Unix-like systems.
func WaitForExitIfStandalone() {}

func getPlatformTermSize() (int, int) {
	if tty, err := os.Open("/dev/tty"); err == nil {
		defer tty.Close()
		cmd := exec.Command("stty", "size")
		cmd.Stdin = tty
		if out, err := cmd.Output(); err == nil {
			fields := strings.Fields(string(out))
			if len(fields) == 2 {
				rows, err1 := strconv.Atoi(fields[0])
				cols, err2 := strconv.Atoi(fields[1])
				if err1 == nil && err2 == nil && cols >= 60 && rows >= 16 {
					return cols, rows
				}
			}
		}
	}
	return 140, 34
}
