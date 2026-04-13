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

type tab int

const (
	tabDetails tab = iota
	tabLogs
	tabApps
)

type model struct {
	devices []simulator.Device
	loading bool
	err     error
	cursor  int
	tab     tab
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
	panelStyle    = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			Padding(0, 1)

	selectedStyle = lipgloss.NewStyle().
			Background(lipgloss.Color("62")).
			Bold(true)
)

func (m model) Init() tea.Cmd {
	return fetchDevices
}

func fetchDevices() tea.Msg {
	devices, err := simulator.ListDevices()
	return devicesLoadedMsg{devices: devices, err: err}
}

func (model model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case devicesLoadedMsg:
		if msg.err != nil {
			model.err = msg.err
		} else {
			model.devices = msg.devices
		}
		model.loading = false
		return model, nil
	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return model, tea.Quit
		case "up", "k":
			if model.cursor > 0 {
				model.cursor--
			}
		case "down", "j":
			if model.cursor < len(model.devices)-1 {
				model.cursor++
			}
		case "tab":
			model.tab = (model.tab + 1) % 3
		}
	}

	return model, nil
}

func (model model) View() tea.View {
	if model.loading {
		return tea.NewView("Loading simulator...")
	}

	if model.err != nil {
		return tea.NewView(fmt.Sprintf("Error: %v\n\nPress q to quit.", model.err))
	}

	list := ""
	for i, device := range model.devices {
		name := fmt.Sprintf("%s %s", nameStyle.Render(device.Name), runtimeStyle.Render(strings.Join(device.Runtimes, ", ")))
		if i == model.cursor {
			list += selectedStyle.Render(name) + "\n"
		} else {
			list += name + "\n"
		}
	}

	selected := model.devices[model.cursor]

	tabs := []string{"Details", "Logs", "Apps"}
	tabBar := ""
	for i, t := range tabs {
		if tab(i) == model.tab {
			tabBar += selectedStyle.Render(" " + t + " ")
		} else {
			tabBar += " " + t + " "
		}
	}

	var content string
	switch model.tab {
	case tabDetails:
		content = fmt.Sprintf(
			"Name: %s\nUDID: %s\nState: %s\nRuntime: %s\n",
			selected.Name,
			selected.UDID,
			selected.State,
			strings.Join(selected.Runtimes, ", "),
		)
	case tabLogs:
		content = "Logs coming soon..."
	case tabApps:
		content = "Apps coming soon..."
	}

	detail := tabBar + "\n\n" + content

	title := nameStyle.PaddingRight(2).Render("GROUNDCTL")
	version := runtimeStyle.Render("v0.0.1")
	titlePanel := panelStyle.Width(100).Render(lipgloss.JoinHorizontal(lipgloss.Center, title, version))

	left := panelStyle.Width(50).Render(list)
	right := panelStyle.Width(50).Render(detail)
	bodyPanel := lipgloss.JoinHorizontal(lipgloss.Top, left, right)

	layout := lipgloss.JoinVertical(lipgloss.Top, titlePanel, bodyPanel)

	return tea.NewView(layout + "\n\nPress q to quit.")
}
