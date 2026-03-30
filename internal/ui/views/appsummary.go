package views

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/harbr/tui/internal/api"
	"github.com/harbr/tui/internal/models"
	"github.com/harbr/tui/internal/styles"
	"github.com/harbr/tui/internal/ui/components"
)

type AppDetailLoadedMsg struct {
	Slug   string
	Detail *api.AppDetail
	Err    error
}

func RenderAppSummary(w, h int, app models.App, detail *api.AppDetail, loading bool, err error) string {
	if w <= 0 || h <= 0 {
		return ""
	}
	if loading {
		return styles.Pane.Width(w).Height(h).Render(styles.TextDim("loading…"))
	}
	if err != nil {
		body := lipgloss.JoinVertical(lipgloss.Left,
			styles.ErrText.Render("✕ failed to load app"),
			styles.TextMuted(err.Error()),
		)
		return styles.Pane.Width(w).Height(h).Render(body)
	}

	services := []string{}
	url := ""
	if detail != nil {
		for _, s := range detail.Services {
			if s.Name != "" {
				services = append(services, s.Name)
			}
		}
		if len(detail.Routes) > 0 {
			url = detail.Routes[0].FullURL
		}
	}
	if len(services) == 0 {
		services = []string{"web"}
	}
	servicesStr := strings.Join(services, " · ")
	if url == "" {
		url = "(no routes)"
	}

	// Stats row.
	statsColW := w / 3
	lastW := w - statsColW*2
	stats := lipgloss.JoinHorizontal(lipgloss.Top,
		components.StatBlock("status", strings.ToUpper(app.Status), components.StatusTag(app.Status), statsColW, false),
		components.StatBlock("branch", app.RepoBranch, "autodeploy: "+fmt.Sprintf("%v", app.AutoDeploy), statsColW, false),
		components.StatBlock("services", fmt.Sprintf("%d", len(services)), servicesStr, lastW, true),
	)

	rows := []string{
		stats,
		components.DetailRow("repo", app.RepoURL, w, styles.Fg),
		components.DetailRow("branch", app.RepoBranch, w, styles.Fg),
		components.DetailRow("url", url, w, styles.Blue),
		components.DetailRow("services", servicesStr, w, styles.Fg),
		components.DetailRow("env vars", "(press e)", w, styles.Fg),
	}

	body := lipgloss.JoinVertical(lipgloss.Left, rows...)
	return styles.Pane.Width(w).Height(h).Render(body)
}
