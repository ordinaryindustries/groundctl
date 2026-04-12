package main

import (
	"fmt"
	"os"

	// tea "charm.land/bubbletea/v2"
	// ui "gitlab.com/ordinaryindustries/groundctl/internal/ui"
	simulator "gitlab.com/ordinaryindustries/groundctl/internal/simulator"
)


func main() {
	// p := tea.NewProgram(ui.NewModel())
	// if _, err := p.Run(); err != nil {
	// 	fmt.Println("Error running program:", err)
	// 	os.Exit(1)
	// }
	devices, err := simulator.ListDevices()
	if err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}

	for _, d := range devices {
		fmt.Println(d.Name, d.State)
	}
}
