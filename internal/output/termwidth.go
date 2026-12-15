package output

import (
	"os"
	"strconv"
)

// termWidth returns the usable terminal width from the COLUMNS env var
// (set by Claude Code), minus a 4-column margin to prevent truncation.
// Returns 0 if COLUMNS is not set.
func termWidth() int {
	if cols := os.Getenv("COLUMNS"); cols != "" {
		if n, err := strconv.Atoi(cols); err == nil && n > 0 {
			return n - 4
		}
	}
	return 0
}
