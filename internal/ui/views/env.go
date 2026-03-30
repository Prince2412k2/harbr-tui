package views

import (
	"context"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/harbr/tui/internal/api"
	"github.com/harbr/tui/internal/models"
	"github.com/harbr/tui/internal/styles"
	"github.com/harbr/tui/internal/ui/components"
	"github.com/harbr/tui/internal/ui/msgs"
)

type EnvModel struct {
	client *api.Client
	slug   string

	vars       []models.EnvVar
	cursor     int
	editing    bool
	editIdx    int
	input      textinput.Model
	showPrompt bool
	promptBtn  int
	loading    bool
	err        error
}

func NewEnvModel(client *api.Client, slug string) EnvModel {
	ti := textinput.New()
	ti.CharLimit = 1024
	ti.Width = 50
	ti.Prompt = ""
	ti.PromptStyle = lipgloss.NewStyle().Foreground(styles.Muted).Background(styles.Bg)
	ti.TextStyle = lipgloss.NewStyle().Foreground(styles.FgBright).Background(styles.Bg3)
	ti.Cursor.Style = lipgloss.NewStyle().Background(styles.FgBright)

	return EnvModel{client: client, slug: slug, input: ti, loading: true}
}

func (m EnvModel) Init() tea.Cmd {
	m.loading = true
	return func() tea.Msg {
		vars, err := m.client.GetEnv(context.Background(), m.slug)
		return msgs.EnvLoadedMsg{Vars: vars, Err: err}
	}
}

func (m EnvModel) Update(msg tea.Msg) (EnvModel, tea.Cmd) {
	switch msg := msg.(type) {
	case msgs.EnvLoadedMsg:
		m.loading = false
		m.err = msg.Err
		if msg.Err == nil {
			m.vars = msg.Vars
			if m.cursor >= len(m.vars) {
				m.cursor = len(m.vars) - 1
			}
			if m.cursor < 0 {
				m.cursor = 0
			}
		}
		return m, nil
	case msgs.EnvSavedMsg:
		m.loading = false
		m.err = msg.Err
		if msg.Err == nil {
			m.showPrompt = true
			m.promptBtn = 0
		}
		return m, nil
	case msgs.DeployTriggeredMsg:
		// Ignore; queue screen will reflect it.
		return m, nil
	case tea.KeyMsg:
		s := msg.String()
		if m.showPrompt {
			switch s {
			case "left", "h":
				m.promptBtn = 0
				return m, nil
			case "right", "l":
				m.promptBtn = 1
				return m, nil
			case "esc":
				m.showPrompt = false
				return m, nil
			case "enter":
				m.showPrompt = false
				if m.promptBtn == 0 {
					return m, func() tea.Msg {
						err := m.client.TriggerDeploy(context.Background(), m.slug)
						return msgs.DeployTriggeredMsg{Err: err}
					}
				}
				return m, nil
			}
		}

		if m.editing {
			if s == "esc" {
				m.editing = false
				m.input.Blur()
				return m, nil
			}
			if s == "enter" {
				idx := m.editIdx
				key := strings.TrimSpace(m.vars[idx].Key)
				val := m.input.Value()
				isSecret := m.vars[idx].IsSecret
				m.editing = false
				m.loading = true
				m.input.Blur()
				return m, func() tea.Msg {
					err := m.client.UpsertEnv(context.Background(), m.slug, key, val, isSecret)
					return msgs.EnvSavedMsg{Err: err}
				}
			}
			var cmd tea.Cmd
			m.input, cmd = m.input.Update(msg)
			return m, cmd
		}

		switch s {
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
			return m, nil
		case "down", "j":
			if m.cursor < len(m.vars)-1 {
				m.cursor++
			}
			return m, nil
		case "enter":
			if len(m.vars) == 0 {
				return m, nil
			}
			m.editing = true
			m.editIdx = m.cursor
			m.input.SetValue(m.vars[m.cursor].Value)
			m.input.CursorEnd()
			m.input.Focus()
			return m, nil
		case "d":
			if len(m.vars) == 0 {
				return m, nil
			}
			key := m.vars[m.cursor].Key
			m.loading = true
			return m, func() tea.Msg {
				err := m.client.DeleteEnv(context.Background(), m.slug, key)
				return msgs.EnvSavedMsg{Err: err}
			}
		case "n":
			m.vars = append(m.vars, models.EnvVar{Key: "NEW_VAR", Value: "", IsSecret: false})
			m.cursor = len(m.vars) - 1
			return m, nil
		}
	}

	return m, nil
}

func (m EnvModel) View(w, h int) string {
	if w <= 0 || h <= 0 {
		return ""
	}
	if m.loading {
		return styles.Pane.Width(w).Height(h).Render(styles.TextDim("loading…"))
	}
	if m.err != nil {
		body := lipgloss.JoinVertical(lipgloss.Left,
			styles.ErrText.Render("✕ failed to load env"),
			styles.TextMuted(m.err.Error()),
		)
		return styles.Pane.Width(w).Height(h).Render(body)
	}

	rows := make([]string, 0, len(m.vars)+6)
	for i, v := range m.vars {
		selected := i == m.cursor
		bg := styles.Bg
		if selected {
			bg = styles.Sel
		}
		key := lipgloss.NewStyle().Foreground(styles.Cyan).Background(bg).Width(22).Render(v.Key)
		val := v.Value
		if v.IsSecret || val == "********" {
			val = strings.Repeat("•", 18)
			val = lipgloss.NewStyle().Foreground(styles.Muted).Background(bg).Render(val)
		} else {
			val = lipgloss.NewStyle().Foreground(styles.Fg).Background(bg).Render(val)
		}
		line := key + "  " + val
		if selected {
			line = lipgloss.NewStyle().Background(bg).BorderLeft(true).BorderStyle(lipgloss.ThickBorder()).BorderForeground(styles.SelBdr).Padding(0, 1).Width(w).Render(line)
		} else {
			line = lipgloss.NewStyle().Background(bg).Padding(0, 1).Width(w).Render(line)
		}
		rows = append(rows, line)
	}

	if m.editing {
		rows = append(rows, m.renderEditModal(w))
	}
	if m.showPrompt {
		rows = append(rows, m.renderPrompt(w))
	}

	body := strings.Join(rows, "\n")
	return styles.Pane.Width(w).Height(h).Render(body)
}

func (m EnvModel) renderEditModal(w int) string {
	idx := m.editIdx
	key := ""
	if idx >= 0 && idx < len(m.vars) {
		key = m.vars[idx].Key
	}
	title := styles.TextFgBright("EDIT VAR")
	inner := lipgloss.JoinVertical(lipgloss.Left,
		title,
		"",
		components.DetailRow("key", key, w-4, styles.Cyan),
		lipgloss.NewStyle().Background(styles.Bg).Padding(0, 1).Render(styles.TextMuted("val")),
		styles.InputBox.Width(w-4).Render(m.input.View()),
		"",
		styles.TextMuted("enter confirm   esc cancel"),
	)
	return lipgloss.NewStyle().
		Width(w).
		Background(styles.Bg).
		Border(lipgloss.NormalBorder()).
		BorderForeground(styles.SelBdr).
		Padding(0, 1).
		Render(inner)
}

func (m EnvModel) renderPrompt(w int) string {
	btn := func(label string, active bool) string {
		st := lipgloss.NewStyle().Border(lipgloss.NormalBorder()).Padding(0, 2)
		if active {
			st = st.Background(styles.Sel).BorderForeground(styles.SelBdr).Foreground(styles.FgBright)
		} else {
			st = st.Background(styles.Bg).BorderForeground(styles.Line2).Foreground(styles.Muted)
		}
		return st.Render(label)
	}

	buttons := lipgloss.JoinHorizontal(lipgloss.Left,
		btn("↺ redeploy now", m.promptBtn == 0),
		" ",
		btn("save only", m.promptBtn == 1),
	)

	inner := lipgloss.JoinVertical(lipgloss.Left,
		styles.TextFgBright("updated."),
		styles.TextMuted("Env changes take effect on next deploy."),
		"",
		buttons,
		"",
		styles.TextMuted("← → select · enter confirm"),
	)

	return lipgloss.NewStyle().
		Width(w).
		Background(styles.Bg).
		Border(lipgloss.NormalBorder()).
		BorderForeground(styles.SelBdr).
		Padding(1, 2).
		Render(inner)
}
