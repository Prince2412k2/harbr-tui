package screens

import (
	"context"
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/harbr/tui/internal/api"
	"github.com/harbr/tui/internal/styles"
	"github.com/harbr/tui/internal/ui/components"
	"github.com/harbr/tui/internal/ui/msgs"
)

type QueueModel struct {
	client *api.Client

	loading bool
	err     error

	queue *api.Queue

	// animated progress for active slots
	anim map[string]float64
}

func NewQueueModel(client *api.Client) QueueModel {
	return QueueModel{client: client, loading: true, anim: map[string]float64{}}
}

func (m QueueModel) Init() tea.Cmd {
	return fetchQueue(m.client)
}

func (m QueueModel) Update(msg tea.Msg) (QueueModel, tea.Cmd) {
	switch msg := msg.(type) {
	case msgs.QueueSnapshotMsg:
		m.loading = false
		m.err = msg.Err
		if q, ok := msg.Queue.(*api.Queue); ok {
			m.queue = q
		}
		return m, nil
	case msgs.PollMsg:
		return m, fetchQueue(m.client)
	case msgs.TickMsg:
		if m.queue == nil {
			return m, nil
		}
		for _, s := range m.queue.Slots {
			if s.Status != "active" {
				continue
			}
			p := m.anim[s.DeployID]
			p += 0.003
			if p > 0.98 {
				p = 0.98
			}
			m.anim[s.DeployID] = p
		}
		return m, nil
	}
	return m, nil
}

func fetchQueue(client *api.Client) tea.Cmd {
	return func() tea.Msg {
		q, err := client.GetQueue(context.Background())
		return msgs.QueueSnapshotMsg{Queue: q, Err: err}
	}
}

func (m QueueModel) View(w, h int) string {
	if w <= 0 || h <= 0 {
		return ""
	}
	if m.loading {
		return styles.Pane.Width(w).Height(h).Render(styles.TextDim("loading…"))
	}
	if m.err != nil {
		body := lipgloss.JoinVertical(lipgloss.Left,
			styles.ErrText.Render("✕ failed to load queue"),
			styles.TextMuted(m.err.Error()),
		)
		return styles.Pane.Width(w).Height(h).Render(body)
	}

	if m.queue == nil {
		return styles.Pane.Width(w).Height(h).Render(styles.TextMuted("no queue data"))
	}

	active := []api.QueueSlot{}
	waiting := []api.QueueSlot{}
	for _, s := range m.queue.Slots {
		if s.Status == "active" {
			active = append(active, s)
		} else {
			waiting = append(waiting, s)
		}
	}

	parts := []string{
		sectionHead(w, fmt.Sprintf("active (%d / %d slots)", m.queue.ActiveCount, m.queue.MaxConcurrent)),
		renderActive(w, active, m.anim),
		sectionHead(w, "waiting"),
		renderWaiting(w, waiting),
		sectionHead(w, "completed today"),
		renderEmpty(w, "no completed deploys"),
	}
	body := lipgloss.JoinVertical(lipgloss.Left, parts...)
	return styles.Pane.Width(w).Height(h).Render(body)
}

func sectionHead(w int, label string) string {
	return lipgloss.NewStyle().
		Width(w).
		Background(styles.Bg2).
		Foreground(styles.Dim).
		Padding(0, 1).
		BorderTop(true).
		BorderBottom(true).
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(styles.Line2).
		Render(label)
}

func renderActive(w int, slots []api.QueueSlot, anim map[string]float64) string {
	if len(slots) == 0 {
		return renderEmpty(w, "no active deploys")
	}
	rows := make([]string, 0, len(slots))
	for _, s := range slots {
		elapsed := ""
		if s.ElapsedSec > 0 {
			elapsed = fmt.Sprintf("%ds", s.ElapsedSec)
		}
		title := lipgloss.NewStyle().Background(styles.Bg).Padding(0, 1).Render(
			components.StatusTag("deploying") + " " +
				lipgloss.NewStyle().Foreground(styles.FgBright).Background(styles.Bg).Render(s.AppSlug) + " " +
				lipgloss.NewStyle().Foreground(styles.Muted).Background(styles.Bg).Render(shortSHA(s.CommitSha)+" "+shortMsg(s.CommitMsg)),
		)
		right := lipgloss.NewStyle().Foreground(styles.Dim).Background(styles.Bg).Render(elapsed)
		gap := w - lipgloss.Width(title) - lipgloss.Width(right)
		if gap < 1 {
			gap = 1
		}
		t1 := title + lipgloss.NewStyle().Background(styles.Bg).Render(strings.Repeat(" ", gap)) + right

		pct := anim[s.DeployID]
		bar := components.Render(w-4, pct, styles.Amber)
		line2 := lipgloss.NewStyle().Background(styles.Bg).Padding(0, 2).Render(bar + " " + styles.TextMuted("deploying"))
		rows = append(rows, lipgloss.NewStyle().Background(styles.Bg).Padding(1, 0).Render(lipgloss.JoinVertical(lipgloss.Left, t1, line2)))
	}
	return lipgloss.JoinVertical(lipgloss.Left, rows...)
}

func renderWaiting(w int, slots []api.QueueSlot) string {
	if len(slots) == 0 {
		return renderEmpty(w, "nothing waiting")
	}
	rows := make([]string, 0, len(slots))
	for _, s := range slots {
		pos := lipgloss.NewStyle().Foreground(styles.Blue).Background(styles.Bg).Render(fmt.Sprintf("#%d", s.Position))
		name := lipgloss.NewStyle().Foreground(styles.FgBright).Background(styles.Bg).Render(s.AppSlug)
		meta := lipgloss.NewStyle().Foreground(styles.Muted).Background(styles.Bg).Render(shortSHA(s.CommitSha) + " " + shortMsg(s.CommitMsg))
		left := lipgloss.NewStyle().Background(styles.Bg).Padding(0, 1).Render(pos + " " + name + " " + meta)
		right := components.StatusTag("queued")
		gap := w - lipgloss.Width(left) - lipgloss.Width(right)
		if gap < 1 {
			gap = 1
		}
		rows = append(rows, left+lipgloss.NewStyle().Background(styles.Bg).Render(strings.Repeat(" ", gap))+right)
	}
	return lipgloss.JoinVertical(lipgloss.Left, rows...)
}

func renderEmpty(w int, msg string) string {
	return lipgloss.NewStyle().Width(w).Background(styles.Bg).Padding(1, 1).Foreground(styles.Muted).Render(msg)
}

func shortSHA(s string) string {
	if len(s) > 7 {
		return s[:7]
	}
	return s
}

func shortMsg(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 48 {
		return s[:45] + "…"
	}
	return s
}
