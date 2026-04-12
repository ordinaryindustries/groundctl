package ui

import (
	tea "charm.land/bubbletea/v2"
)

type model struct {}

func NewModel() model {
	return model{}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}
	
	return m, nil
}

func (m model) View() tea.View {
	return tea.NewView("Ground Control\n\nPress q to Quit.")
}
