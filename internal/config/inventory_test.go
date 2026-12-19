package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadInventory(t *testing.T) {
	t.Setenv("CHR_TEST_PASSWORD", "test-password")
	path := filepath.Join(t.TempDir(), "devices.yaml")
	content := `devices:
  - id: chr-1
    hostname: chr-lab
    address: 192.0.2.20
    vendor: MikroTik
    model: CHR
    profile: mikrotik
    transport: ssh
    port: 22
    username: admin
    password_env: CHR_TEST_PASSWORD
    host_key_policy: insecure
`
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	devices, targets, err := LoadInventory(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(devices) != 1 || devices[0].ID != "chr-1" || devices[0].ProfileName != "mikrotik" {
		t.Fatalf("unexpected devices: %#v", devices)
	}
	target := targets["chr-1"]
	if target.Address != "192.0.2.20" || target.Port != 22 || target.Password != "test-password" || target.HostKey != "insecure" {
		t.Fatalf("unexpected target: %#v", target)
	}
}

func TestLoadInventoryRejectsMissingPasswordEnv(t *testing.T) {
	path := filepath.Join(t.TempDir(), "devices.yaml")
	content := `devices:
  - {id: chr-1, address: 192.0.2.20, profile: mikrotik, transport: ssh, port: 22, username: admin, password_env: MISSING_PASSWORD, host_key_policy: insecure}
`
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := LoadInventory(path); err == nil {
		t.Fatal("expected missing password environment error")
	}
}
