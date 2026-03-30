package components

import (
	"github.com/charmbracelet/lipgloss"
	"github.com/harbr/tui/internal/styles"
)

// PlaceCenter renders overlay on top of base, centred both axes.
// Both base and overlay are fully rendered strings (may contain ANSI).
func PlaceCenter(termW, termH int, base, overlay string) string {
	_ = base
	return lipgloss.Place(
		termW, termH,
		lipgloss.Center, lipgloss.Center,
		overlay,
		lipgloss.WithWhitespaceBackground(styles.Bg),
	)
}

// PlaceAt renders overlay at a specific position within base.
func PlaceAt(termW, termH, x, y int, base, overlay string) string {
	_ = base
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	overlay = lipgloss.NewStyle().PaddingTop(y).PaddingLeft(x).Render(overlay)
	return lipgloss.Place(
		termW, termH,
		lipgloss.Left, lipgloss.Top,
		overlay,
		lipgloss.WithWhitespaceBackground(styles.Bg),
	)
}
