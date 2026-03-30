package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/harbr/tui/internal/config"
	"github.com/harbr/tui/internal/ui"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "harbr tui config error: %v\n", err)
		os.Exit(1)
	}

	p := tea.NewProgram(
		ui.New(cfg, nil),
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
	)

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "harbr tui error: %v\n", err)
		os.Exit(1)
	}
}
