package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/harbr/tui/internal/config"
)

func TestRenderDoesNotPanic(t *testing.T) {
	m := New(config.Defaults(), nil)
	m2, _ := m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	_ = m2.(Model).View()
}
