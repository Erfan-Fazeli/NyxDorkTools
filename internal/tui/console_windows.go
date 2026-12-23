//go:build windows

package tui

import (
	"bufio"
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

const (
	enableVirtualTerminalProcessing = 0x0004
	cpUTF8                          = 65001
)

var (
	kernel32                       = syscall.NewLazyDLL("kernel32.dll")
	procGetConsoleMode             = kernel32.NewProc("GetConsoleMode")
	procSetConsoleMode             = kernel32.NewProc("SetConsoleMode")
	procSetConsoleOutputCP         = kernel32.NewProc("SetConsoleOutputCP")
	procSetConsoleCP               = kernel32.NewProc("SetConsoleCP")
	procGetConsoleProcessList      = kernel32.NewProc("GetConsoleProcessList")
	procGetConsoleScreenBufferInfo = kernel32.NewProc("GetConsoleScreenBufferInfo")
	procSetConsoleTitleW           = kernel32.NewProc("SetConsoleTitleW")
)

type coord struct {
	X int16
	Y int16
}

type smallRect struct {
	Left   int16
	Top    int16
	Right  int16
	Bottom int16
}

type consoleScreenBufferInfo struct {
	Size              coord
	CursorPosition    coord
	Attributes        uint16
	Window            smallRect
	MaximumWindowSize coord
}

// InitConsole enables UTF-8 output and ANSI virtual terminal sequences on Windows.
func InitConsole() {
	_, _, _ = procSetConsoleOutputCP.Call(uintptr(cpUTF8))
	_, _, _ = procSetConsoleCP.Call(uintptr(cpUTF8))

	if title, err := syscall.UTF16PtrFromString("Nyx Dork Tool"); err == nil {
		_, _, _ = procSetConsoleTitleW.Call(uintptr(unsafe.Pointer(title)))
	}

	hOut, err := syscall.GetStdHandle(syscall.STD_OUTPUT_HANDLE)
	if err != nil || hOut == 0 || hOut == syscall.InvalidHandle {
		return
	}

	var mode uint32
	r1, _, _ := procGetConsoleMode.Call(uintptr(hOut), uintptr(unsafe.Pointer(&mode)))
	if r1 != 0 {
		_, _, _ = procSetConsoleMode.Call(uintptr(hOut), uintptr(mode|enableVirtualTerminalProcessing))
	}
}

// WaitForExitIfStandalone pauses before exiting when the binary was double-clicked
// in Windows Explorer (i.e. it owns its console window) so the output stays readable.
func WaitForExitIfStandalone() {
	var pids [2]uint32
	count, _, _ := procGetConsoleProcessList.Call(uintptr(unsafe.Pointer(&pids[0])), uintptr(len(pids)))
	if count == 1 {
		fmt.Print("\nPress Enter to exit...")
		_, _ = bufio.NewReader(os.Stdin).ReadString('\n')
	}
}

func getPlatformTermSize() (int, int) {
	hOut, err := syscall.GetStdHandle(syscall.STD_OUTPUT_HANDLE)
	if err == nil && hOut != 0 && hOut != syscall.InvalidHandle {
		var csbi consoleScreenBufferInfo
		r1, _, _ := procGetConsoleScreenBufferInfo.Call(uintptr(hOut), uintptr(unsafe.Pointer(&csbi)))
		if r1 != 0 {
			cols := int(csbi.Window.Right - csbi.Window.Left + 1)
			rows := int(csbi.Window.Bottom - csbi.Window.Top + 1)
			if cols >= 60 && rows >= 16 {
				return cols, rows
			}
		}
	}
	return 140, 34
}
