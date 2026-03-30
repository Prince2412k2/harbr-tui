package components

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/harbr/tui/internal/styles"
)

func StatusTag(status string) string {
	s := strings.ToLower(strings.TrimSpace(status))
	icon := "○"
	fg := styles.Muted
	bg := styles.Bg3
	label := s
	if label == "" {
		label = "stopped"
	}

	switch s {
	case "running":
		icon, fg, bg = "●", styles.Green, styles.GreenDim
	case "deploying":
		icon, fg, bg = "◌", styles.Amber, styles.AmberDim
	case "failed":
		icon, fg, bg = "✕", styles.Red, styles.RedDim
	case "queued":
		icon, fg, bg = "—", styles.Blue, styles.BlueDim
	case "success":
		icon, fg, bg = "✓", styles.Green, styles.GreenDim
	case "stopped":
		icon, fg, bg = "○", styles.Muted, styles.Bg3
	}

	return lipgloss.NewStyle().
		Foreground(fg).
		Background(bg).
		Padding(0, 1).
		Render(icon + " " + label)
}
