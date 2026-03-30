package components

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/harbr/tui/internal/styles"
)

func StatBlock(label, value, sub string, width int, isLast bool) string {
	l := lipgloss.NewStyle().Foreground(styles.Muted).Background(styles.Bg).Render(strings.ToUpper(label))
	v := lipgloss.NewStyle().Foreground(styles.FgBright).Background(styles.Bg).Bold(true).Render(value)
	s := lipgloss.NewStyle().Foreground(styles.Dim).Background(styles.Bg).Render(sub)

	style := lipgloss.NewStyle().Width(width).Background(styles.Bg).Padding(0, 1)
	if !isLast {
		style = style.BorderRight(true).BorderStyle(lipgloss.NormalBorder()).BorderForeground(styles.Line2)
	}
	return style.Render(lipgloss.JoinVertical(lipgloss.Left, l, v, s))
}
