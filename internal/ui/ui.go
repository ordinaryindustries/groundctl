// Package ui manages the models, views, and IO including
// device list rendering, detail panels, and navigation.
package ui

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"gitlab.com/ordinaryindustries/groundctl/internal/simulator"
)

// devicesLoadedMsg is sent when the device list has been loaded from simctl.
// It contains either a slice of Devices or an error if the fetch failed.
type devicesLoadedMsg struct {
	devices []simulator.Device
	err     error
}

// tab represents the currently active tab in the detail view
type tab int

const (
	// tabDetails shows the device details tab
	tabDetails tab = iota
	// tabLogs shows the device logs
	tabLogs
	// tabApps shows the installed apps on the device
	tabApps
)

// model represents the data model that drives the UI
type model struct {
	devices []simulator.Device
	loading bool
	err     error
	cursor  int
	tab     tab
	width   int
	height  int
}

// NewModel returns a new model with an intitial state
func NewModel() model {
	return model{
		loading: true,
	}
}

// Styles used for rendering the UI.
var (
	nameStyle     = lipgloss.NewStyle().Bold(true)                        // device name in the device list
	runtimeStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("240")) // runtime name in the device list
	shutdownStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("196")) // device shutdown status
	bootedStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("82"))  // device booted status
	panelStyle    = lipgloss.NewStyle().                                  // panel styling
			Border(lipgloss.RoundedBorder()).
			Padding(0, 1)
	titleStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("15")).Background(lipgloss.Color("99"))

	selectedStyle = lipgloss.NewStyle(). // selected item
			Background(lipgloss.Color("62")).
			Bold(true)
)

// tickMsg is sent on a recurring interval to trigger a device list refresh
type tickMsg time.Time

// tickCmd returns a command that fires a tickMsg on an interval
// triggering a device list refresh
func tickCmd() tea.Cmd {
	return tea.Tick(5*time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

// Init starts the initial device fetch and begins the refresh ticker
func (m model) Init() tea.Cmd {
	return tea.Batch(fetchDevices, tickCmd())
}

// fetchDevices is called on an interval to periodically refresh the
// device list. It turns a devicesLoadedMsg to signal the UI to update.
func fetchDevices() tea.Msg {
	devices, err := simulator.FetchDevices()
	return devicesLoadedMsg{devices: devices, err: err}
}

// Update updates the app model based on messages triggered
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

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil
	}

	return m, nil
}

// stateGlyph parses the device's boot state and displays the appropriate
// glyph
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

// View draws the UI based on the latest state
func (m model) View() tea.View {
	if m.width == 0 {
		return tea.NewView("Loading...")
	}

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

	title := titleStyle.PaddingRight(2).Render("GROUNDCTL")
	version := titleStyle.Render("v0.0.1")
	titlePanel := titleStyle.Width(m.width).Padding(0, 1).Render(
		lipgloss.JoinHorizontal(lipgloss.Center, title, version),
	)

	left := panelStyle.Width(m.width).Render(list)
	right := panelStyle.Width(m.width).Render(detail)
	bodyPanel := lipgloss.JoinVertical(lipgloss.Top, left, right)

	layout := lipgloss.JoinVertical(lipgloss.Top, titlePanel, bodyPanel)

	return tea.NewView(layout + "\n\nPress q to quit.")
}
