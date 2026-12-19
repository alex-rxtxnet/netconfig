package security

import (
	"bytes"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testKey() []byte { return bytes.Repeat([]byte{0x42}, 32) }

func writeTestKey(t *testing.T, value string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "master-key")
	if err := os.WriteFile(path, []byte(value), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func environment(values map[string]string) func(string) string {
	return func(key string) string { return values[key] }
}

func TestLoadKeyReadsTrimmedFile(t *testing.T) {
	key := testKey()
	path := writeTestKey(t, " \n"+hex.EncodeToString(key)+"\n")
	loaded, err := LoadKey(environment(map[string]string{"MASTER_KEY_FILE": path}), "")
	if err != nil || !bytes.Equal(loaded.Key, key) || loaded.Source != SourceFile || loaded.Path != path {
		t.Fatalf("unexpected result: %#v %v", loaded, err)
	}
}

func TestLoadKeySourcePriority(t *testing.T) {
	key := testKey()
	encoded := hex.EncodeToString(key)
	filePath := writeTestKey(t, encoded)
	credentials := t.TempDir()
	if err := os.WriteFile(filepath.Join(credentials, "netconfig_master_key"), []byte(encoded), 0o600); err != nil {
		t.Fatal(err)
	}
	savedPath := writeTestKey(t, encoded)
	tests := []struct {
		name   string
		env    map[string]string
		saved  string
		source KeySource
	}{
		{"explicit file", map[string]string{"MASTER_KEY_FILE": filePath, "CREDENTIALS_DIRECTORY": credentials, "NETSTAT_MASTER_KEY": encoded}, savedPath, SourceFile},
		{"systemd credentials", map[string]string{"CREDENTIALS_DIRECTORY": credentials, "NETSTAT_MASTER_KEY": encoded}, savedPath, SourceCredentials},
		{"database path", map[string]string{"NETSTAT_MASTER_KEY": encoded}, savedPath, SourceDatabase},
		{"legacy environment", map[string]string{"NETSTAT_MASTER_KEY": encoded}, "", SourceLegacyEnvironment},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			loaded, err := LoadKey(environment(test.env), test.saved)
			if err != nil || loaded.Source != test.source || !bytes.Equal(loaded.Key, key) {
				t.Fatalf("unexpected result: %#v %v", loaded, err)
			}
		})
	}
}

func TestLoadKeyRejectsMissingAndInvalidValuesWithoutLeaks(t *testing.T) {
	secretValue := strings.Repeat("ab", 32)
	tests := []struct{ name, value string }{{"invalid hex", "not-a-key"}, {"wrong length", "abcd"}, {"valid but inaccessible", secretValue}}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			path := writeTestKey(t, test.value)
			if test.name == "valid but inaccessible" {
				path = filepath.Join(t.TempDir(), "missing")
			}
			_, err := LoadKey(environment(map[string]string{"MASTER_KEY_FILE": path}), "")
			if err == nil || strings.Contains(err.Error(), test.value) || strings.Contains(err.Error(), secretValue) {
				t.Fatalf("unsafe or missing error: %v", err)
			}
		})
	}
	if _, err := LoadKey(environment(nil), ""); err == nil {
		t.Fatal("expected missing source error")
	}
}
