package inventory

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"netconfig/internal/domain"
)

func csvConfig(path string) domain.SourceConfig {
	return domain.SourceConfig{
		ID: "csv", MaxRecords: 100,
		Settings: map[string]any{"path": path, "delimiter": ";"},
		Mapping:  domain.FieldMapping{ExternalID: "id", Hostname: "name", Address: "ip", Vendor: "vendor", Model: "model"},
	}
}

func TestCSVReadsCurrentFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "devices.csv")
	if err := os.WriteFile(path, []byte("id;name;ip;vendor;model\n1;sw1;192.0.2.1;Cisco;C9300\n"), 0600); err != nil {
		t.Fatal(err)
	}
	first, err := (CSVReader{}).Read(context.Background(), csvConfig(path), "")
	if err != nil || len(first) != 1 || first[0].ExternalID != "1" {
		t.Fatalf("unexpected first read: %v %#v", err, first)
	}
	if err = os.WriteFile(path, []byte("id;name;ip;vendor;model\n2;sw2;192.0.2.2;Huawei;S5731\n"), 0600); err != nil {
		t.Fatal(err)
	}
	second, err := (CSVReader{}).Read(context.Background(), csvConfig(path), "")
	if err != nil || second[0].Hostname != "sw2" || second[0].Address != "192.0.2.2" {
		t.Fatalf("file was cached: %v %#v", err, second)
	}
}

func TestCSVRejectsDuplicateExternalID(t *testing.T) {
	path := filepath.Join(t.TempDir(), "devices.csv")
	content := "id;name;ip;vendor;model\n1;sw1;192.0.2.1;Cisco;C9300\n1;sw2;192.0.2.2;Cisco;C9300\n"
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := (CSVReader{}).Read(context.Background(), csvConfig(path), ""); err == nil {
		t.Fatal("duplicate external ID was accepted")
	}
}

func TestCSVRejectsMissingRequiredFields(t *testing.T) {
	path := filepath.Join(t.TempDir(), "devices.csv")
	if err := os.WriteFile(path, []byte("id;name;ip;vendor;model\n1;;192.0.2.1;Cisco;C9300\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := (CSVReader{}).Read(context.Background(), csvConfig(path), ""); err == nil {
		t.Fatal("empty hostname was accepted")
	}
}

func TestStableDeviceID(t *testing.T) {
	if StableDeviceID("src", "A") != StableDeviceID("src", "A") {
		t.Fatal("same key produced different IDs")
	}
	if StableDeviceID("src", "A") == StableDeviceID("other", "A") {
		t.Fatal("different sources produced the same ID")
	}
}
