package ui

import (
	"context"
	"fmt"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/harbr/tui/internal/api"
	"github.com/harbr/tui/internal/config"
	"github.com/harbr/tui/internal/styles"
	"github.com/harbr/tui/internal/ui/msgs"
	"github.com/harbr/tui/internal/ui/screens"
)

type Screen int

const (
	ScreenApps Screen = iota
	ScreenQueue
	ScreenDomains
)

type Model struct {
	width, height int
	screen        Screen
	agentOnline   bool
	tick          int

	cfg *config.Config

	api      *api.Client
	tokenErr error

	// login
	login LoginModel

	appsScreen    screens.AppsModel
	queueScreen   screens.QueueModel
	domainsScreen screens.DomainsModel

	// lifecycle
	ctx    context.Context
	cancel context.CancelFunc

	showHelp bool
}

func New(cfg *config.Config, apiClient *api.Client) Model {
	ctx, cancel := context.WithCancel(context.Background())
	m := Model{
		cfg:         cfg,
		screen:      ScreenApps,
		agentOnline: true,
		login:       NewLoginModel(),
		ctx:         ctx,
		cancel:      cancel,
		api:         apiClient,
	}
	if apiClient != nil {
		m.appsScreen = screens.NewAppsModel(m.ctx, m.api, m.cfg.DefaultApp)
		m.queueScreen = screens.NewQueueModel(m.api)
		m.domainsScreen = screens.NewDomainsModel(m.api)
	}
	return m
}

func (m Model) Init() tea.Cmd {
	if m.api != nil {
		return tea.Batch(tickCmd(), pollCmd(), m.appsScreen.Init(), m.queueScreen.Init(), m.domainsScreen.Init())
	}
	return tea.Batch(
		tickCmd(),
		pollCmd(),
		m.initAuthCmd(),
	)
}

func tickCmd() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg { return msgs.TickMsg(t) })
}

func pollCmd() tea.Cmd {
	return tea.Tick(5*time.Second, func(t time.Time) tea.Msg { return msgs.PollMsg(t) })
}

func (m Model) initAuthCmd() tea.Cmd {
	return func() tea.Msg {
		client, err := api.NewFromDisk(m.cfg.BaseURL)
		if err != nil {
			return msgs.LoginErrorMsg{Err: err}
		}
		if client == nil {
			return msgs.LoginErrorMsg{Err: nil}
		}
		return apiReadyMsg{Client: client}
	}
}

type apiReadyMsg struct{ Client *api.Client }

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		// forward resize
		m.appsScreen, _ = m.appsScreen.Update(msg)
		m.queueScreen, _ = m.queueScreen.Update(msg)
		m.domainsScreen, _ = m.domainsScreen.Update(msg)
		return m, nil

	case msgs.TickMsg:
		m.tick++
		// forward to screens for animations
		m.appsScreen, _ = m.appsScreen.Update(msg)
		m.queueScreen, _ = m.queueScreen.Update(msg)
		return m, tickCmd()

	case msgs.PollMsg:
		if m.api != nil {
			// refresh active screen
			switch m.screen {
			case ScreenApps:
				m.appsScreen, _ = m.appsScreen.Update(msg)
			case ScreenQueue:
				m.queueScreen, _ = m.queueScreen.Update(msg)
			case ScreenDomains:
				m.domainsScreen, _ = m.domainsScreen.Update(msg)
			}
		}
		return m, pollCmd()

	case apiReadyMsg:
		m.api = msg.Client
		m.appsScreen = screens.NewAppsModel(m.ctx, m.api, m.cfg.DefaultApp)
		m.queueScreen = screens.NewQueueModel(m.api)
		m.domainsScreen = screens.NewDomainsModel(m.api)
		return m, tea.Batch(m.appsScreen.Init(), m.queueScreen.Init(), m.domainsScreen.Init())

	case msgs.LoginSuccessMsg:
		client, err := api.NewFromDisk(m.cfg.BaseURL)
		if err != nil {
			m.tokenErr = err
			return m, nil
		}
		m.api = client
		m.appsScreen = screens.NewAppsModel(m.ctx, m.api, m.cfg.DefaultApp)
		m.queueScreen = screens.NewQueueModel(m.api)
		m.domainsScreen = screens.NewDomainsModel(m.api)
		return m, tea.Batch(m.appsScreen.Init(), m.queueScreen.Init(), m.domainsScreen.Init())

	case msgs.LoginErrorMsg:
		m.tokenErr = msg.Err
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			m.cancel()
			return m, tea.Quit
		case "?":
			m.showHelp = !m.showHelp
			return m, nil
		case "tab":
			m.screen = (m.screen + 1) % 3
			return m, nil
		case "1":
			m.screen = ScreenApps
			return m, nil
		case "2":
			m.screen = ScreenQueue
			return m, nil
		case "3":
			m.screen = ScreenDomains
			return m, nil
		}
	}

	// If not authenticated, only update login.
	if m.api == nil {
		var cmd tea.Cmd
		m.login, cmd = m.login.Update(msg, m.cfg.BaseURL)
		return m, cmd
	}

	// Delegate to active screen.
	switch m.screen {
	case ScreenApps:
		var cmd tea.Cmd
		m.appsScreen, cmd = m.appsScreen.Update(msg)
		return m, cmd
	case ScreenQueue:
		var cmd tea.Cmd
		m.queueScreen, cmd = m.queueScreen.Update(msg)
		return m, cmd
	case ScreenDomains:
		var cmd tea.Cmd
		m.domainsScreen, cmd = m.domainsScreen.Update(msg)
		return m, cmd
	default:
		return m, nil
	}
}

func (m Model) View() string {
	if m.width == 0 {
		return ""
	}
	if m.width < 80 || m.height < 24 {
		return lipgloss.NewStyle().Foreground(styles.Amber).Padding(2, 4).Render(
			"terminal too small\nminimum 80×24\ncurrent: " + fmt.Sprintf("%d×%d", m.width, m.height),
		)
	}

	top := RenderTopBar(m.width, m.screen, m.agentOnline)
	strip := RenderKeyStrip(m.width, m.screen, m.api != nil, m.appsScreen.ActiveView())
	bodyH := m.height - lipgloss.Height(top) - lipgloss.Height(strip)

	body := ""
	if m.api == nil {
		body = m.login.View(m.width, bodyH, m.tokenErr)
	} else {
		switch m.screen {
		case ScreenApps:
			body = m.appsScreen.View(m.width, bodyH)
		case ScreenQueue:
			body = m.queueScreen.View(m.width, bodyH)
		case ScreenDomains:
			body = m.domainsScreen.View(m.width, bodyH)
		}
	}

	out := lipgloss.JoinVertical(lipgloss.Left, top, body, strip)
	if m.showHelp {
		out = RenderHelpOverlay(m.width, m.height, out)
	}
	return out
}
