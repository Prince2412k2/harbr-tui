package screens

import (
	"context"
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/harbr/tui/internal/api"
	"github.com/harbr/tui/internal/models"
	"github.com/harbr/tui/internal/styles"
	"github.com/harbr/tui/internal/ui/components"
	"github.com/harbr/tui/internal/ui/msgs"
	"github.com/harbr/tui/internal/ui/views"
)

type Pane int

const (
	PaneSidebar Pane = iota
	PaneContent
)

type ContentView int

const (
	ViewSummary ContentView = iota
	ViewLogs
	ViewEnv
)

type AppsModel struct {
	ctx context.Context

	client      *api.Client
	defaultSlug string

	apps    []models.App
	cursor  int
	pane    Pane
	view    ContentView
	loading bool
	err     error

	detailLoading bool
	detailErr     error
	detail        *api.AppDetail

	logView views.LogsModel
	envView views.EnvModel

	width, height int
}

func NewAppsModel(ctx context.Context, client *api.Client, defaultSlug string) AppsModel {
	return AppsModel{
		ctx:         ctx,
		client:      client,
		defaultSlug: defaultSlug,
		pane:        PaneSidebar,
		view:        ViewSummary,
		loading:     true,
	}
}

func (m AppsModel) Init() tea.Cmd {
	return fetchApps(m.client)
}

func (m AppsModel) ActiveView() ContentView {
	return m.view
}

func (m AppsModel) selected() *models.App {
	if m.cursor < 0 || m.cursor >= len(m.apps) {
		return nil
	}
	a := m.apps[m.cursor]
	return &a
}

func (m AppsModel) Update(msg tea.Msg) (AppsModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil

	case msgs.AppsLoadedMsg:
		m.loading = false
		m.err = msg.Err
		if msg.Err == nil {
			m.apps = msg.Apps
			m.cursor = 0
			if m.defaultSlug != "" {
				for i := range m.apps {
					if m.apps[i].Slug == m.defaultSlug {
						m.cursor = i
						break
					}
				}
			}
		}
		return m, m.fetchSelectedDetailCmd()

	case msgs.TickMsg:
		// Forward to active view for cursor blink.
		if m.view == ViewLogs {
			var cmd tea.Cmd
			m.logView, cmd = m.logView.Update(msg)
			return m, cmd
		}
		return m, nil

	case msgs.PollMsg:
		if m.view == ViewSummary {
			return m, fetchApps(m.client)
		}
		return m, nil

	case views.AppDetailLoadedMsg:
		m.detailLoading = false
		m.detailErr = msg.Err
		m.detail = msg.Detail
		return m, nil
	}

	// Delegate to logs/env view models.
	if m.view == ViewLogs {
		var cmd tea.Cmd
		m.logView, cmd = m.logView.Update(msg)
		if km, ok := msg.(tea.KeyMsg); ok {
			s := km.String()
			if s == "esc" || s == "left" {
				m.view = ViewSummary
				m.logView = m.logView.Stop()
				return m, nil
			}
		}
		return m, cmd
	}
	if m.view == ViewEnv {
		var cmd tea.Cmd
		m.envView, cmd = m.envView.Update(msg)
		if km, ok := msg.(tea.KeyMsg); ok {
			s := km.String()
			if s == "esc" || s == "left" {
				m.view = ViewSummary
				return m, nil
			}
		}
		return m, cmd
	}

	switch msg := msg.(type) {
	case tea.KeyMsg:
		s := msg.String()
		switch s {
		case "up", "k":
			if m.pane == PaneSidebar && m.cursor > 0 {
				m.cursor--
				return m, m.fetchSelectedDetailCmd()
			}
		case "down", "j":
			if m.pane == PaneSidebar && m.cursor < len(m.apps)-1 {
				m.cursor++
				return m, m.fetchSelectedDetailCmd()
			}
		case "enter", "right":
			if m.pane == PaneSidebar {
				m.pane = PaneContent
				m.view = ViewSummary
				return m, m.fetchSelectedDetailCmd()
			}
		case "esc", "left", "h":
			m.pane = PaneSidebar
			m.view = ViewSummary
			return m, nil
		case "L":
			app := m.selected()
			if app == nil {
				return m, nil
			}
			services := m.servicesForSelected()
			m.view = ViewLogs
			m.pane = PaneContent
			m.logView, _ = m.logView.Init(app.Slug, services, m.client)
			return m, m.logView.Start()
		case "e":
			app := m.selected()
			if app == nil {
				return m, nil
			}
			m.view = ViewEnv
			m.pane = PaneContent
			m.envView = views.NewEnvModel(m.client, app.Slug)
			return m, m.envView.Init()
		case "r":
			app := m.selected()
			if app == nil {
				return m, nil
			}
			return m, func() tea.Msg {
				err := m.client.TriggerDeploy(context.Background(), app.Slug)
				return msgs.DeployTriggeredMsg{Err: err}
			}
		case "s":
			app := m.selected()
			if app == nil {
				return m, nil
			}
			running := strings.ToLower(app.Status) == "running"
			return m, func() tea.Msg {
				err := m.client.ToggleStartStop(context.Background(), app.Slug, running)
				return msgs.APIErrorMsg{Err: err}
			}
		}
	}

	return m, nil
}

func fetchApps(client *api.Client) tea.Cmd {
	return func() tea.Msg {
		apps, err := client.ListApps(context.Background())
		return msgs.AppsLoadedMsg{Apps: apps, Err: err}
	}
}

func (m AppsModel) fetchSelectedDetailCmd() tea.Cmd {
	app := m.selected()
	if app == nil {
		return nil
	}
	m.detailLoading = true
	m.detailErr = nil
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		detail, err := m.client.GetApp(ctx, app.Slug)
		return views.AppDetailLoadedMsg{Slug: app.Slug, Detail: detail, Err: err}
	}
}

func (m AppsModel) servicesForSelected() []string {
	if m.detail == nil {
		return nil
	}
	services := make([]string, 0, len(m.detail.Services))
	for _, s := range m.detail.Services {
		if s.Name != "" {
			services = append(services, s.Name)
		}
	}
	if len(services) == 0 {
		services = []string{"app"}
	}
	return services
}

func (m AppsModel) View(w, h int) string {
	sw := styles.SidebarWidth
	cw := w - sw
	if cw < 0 {
		cw = 0
	}
	sidebar := m.renderSidebar(sw, h)
	content := m.renderContent(cw, h)
	return lipgloss.JoinHorizontal(lipgloss.Top, sidebar, content)
}

func (m AppsModel) renderSidebar(w, h int) string {
	head := styles.SectionHead.Width(w).Render("apps")
	lines := []string{head}

	if m.loading {
		lines = append(lines, styles.TextDim("loading…"))
		body := strings.Join(lines, "\n")
		return styles.Sidebar.Height(h).Render(body)
	}
	if m.err != nil {
		lines = append(lines,
			styles.ErrText.Render("✕ failed to load apps"),
			styles.TextMuted(m.err.Error()),
			styles.TextMuted("r to retry"),
		)
		body := strings.Join(lines, "\n")
		return styles.Sidebar.Height(h).Render(body)
	}
	if len(m.apps) == 0 {
		lines = append(lines, styles.TextMuted("no apps yet"))
		body := strings.Join(lines, "\n")
		return styles.Sidebar.Height(h).Render(body)
	}

	for i := range m.apps {
		app := m.apps[i]
		selected := i == m.cursor
		name := fmt.Sprintf("%s %s", components.StatusDot(app.Status), app.Slug)
		sub := app.RepoURL
		if sub == "" {
			sub = app.RepoBranch
		}
		if len(sub) > w-4 {
			sub = sub[:w-7] + "…"
		}

		var row string
		if selected {
			row = lipgloss.JoinVertical(lipgloss.Left,
				styles.RowSelected.Width(w).Render(name),
				styles.RowSelectedSub.Width(w).Render("  "+sub),
				lipgloss.NewStyle().Background(styles.Sel).BorderBottom(true).BorderStyle(lipgloss.NormalBorder()).BorderForeground(styles.Line).Width(w).Render(""),
			)
		} else {
			row = lipgloss.JoinVertical(lipgloss.Left,
				styles.RowNormal.Width(w).Render(name),
				styles.RowSub.Width(w).Render("  "+sub),
				lipgloss.NewStyle().Background(styles.Bg).BorderBottom(true).BorderStyle(lipgloss.NormalBorder()).BorderForeground(styles.Line).Width(w).Render(""),
			)
		}
		lines = append(lines, row)
	}

	body := strings.Join(lines, "\n")
	return styles.Sidebar.Height(h).Render(body)
}

func (m AppsModel) renderContent(w, h int) string {
	if w <= 0 {
		return ""
	}
	app := m.selected()
	if app == nil {
		return styles.Pane.Width(w).Height(h).Render("")
	}

	if m.view == ViewLogs {
		return m.logView.View(w, h)
	}
	if m.view == ViewEnv {
		return m.envView.View(w, h)
	}

	return views.RenderAppSummary(w, h, *app, m.detail, m.detailLoading, m.detailErr)
}
