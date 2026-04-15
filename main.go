package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/moconnor/netrix/internal/tui"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: netrix <host>\n")
		fmt.Fprintf(os.Stderr, "  e.g. netrix 8.8.8.8\n")
		fmt.Fprintf(os.Stderr, "       netrix google.com\n")
		os.Exit(1)
	}

	target := os.Args[1]

	model, err := tui.NewModel(target)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	p := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
