package ui

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"gitlab.com/ordinaryindustries/groundctl/internal/simulator"
)

type devicesLoadedMsg struct {
	devices []simulator.Device
	err     error
}

type model struct {
	devices []simulator.Device
	loading bool
	err     error
}

func NewModel() model {
	return model{
		loading: true,
	}
}

func (m model) Init() tea.Cmd {
	return fetchDevices
}

func fetchDevices() tea.Msg {
	devices, err := simulator.ListDevices()
	return devicesLoadedMsg{devices: devices, err: err}
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case devicesLoadedMsg:
		if msg.err != nil {
			m.err = msg.err
		} else {
			m.devices = msg.devices
		}
		m.loading = false
		return m, nil
	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}

	return m, nil
}

func (m model) View() tea.View {
	if m.loading {
		return tea.NewView("Loading simulator...")
	}

	if m.err != nil {
		return tea.NewView(fmt.Sprintf("Error: %v\n\nPress q to quit.", m.err))
	}

	s := "Ground Control\n\n"
	for _, d := range m.devices {
		s += fmt.Sprintf("%s - %s\n", d.Name, d.State)
	}
	s += "\nPress q to quit."

	return tea.NewView(s)
}
