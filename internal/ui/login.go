package ui

import (
	"context"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/harbr/tui/internal/api"
	"github.com/harbr/tui/internal/styles"
	"github.com/harbr/tui/internal/ui/msgs"
)

type loginFocus int

const (
	loginEmail loginFocus = iota
	loginPassword
	loginButton
)

type LoginModel struct {
	email      textinput.Model
	password   textinput.Model
	focus      loginFocus
	submitting bool
}

func NewLoginModel() LoginModel {
	em := textinput.New()
	em.Placeholder = "you@company.com"
	em.Prompt = ""
	em.CharLimit = 256

	pw := textinput.New()
	pw.Prompt = ""
	pw.CharLimit = 256
	pw.EchoMode = textinput.EchoPassword
	pw.EchoCharacter = '•'

	// Input styling comes from the surrounding box.
	em.TextStyle = lipgloss.NewStyle().Foreground(styles.FgBright).Background(styles.Bg3)
	pw.TextStyle = lipgloss.NewStyle().Foreground(styles.FgBright).Background(styles.Bg3)

	em.Focus()
	return LoginModel{email: em, password: pw, focus: loginEmail}
}

func (m LoginModel) Update(msg tea.Msg, baseURL string) (LoginModel, tea.Cmd) {
	if m.submitting {
		// Ignore input while submitting.
		if _, ok := msg.(msgs.LoginErrorMsg); ok {
			m.submitting = false
		}
		if _, ok := msg.(msgs.LoginSuccessMsg); ok {
			m.submitting = false
		}
	}

	switch msg := msg.(type) {
	case msgs.LoginErrorMsg, msgs.LoginSuccessMsg:
		return m, nil
	case tea.KeyMsg:
		s := msg.String()
		switch s {
		case "tab", "down", "j":
			m.focus = (m.focus + 1) % 3
			m.applyFocus()
			return m, nil
		case "shift+tab", "up", "k":
			m.focus = (m.focus + 2) % 3
			m.applyFocus()
			return m, nil
		case "enter":
			if m.focus != loginButton {
				// Let inputs handle enter.
				break
			}
			em := strings.TrimSpace(m.email.Value())
			pw := m.password.Value()
			if em == "" || pw == "" {
				return m, nil
			}
			m.submitting = true
			return m, func() tea.Msg {
				c := api.New(baseURL, api.Token{})
				err := c.Login(context.Background(), em, pw)
				if err != nil {
					return msgs.LoginErrorMsg{Err: err}
				}
				return msgs.LoginSuccessMsg{}
			}
		}
	}

	var cmd tea.Cmd
	if m.focus == loginEmail {
		m.email, cmd = m.email.Update(msg)
		return m, cmd
	}
	if m.focus == loginPassword {
		m.password, cmd = m.password.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m *LoginModel) applyFocus() {
	switch m.focus {
	case loginEmail:
		m.email.Focus()
		m.password.Blur()
	case loginPassword:
		m.email.Blur()
		m.password.Focus()
	default:
		m.email.Blur()
		m.password.Blur()
	}
}

func (m LoginModel) View(w, h int, tokenErr error) string {
	bg := styles.BodyFill.Width(w).Height(h)
	centerW := 34
	if centerW > w-8 {
		centerW = w - 8
	}

	logo := styles.LoginLogo.Render("[ harbr ]")
	title := styles.LoginTitle.Render("sign in")
	divider := styles.LoginDivider.Render("────")
	heading := lipgloss.JoinHorizontal(lipgloss.Left, divider, " ", title, " ", divider)

	emLabel := styles.TextMuted("email")
	pwLabel := styles.TextMuted("password")

	em := styles.InputBox.Width(centerW).Render(m.email.View())
	pw := styles.InputBox.Width(centerW).Render(m.password.View())
	btn := styles.Button.Render("sign in")
	btn = lipgloss.Place(centerW, 1, lipgloss.Center, lipgloss.Top, btn)

	errLine := ""
	if tokenErr != nil {
		errLine = styles.ErrText.Render("✕ " + tokenErr.Error())
	}

	form := lipgloss.JoinVertical(lipgloss.Left,
		lipgloss.Place(centerW, 1, lipgloss.Center, lipgloss.Top, logo),
		"",
		heading,
		"",
		emLabel,
		em,
		"",
		pwLabel,
		pw,
		"",
		btn,
		"",
		errLine,
		"",
		styles.TextDim("↑↓ / tab to move · enter to submit"),
	)

	placed := lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, form, lipgloss.WithWhitespaceBackground(styles.Bg))
	return bg.Render(placed)
}
