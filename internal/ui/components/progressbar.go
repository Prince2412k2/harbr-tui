package components

import (
	"math"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/harbr/tui/internal/styles"
)

// Render renders a fixed-width bar using block characters.
// pct is 0.0–1.0. color is the fill colour. Background is always styles.Bg3.
func Render(width int, pct float64, color lipgloss.Color) string {
	if width <= 0 {
		return ""
	}
	if pct < 0 {
		pct = 0
	}
	if pct > 1 {
		pct = 1
	}
	filled := int(math.Round(float64(width) * pct))
	if filled > width {
		filled = width
	}
	empty := width - filled
	fill := lipgloss.NewStyle().Foreground(color).Background(styles.Bg).Render(strings.Repeat("█", filled))
	bg := lipgloss.NewStyle().Foreground(styles.Bg3).Background(styles.Bg).Render(strings.Repeat("░", empty))
	return fill + bg
}
