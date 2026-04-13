package ui

import (
	"fmt"
	"strings"
	"time"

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

type tickMsg time.Time

func tickCmd() tea.Cmd {
	return tea.Tick(5*time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (m model) Init() tea.Cmd {
	return tea.Batch(fetchDevices, tickCmd())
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
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.devices)-1 {
				m.cursor++
			}
		case "tab":
			m.tab = (m.tab + 1) % 3
		}
	case tickMsg:
		return m, tea.Batch(fetchDevices, tickCmd())
	}

	return m, nil
}

func stateGlyph(state string) string {
	switch state {
	case "Booted":
		return bootedStyle.Render("●")
	case "Shutdown":
		return shutdownStyle.Render("○")
	default:
		return runtimeStyle.Render("◌")
	}
}

func (m model) View() tea.View {
	if m.loading {
		return tea.NewView("Loading simulator...")
	}

	if m.err != nil {
		return tea.NewView(fmt.Sprintf("Error: %v\n\nPress q to quit.", m.err))
	}

	list := ""
	for i, device := range m.devices {
		name := fmt.Sprintf("%s %s %s", stateGlyph(device.State), nameStyle.Render(device.Name), runtimeStyle.Render(strings.Join(device.Runtimes, ", ")))
		if i == m.cursor {
			list += selectedStyle.Render(name) + "\n"
		} else {
			list += name + "\n"
		}
	}

	selected := m.devices[m.cursor]

	tabs := []string{"Details", "Logs", "Apps"}
	tabBar := ""
	for i, t := range tabs {
		if tab(i) == m.tab {
			tabBar += selectedStyle.Render(" " + t + " ")
		} else {
			tabBar += " " + t + " "
		}
	}

	var content string
	switch m.tab {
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
