package config

import (
	"fmt"
	"gopkg.in/yaml.v3"
	"netconfig/internal/domain"
	"netconfig/internal/transport"
	"os"
)

type inventoryFile struct {
	Devices []deviceConfig `yaml:"devices"`
}

type deviceConfig struct {
	ID            string `yaml:"id"`
	Hostname      string `yaml:"hostname"`
	Address       string `yaml:"address"`
	Vendor        string `yaml:"vendor"`
	Model         string `yaml:"model"`
	Profile       string `yaml:"profile"`
	Transport     string `yaml:"transport"`
	Port          int    `yaml:"port"`
	Username      string `yaml:"username"`
	PasswordEnv   string `yaml:"password_env"`
	HostKeyPolicy string `yaml:"host_key_policy"`
}

func LoadInventory(path string) ([]domain.Device, map[string]transport.Target, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}
	var file inventoryFile
	if err := yaml.Unmarshal(data, &file); err != nil {
		return nil, nil, fmt.Errorf("decode inventory: %w", err)
	}
	devices := make([]domain.Device, 0, len(file.Devices))
	targets := map[string]transport.Target{}
	seen := map[string]bool{}
	for _, item := range file.Devices {
		if item.ID == "" || item.Address == "" || item.Profile == "" || seen[item.ID] {
			return nil, nil, fmt.Errorf("invalid or duplicate device %q", item.ID)
		}
		seen[item.ID] = true
		if item.Transport != "ssh" && item.Transport != "telnet" {
			return nil, nil, fmt.Errorf("device %q has unsupported transport %q", item.ID, item.Transport)
		}
		if item.Port <= 0 || item.Port > 65535 {
			return nil, nil, fmt.Errorf("device %q has invalid port", item.ID)
		}
		password, ok := os.LookupEnv(item.PasswordEnv)
		if item.PasswordEnv == "" || !ok {
			return nil, nil, fmt.Errorf("device %q password environment variable is not set", item.ID)
		}
		if item.Transport == "ssh" && item.HostKeyPolicy != "insecure" {
			return nil, nil, fmt.Errorf("device %q requires an SSH host key policy", item.ID)
		}
		devices = append(devices, domain.Device{ID: item.ID, Hostname: item.Hostname, Address: item.Address, Vendor: item.Vendor, Model: item.Model, ProfileName: item.Profile})
		targets[item.ID] = transport.Target{Method: item.Transport, Address: item.Address, Port: item.Port, Username: item.Username, Password: password, HostKey: item.HostKeyPolicy}
	}
	return devices, targets, nil
}
