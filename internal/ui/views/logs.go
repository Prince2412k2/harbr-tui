package views

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/harbr/tui/internal/api"
	"github.com/harbr/tui/internal/models"
	"github.com/harbr/tui/internal/styles"
	"github.com/harbr/tui/internal/ui/msgs"
)

type LogsModel struct {
	vp       viewport.Model
	lines    []models.LogLine
	service  int
	services []string
	follow   bool

	logCh    chan models.LogLine
	statusCh chan api.SSEStatus
	cancelFn context.CancelFunc

	offline bool
	backoff time.Duration

	tick int

	slug   string
	client *api.Client
}

func (m LogsModel) Init(slug string, services []string, client *api.Client) (LogsModel, tea.Cmd) {
	m.slug = slug
	m.client = client
	m.services = services
	if len(m.services) == 0 {
		m.services = []string{"app"}
	}
	m.follow = true
	m.lines = nil

	m.logCh = make(chan models.LogLine, 256)
	m.statusCh = make(chan api.SSEStatus, 16)

	ctx, cancel := context.WithCancel(context.Background())
	m.cancelFn = cancel

	streamURL := client.BaseURL() + "/api/apps/" + slug + "/logs/stream?tail=100"
	token := client.AccessToken()
	go func() {
		cctx := api.WithSSEStatus(ctx, func(st api.SSEStatus) {
			select {
			case m.statusCh <- st:
			default:
			}
		})
		_ = api.Connect(cctx, streamURL, token, m.logCh)
		close(m.logCh)
		close(m.statusCh)
	}()

	return m, nil
}

func (m LogsModel) Start() tea.Cmd {
	return tea.Batch(m.nextLineCmd(), m.nextStatusCmd())
}

func (m LogsModel) Stop() LogsModel {
	if m.cancelFn != nil {
		m.cancelFn()
		m.cancelFn = nil
	}
	return m
}

func (m LogsModel) nextLineCmd() tea.Cmd {
	ch := m.logCh
	return func() tea.Msg {
		line, ok := <-ch
		if !ok {
			return msgs.LogStreamClosedMsg{}
		}
		return msgs.LogLineMsg{Line: line}
	}
}

func (m LogsModel) nextStatusCmd() tea.Cmd {
	ch := m.statusCh
	return func() tea.Msg {
		st, ok := <-ch
		if !ok {
			return msgs.LogStreamClosedMsg{}
		}
		return msgs.LogStreamStatusMsg{Connected: st.Connected, Backoff: st.Backoff, Err: st.Err}
	}
}

func (m LogsModel) Update(msg tea.Msg) (LogsModel, tea.Cmd) {
	switch msg := msg.(type) {
	case msgs.TickMsg:
		m.tick++
		return m, nil
	case msgs.LogStreamClosedMsg:
		m.offline = true
		return m, nil
	case msgs.LogStreamStatusMsg:
		m.offline = !msg.Connected
		m.backoff = msg.Backoff
		return m, m.nextStatusCmd()
	case msgs.LogLineMsg:
		m.offline = false
		m.appendLine(msg.Line)
		return m, m.nextLineCmd()
	case tea.KeyMsg:
		s := msg.String()
		switch s {
		case "f":
			m.follow = !m.follow
			if m.follow {
				m.vp.GotoBottom()
			}
			return m, nil
		case "up", "k":
			m.follow = false
			m.vp.LineUp(1)
			return m, nil
		case "down", "j":
			m.vp.LineDown(1)
			return m, nil
		case "pgup":
			m.follow = false
			m.vp.ViewUp()
			return m, nil
		case "pgdn":
			m.vp.ViewDown()
			return m, nil
		case "g":
			m.follow = false
			m.vp.GotoTop()
			return m, nil
		case "G":
			m.follow = true
			m.vp.GotoBottom()
			return m, nil
		case "c":
			m.lines = nil
			m.vp.SetContent("")
			return m, nil
		case "1", "2", "3":
			idx := int(s[0] - '1')
			if idx >= 0 && idx < len(m.services) {
				m.service = idx
				m.vp.SetContent(m.renderLines())
				if m.follow {
					m.vp.GotoBottom()
				}
			}
			return m, nil
		}
	}

	var cmd tea.Cmd
	m.vp, cmd = m.vp.Update(msg)
	return m, cmd
}

func (m *LogsModel) ensureViewport(w, h int) {
	if w < 0 {
		w = 0
	}
	if h < 0 {
		h = 0
	}
	if m.vp.Width != w || m.vp.Height != h {
		m.vp = viewport.New(w, h)
		m.vp.Style = lipgloss.NewStyle().Background(styles.Bg)
		m.vp.SetContent(m.renderLines())
		if m.follow {
			m.vp.GotoBottom()
		}
	}
}

func (m *LogsModel) appendLine(line models.LogLine) {
	m.lines = append(m.lines, line)
	if len(m.lines) > 2000 {
		m.lines = m.lines[500:]
	}
	m.vp.SetContent(m.renderLines())
	if m.follow {
		m.vp.GotoBottom()
	}
}

func (m LogsModel) View(w, h int) string {
	if w <= 0 || h <= 0 {
		return ""
	}
	// Tabs + status line take 2 lines.
	tabsH := 2
	logH := h - tabsH
	if logH < 1 {
		logH = 1
	}
	m.ensureViewport(w, logH)

	tabs := m.renderTabs(w)
	status := m.renderStatus(w)
	return lipgloss.JoinVertical(lipgloss.Left, tabs, status, m.vp.View())
}

func (m LogsModel) renderTabs(w int) string {
	parts := make([]string, 0, len(m.services))
	for i, s := range m.services {
		st := lipgloss.NewStyle().Background(styles.Bg).Foreground(styles.Muted).Padding(0, 1)
		if i == m.service {
			st = st.Foreground(styles.FgBright).BorderBottom(true).BorderStyle(lipgloss.NormalBorder()).BorderForeground(styles.Cyan)
		}
		parts = append(parts, st.Render(s))
	}
	line := lipgloss.JoinHorizontal(lipgloss.Left, parts...)
	return lipgloss.NewStyle().Background(styles.Bg).Width(w).Render(line)
}

func (m LogsModel) renderStatus(w int) string {
	left := ""
	if m.offline {
		bo := m.backoff
		if bo == 0 {
			bo = 1 * time.Second
		}
		left = lipgloss.NewStyle().Foreground(styles.Dim).Background(styles.Bg).Render(fmt.Sprintf("○ disconnected · reconnecting in %s", bo))
	}

	f := "○ paused"
	col := styles.Dim
	if m.follow {
		f = "● following"
		col = styles.Green
	}
	right := lipgloss.NewStyle().Foreground(col).Background(styles.Bg).Render(f)

	gapW := w - lipgloss.Width(left) - lipgloss.Width(right)
	if gapW < 1 {
		gapW = 1
	}
	gap := lipgloss.NewStyle().Background(styles.Bg).Render(strings.Repeat(" ", gapW))
	return lipgloss.NewStyle().Background(styles.Bg).Width(w).Render(left + gap + right)
}

func (m LogsModel) renderLines() string {
	if len(m.lines) == 0 {
		return ""
	}
	service := m.services[m.service]
	rows := make([]string, 0, len(m.lines)+1)
	for _, l := range m.lines {
		if l.Service != "" && service != "" && l.Service != service {
			continue
		}
		rows = append(rows, renderLogRow(l))
	}
	if m.follow && m.tick%2 == 0 {
		rows = append(rows, lipgloss.NewStyle().Background(styles.Bg).Foreground(styles.Fg).Render(" "))
	}
	return strings.Join(rows, "\n")
}

func renderLogRow(l models.LogLine) string {
	ts := time.UnixMilli(l.Ts).Format("15:04:05")
	ts = lipgloss.NewStyle().Foreground(styles.Dim).Background(styles.Bg).Width(10).Render(ts)

	lvl := strings.ToUpper(l.Level)
	col := styles.Dim
	msgCol := styles.Fg
	switch strings.ToLower(l.Level) {
	case "info":
		col = styles.Cyan
	case "warn", "warning":
		col = styles.Amber
	case "erro", "error":
		col = styles.Red
		msgCol = styles.Red
	case "debg", "debug":
		col = styles.Dim
	}
	lvl = lipgloss.NewStyle().Foreground(col).Background(styles.Bg).Width(5).Render(lvl)
	msg := lipgloss.NewStyle().Foreground(msgCol).Background(styles.Bg).Render(" " + l.Message)
	return ts + " " + lvl + msg
}
