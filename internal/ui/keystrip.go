package ui

import (
	"github.com/charmbracelet/lipgloss"
	"github.com/harbr/tui/internal/styles"
	"github.com/harbr/tui/internal/ui/screens"
)

func RenderKeyStrip(width int, screen Screen, authed bool, active screens.ContentView) string {
	bg := lipgloss.NewStyle().Background(styles.Bg2)

	bind := func(k, desc string) string {
		key := lipgloss.NewStyle().Foreground(styles.FgBright).Background(styles.Bg2).Render(k)
		d := lipgloss.NewStyle().Foreground(styles.Muted).Background(styles.Bg2).Render(" " + desc)
		return key + d
	}

	parts := []string{}
	if !authed {
		parts = append(parts,
			bind("↑↓", "move"),
			bind("tab", "next"),
			bind("enter", "submit"),
			bind("q", "quit"),
			bind("?", "help"),
		)
	} else {
		switch screen {
		case ScreenApps:
			switch active {
			case screens.ViewLogs:
				parts = append(parts,
					bind("↑↓", "scroll"),
					bind("f", "follow"),
					bind("1-3", "service"),
					bind("c", "clear"),
					bind("esc", "back"),
				)
			case screens.ViewEnv:
				parts = append(parts,
					bind("↑↓", "navigate"),
					bind("enter", "edit"),
					bind("n", "new"),
					bind("d", "delete"),
					bind("esc", "back"),
				)
			default:
				parts = append(parts,
					bind("↑↓", "navigate"),
					bind("enter", "select"),
					bind("L", "logs"),
					bind("e", "env"),
					bind("r", "redeploy"),
					bind("q", "quit"),
				)
			}
		case ScreenQueue:
			parts = append(parts,
				bind("↑↓", "navigate"),
				bind("tab", "next"),
				bind("q", "quit"),
			)
		case ScreenDomains:
			parts = append(parts,
				bind("tab", "next"),
				bind("q", "quit"),
			)
		}
	}

	content := lipgloss.JoinHorizontal(lipgloss.Left, parts...)
	content = bg.Render(content)
	return styles.KeyStrip.Width(width).Render(content)
}
