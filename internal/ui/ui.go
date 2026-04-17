// Package ui manages the models, views, and IO including
// device list rendering, detail panels, and navigation.
package ui

import (
	"fmt"
	"strings"
	"time"

	"charm.land/bubbles/v2/list"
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
	ready  bool
	err    error
	tab    tab
	width  int
	height int
	list   list.Model
}

// NewModel returns a new model with an intitial state
func NewModel() model {
	delegate := list.NewDefaultDelegate()
	delegate.SetHeight(1)
	delegate.SetSpacing(0)
	delegate.ShowDescription = false
	delegate.Styles.SelectedTitle = lipgloss.NewStyle().
		Background(lipgloss.Color("62")).
		Foreground(lipgloss.Color("15")).
		Bold(true)
	delegate.Styles.SelectedDesc = lipgloss.NewStyle().
		Background(lipgloss.Color("62")).
		Foreground(lipgloss.Color("240"))
	delegate.Styles.NormalTitle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("255"))
	delegate.Styles.NormalDesc = lipgloss.NewStyle().
		Foreground(lipgloss.Color("240"))

	l := list.New([]list.Item{}, delegate, 0, 0)
	l.Title = "Devices"
	l.Styles.Title = lipgloss.NewStyle().
		Foreground(lipgloss.Color("99")).
		Bold(true).
		Padding(0, 0)
	l.Styles.TitleBar = lipgloss.NewStyle().
		Padding(0)

	l.Styles.StatusBar = lipgloss.NewStyle().
		Foreground(lipgloss.Color("240")).
		Padding(0).
		PaddingBottom(1)

	l.Styles.HelpStyle = lipgloss.NewStyle().Padding(0).PaddingTop(1)

	l.SetShowPagination(false)

	return model{
		list: l,
	}
}

// Styles used for rendering the UI.
var (
	nameStyle    = lipgloss.NewStyle().Bold(true)                        // device name in the device list
	runtimeStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("240")) // runtime name in the device list
	panelStyle   = lipgloss.NewStyle().                                  // panel styling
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
	var (
		cmd  tea.Cmd
		cmds []tea.Cmd
	)

	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "tab":
			m.tab = (m.tab + 1) % 3
		}
	case devicesLoadedMsg:
		if msg.err != nil {
			m.err = msg.err
		} else {
			items := make([]list.Item, len(msg.devices))
			for i, d := range msg.devices {
				items[i] = d
			}
			m.list.SetItems(items)
		}
	case tickMsg:
		cmds = append(cmds, tea.Batch(fetchDevices, tickCmd()))
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.list.SetSize(m.width, m.height/3)
		m.ready = true
	}

	m.list, cmd = m.list.Update(msg)
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}

// renderScrollbar renders a scrollbar. Go figure.
func renderScrollbar(index, total, height int) string {
	if total <= height {
		return strings.Repeat(" \n", height)
	}

	thumbSize := max(1, height*height/total)
	thumbPos := (index * (height - thumbSize)) / (total - 1)

	bar := ""
	for i := 0; i < height; i++ {
		if i >= thumbPos && i < thumbPos+thumbSize {
			bar += "█\n"
		} else {
			bar += "│\n"
		}
	}
	return bar
}

// View draws the UI based on the latest state
func (m model) View() tea.View {
	if !m.ready {
		return tea.NewView("Reticulating splines...")
	}

	if m.err != nil {
		return tea.NewView(fmt.Sprintf("Error: %v\n\nPress q to quit.", m.err))
	}

	tabs := []string{"Details", "Logs", "Apps"}
	tabBar := ""
	for i, t := range tabs {
		if tab(i) == m.tab {
			tabBar += selectedStyle.Render(" " + t + " ")
		} else {
			tabBar += " " + t + " "
		}
	}

	var detail string
	if item := m.list.SelectedItem(); item != nil {
		selected := item.(simulator.Device)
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

		detail = tabBar + "\n\n" + content
	}

	title := titleStyle.PaddingRight(2).Render("GROUNDCTL")
	version := titleStyle.Render("v0.0.1")
	titlePanel := titleStyle.Width(m.width).Padding(0, 1).Render(
		lipgloss.JoinHorizontal(lipgloss.Center, title, version),
	)

	scrollbar := renderScrollbar(
		m.list.Index(),
		len(m.list.Items()),
		m.height/3,
	)
	listView := m.list.View()
	spacer := strings.Repeat(" ", m.width-lipgloss.Width(listView)-lipgloss.Width(scrollbar)-4)
	topContent := lipgloss.JoinHorizontal(
		lipgloss.Top,
		listView,
		spacer,
		scrollbar,
	)
	top := panelStyle.Width(m.width).Render(topContent)
	bottom := panelStyle.Width(m.width).Render(detail)
	bodyPanel := lipgloss.JoinVertical(lipgloss.Left, top, bottom)

	layout := lipgloss.JoinVertical(lipgloss.Left, titlePanel, bodyPanel)

	v := tea.NewView(layout)
	v.AltScreen = true
	return v
}
