package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	ui "gitlab.com/ordinaryindustries/groundctl/internal/ui"
)


func main() {
	p := tea.NewProgram(ui.NewModel())
	if _, err := p.Run(); err != nil {
		fmt.Println("Error running program:", err)
		os.Exit(1)
	}
}
