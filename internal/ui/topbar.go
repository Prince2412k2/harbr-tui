package ui

import (
	"fmt"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/harbr/tui/internal/styles"
)

func RenderTopBar(width int, screen Screen, agentOnline bool) string {
	logo := styles.Logo.Render("[ harbr ]")
	sep := styles.TabInactive.Render(" ")

	tab := func(label string, s Screen) string {
		if s == screen {
			return styles.TabActive.Render(label)
		}
		return styles.TabInactive.Render(label)
	}

	left := lipgloss.JoinHorizontal(lipgloss.Left,
		logo,
		sep,
		tab("apps", ScreenApps),
		tab("queue", ScreenQueue),
		tab("domains", ScreenDomains),
	)

	tag := "○ agent"
	if agentOnline {
		tag = lipgloss.NewStyle().Foreground(styles.Green).Background(styles.Bg2).Render("●") +
			lipgloss.NewStyle().Foreground(styles.Dim).Background(styles.Bg2).Render(" agent")
	} else {
		tag = lipgloss.NewStyle().Foreground(styles.Dim).Background(styles.Bg2).Render("○ agent")
	}
	clock := lipgloss.NewStyle().Foreground(styles.Dim).Background(styles.Bg2).Render(time.Now().Format("15:04"))
	right := lipgloss.JoinHorizontal(lipgloss.Right,
		tag,
		lipgloss.NewStyle().Background(styles.Bg2).Render("  "),
		clock,
		lipgloss.NewStyle().Background(styles.Bg2).Render("  "),
		lipgloss.NewStyle().Foreground(styles.Dim).Background(styles.Bg2).Render("q quit"),
		lipgloss.NewStyle().Background(styles.Bg2).Render("  "),
		lipgloss.NewStyle().Foreground(styles.Dim).Background(styles.Bg2).Render("? help"),
	)

	gapW := width - lipgloss.Width(left) - lipgloss.Width(right)
	if gapW < 1 {
		gapW = 1
	}
	gap := lipgloss.NewStyle().Background(styles.Bg2).Render(fmt.Sprintf("%*s", gapW, ""))

	bar := styles.TopBar.Render(left + gap + right)
	return styles.TopBarBorder.Render(bar)
}
