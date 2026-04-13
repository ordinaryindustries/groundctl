package simulator

import (
	"encoding/json"
	"fmt"
	"os/exec"
)

type Device struct {
	UDID                string `json:"udid"`
	Name                string `json:"name"`
	State               string `json:"state"`
	IsAvailable         bool   `json:"isAvailable"`
	DeviceTypeIndicator string `json:"deviceTypeIdentifier"`
	DataPath            string `json:"dataPath"`
	LogPath             string `json:"logPath"`
}

type deviceList struct {
	Devices map[string][]Device `json:"devices"`
}

func ListDevices() ([]Device, error) {
	out, err := exec.Command("xcrun", "simctl", "list", "devices", "--json").Output()
	if err != nil {
		return nil, fmt.Errorf("failed to run simctl: %w", err)
	}

	var list deviceList
	if err := json.Unmarshal(out, &list); err != nil {
		return nil, fmt.Errorf("failed to parse simctl output: %w", err)
	}

	var devices []Device
	for _, d := range list.Devices {
		devices = append(devices, d...)
	}

	return devices, nil
}
