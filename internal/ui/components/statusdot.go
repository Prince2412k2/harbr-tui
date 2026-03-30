package components

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/harbr/tui/internal/styles"
)

func StatusDot(status string) string {
	s := strings.ToLower(strings.TrimSpace(status))
	switch s {
	case "running":
		return lipgloss.NewStyle().Foreground(styles.Green).Background(styles.Bg).Render("●")
	case "deploying":
		return lipgloss.NewStyle().Foreground(styles.Amber).Background(styles.Bg).Render("◌")
	case "failed":
		return lipgloss.NewStyle().Foreground(styles.Red).Background(styles.Bg).Render("✕")
	case "queued":
		return lipgloss.NewStyle().Foreground(styles.Blue).Background(styles.Bg).Render("—")
	case "stopped":
		fallthrough
	default:
		return lipgloss.NewStyle().Foreground(styles.Muted).Background(styles.Bg).Render("○")
	}
}
