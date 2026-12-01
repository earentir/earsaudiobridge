//go:build !windows

package panel

import (
	"os"
	"strings"
)

func osPrefersDark() bool {
	theme := strings.ToLower(os.Getenv("GTK_THEME"))
	if strings.Contains(theme, "dark") {
		return true
	}
	if strings.EqualFold(os.Getenv("KDE_COLOR_SCHEME"), "BreezeDark") {
		return true
	}
	return false
}
