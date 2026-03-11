package main

import (
	"flag"
	"fmt"
	"os"

	"generals.run/internal/tui"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	server := flag.String("server", "localhost:8080", "server address")
	flag.Parse()

	app := tui.NewApp(*server)
	p := tea.NewProgram(app, tea.WithAltScreen(), tea.WithMouseCellMotion())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
