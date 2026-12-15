//go:build !windows

package output

import (
	"os"
	"strconv"
	"syscall"
	"unsafe"
)

type winsize struct {
	Row    uint16
	Col    uint16
	Xpixel uint16
	Ypixel uint16
}

// termWidth returns the terminal width, or 0 if it can't be determined.
// It tries stderr first (stdout is typically piped to Claude Code),
// then falls back to the COLUMNS environment variable.
func termWidth() int {
	for _, fd := range []uintptr{os.Stderr.Fd(), os.Stdout.Fd()} {
		var ws winsize
		_, _, err := syscall.Syscall(syscall.SYS_IOCTL, fd, syscall.TIOCGWINSZ, uintptr(unsafe.Pointer(&ws)))
		if err == 0 && ws.Col > 0 {
			return int(ws.Col)
		}
	}
	if cols := os.Getenv("COLUMNS"); cols != "" {
		if n, err := strconv.Atoi(cols); err == nil && n > 0 {
			return n
		}
	}
	return 0
}
