// Package simulator provides an interface for interacting with Apple's
// simulator devices via the simctl command line tool. It handles device
// discovery, runtime parsing, and state management.
package simulator

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"sort"
	"strings"

	"charm.land/lipgloss/v2"
)

// Device represents a single Apple simulator device.
// This mostly aligns with the JSON structure returned from simctl.
type Device struct {
	UDID                string `json:"udid"`
	Name                string `json:"name"`
	State               string `json:"state"`
	IsAvailable         bool   `json:"isAvailable"`
	DeviceTypeIndicator string `json:"deviceTypeIdentifier"`
	DataPath            string `json:"dataPath"`
	LogPath             string `json:"logPath"`
	LastBootedAt        string `json:"lastBootedAt"`
	Runtimes            []string
}

func (d Device) Title() string {
	runtimes := strings.Join(d.Runtimes, ", ")
	return fmt.Sprintf("%s %s %s", StateGlyph(d.State), d.Name, runtimes)
}

func (d Device) Description() string {
	return ""
}

func (d Device) FilterValue() string {
	return d.Name
}

var (
	shutdownStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("196")) // device shutdown status
	bootedStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("82"))  // device booted status
)

// stateGlyph parses the device's boot state and displays the appropriate
// glyph
func StateGlyph(state string) string {
	switch state {
	case "Booted":
		return bootedStyle.Render("●")
	case "Shutdown":
		return shutdownStyle.Render("○")
	default:
		return shutdownStyle.Render("◌")
	}
}

// deviceList represents a collection of Devices as returned by simctl.
type deviceList struct {
	Devices map[string][]Device `json:"devices"`
}

// parseRuntime parses a Device identifier isolating and returning the embedded runtime.
func parseRuntime(identifier string) string {
	parts := strings.Split(identifier, ".")
	if len(parts) == 0 {
		return identifier
	}

	last := parts[len(parts)-1]
	segments := strings.SplitN(last, "-", 2)
	if len(segments) != 2 {
		return identifier
	}

	platform := segments[0]
	version := strings.ReplaceAll(segments[1], "-", ".")

	return fmt.Sprintf("%s %s", platform, version)
}

// FetchDevices retrieves simulator device data from the system and returns it as a sorted slice of Devices.
func FetchDevices() ([]Device, error) {
	out, err := exec.Command("xcrun", "simctl", "list", "devices", "--json").Output()
	if err != nil {
		return nil, fmt.Errorf("Failed to run simctl: %w", err)
	}

	var list deviceList
	if err := json.Unmarshal(out, &list); err != nil {
		return nil, fmt.Errorf("Failed to parse simctl output: %w", err)
	}

	deviceMap := map[string]*Device{}
	for runtime, d := range list.Devices {
		for _, device := range d {
			if existing, ok := deviceMap[device.UDID]; ok {
				existing.Runtimes = append(existing.Runtimes, parseRuntime(runtime))
			} else {
				d := device
				d.Runtimes = []string{parseRuntime(runtime)}
				deviceMap[device.UDID] = &d
			}
		}
	}

	var devices []Device
	for _, d := range deviceMap {
		devices = append(devices, *d)
	}

	sort.Slice(devices, func(i, j int) bool {
		if devices[i].Name == devices[j].Name {
			return devices[i].Runtimes[0] < devices[j].Runtimes[0]
		}

		return devices[i].Name < devices[j].Name
	})

	return devices, nil
}
