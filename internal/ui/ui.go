package ui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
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

var (
	nameStyle     = lipgloss.NewStyle().Bold(true)
	runtimeStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
	shutdownStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
	bootedStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("82"))
)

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
		state := shutdownStyle.Render(d.State)
		if d.State == "Booted" {
			state = bootedStyle.Render(d.State)
		}
		s += fmt.Sprintf(
			"%s - %v - %s\n",
			nameStyle.Render(d.Name),
			runtimeStyle.Render(strings.Join(d.Runtimes, ", ")),
			state,
		)
	}
	s += "\nPress q to quit."

	return tea.NewView(s)
}
