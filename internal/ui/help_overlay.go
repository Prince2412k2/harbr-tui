package ui

import (
	"github.com/charmbracelet/lipgloss"
	"github.com/harbr/tui/internal/styles"
	"github.com/harbr/tui/internal/ui/components"
)

func RenderHelpOverlay(termW, termH int, base string) string {
	overlay := components.HelpOverlay(termW)
	// This replaces the background rather than true overlay, but keeps the UI usable.
	placed := lipgloss.Place(termW, termH, lipgloss.Center, lipgloss.Center, overlay, lipgloss.WithWhitespaceBackground(styles.Bg))
	return placed
}
