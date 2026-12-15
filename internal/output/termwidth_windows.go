//go:build windows

package output

import (
	"os"
	"strconv"
)

// termWidth returns the terminal width, or 0 if it can't be determined.
func termWidth() int {
	if cols := os.Getenv("COLUMNS"); cols != "" {
		if n, err := strconv.Atoi(cols); err == nil && n > 0 {
			return n
		}
	}
	return 0
}
