package screens

import (
	"context"
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/harbr/tui/internal/api"
	"github.com/harbr/tui/internal/models"
	"github.com/harbr/tui/internal/styles"
	"github.com/harbr/tui/internal/ui/components"
	"github.com/harbr/tui/internal/ui/msgs"
)

type DomainsModel struct {
	client  *api.Client
	loading bool
	err     error
	domains []models.Domain
}

func NewDomainsModel(client *api.Client) DomainsModel {
	return DomainsModel{client: client, loading: true}
}

func (m DomainsModel) Init() tea.Cmd {
	return fetchDomains(m.client)
}

func (m DomainsModel) Update(msg tea.Msg) (DomainsModel, tea.Cmd) {
	switch msg := msg.(type) {
	case msgs.DomainsLoadedMsg:
		m.loading = false
		m.err = msg.Err
		if msg.Err == nil {
			m.domains = msg.Domains
		}
		return m, nil
	case msgs.PollMsg:
		return m, fetchDomains(m.client)
	}
	return m, nil
}

func fetchDomains(client *api.Client) tea.Cmd {
	return func() tea.Msg {
		doms, err := client.ListDomains(context.Background())
		return msgs.DomainsLoadedMsg{Domains: doms, Err: err}
	}
}

func (m DomainsModel) View(w, h int) string {
	if w <= 0 || h <= 0 {
		return ""
	}
	if m.loading {
		return styles.Pane.Width(w).Height(h).Render(styles.TextDim("loading…"))
	}
	if m.err != nil {
		body := lipgloss.JoinVertical(lipgloss.Left,
			styles.ErrText.Render("✕ failed to load domains"),
			styles.TextMuted(m.err.Error()),
		)
		return styles.Pane.Width(w).Height(h).Render(body)
	}
	if len(m.domains) == 0 {
		return styles.Pane.Width(w).Height(h).Render(styles.TextMuted("no domains"))
	}

	rows := make([]string, 0, len(m.domains)*3)
	for _, d := range m.domains {
		name := lipgloss.NewStyle().Foreground(styles.FgBright).Background(styles.Bg).Render(d.Host)
		if d.IsPrimary {
			badge := lipgloss.NewStyle().Foreground(styles.Dim).Background(styles.Bg3).Padding(0, 1).Render("primary")
			name = name + " [" + badge + "]"
		}
		status := components.StatusTag(d.TLSStatus)
		gap := w - lipgloss.Width(name) - lipgloss.Width(status) - 2
		if gap < 1 {
			gap = 1
		}
		row1 := lipgloss.NewStyle().Background(styles.Bg).Padding(0, 1).Render(name + strings.Repeat(" ", gap) + status)
		note := lipgloss.NewStyle().Foreground(styles.Muted).Background(styles.Bg).Padding(0, 1).Render(fmt.Sprintf("%d apps · tls %s", d.AppCount, strings.ToLower(d.TLSStatus)))
		rows = append(rows, row1, note, "")
	}
	body := strings.Join(rows, "\n")
	return styles.Pane.Width(w).Height(h).Render(body)
}
