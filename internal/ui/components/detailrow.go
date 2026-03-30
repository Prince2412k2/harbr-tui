package components

import (
	"github.com/charmbracelet/lipgloss"
	"github.com/harbr/tui/internal/styles"
)

func DetailRow(key, value string, width int, valueColor lipgloss.Color) string {
	k := lipgloss.NewStyle().Foreground(styles.Muted).Background(styles.Bg).Width(14).Render(key)
	v := lipgloss.NewStyle().Foreground(valueColor).Background(styles.Bg).Render(value)
	return lipgloss.NewStyle().
		Width(width).
		Background(styles.Bg).
		BorderBottom(true).
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(styles.Line).
		Padding(0, 1).
		Render(k + v)
}
