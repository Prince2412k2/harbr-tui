package components

import (
	"testing"

	"github.com/charmbracelet/lipgloss"
)

func TestProgressBarNeverExceedsWidth(t *testing.T) {
	for _, w := range []int{0, 1, 2, 5, 10, 37} {
		for _, pct := range []float64{-1, 0, 0.1, 0.5, 0.999, 1, 2} {
			bar := Render(w, pct, lipgloss.Color("#ffffff"))
			if lipgloss.Width(bar) > w {
				t.Fatalf("width=%d pct=%v got=%d", w, pct, lipgloss.Width(bar))
			}
		}
	}
}
