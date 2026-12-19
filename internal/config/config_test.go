package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFromEnv(t *testing.T) {
	t.Setenv("NETCONFIG_DSN", "file:test.db")
	t.Setenv("NETCONFIG_MASTER_KEY", "00112233445566778899aabbccddeeff00112233445566778899aabbccddeeff")
	t.Setenv("NETCONFIG_DATA_ROOT", "/tmp/netconfig")
	t.Setenv("NETCONFIG_HTTP_ADDR", ":9090")
	t.Setenv("NETCONFIG_WEB_ROOT", "/srv/netconfig/web")
	config, err := FromEnv()
	if err != nil {
		t.Fatal(err)
	}
	if config.DSN != "file:test.db" || config.HTTPAddr != ":9090" || config.WebRoot != "/srv/netconfig/web" {
		t.Fatalf("unexpected config: %#v", config)
	}
}

func TestFromEnvDoesNotLoadMasterKey(t *testing.T) {
	t.Setenv("NETCONFIG_DSN", "file:test.db")
	t.Setenv("NETCONFIG_MASTER_KEY", "short")
	cfg, err := FromEnv()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DSN != "file:test.db" {
		t.Fatalf("unexpected config: %#v", cfg)
	}
}

func TestStorageFileOverridesEnvironmentAndPersists(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config", "storage.json")
	if err := SaveStorage(path, Storage{DatabasePath: "/srv/netconfig.db", DataRoot: "/srv/snapshots"}); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("storage config permissions: %v %v", info.Mode(), err)
	}
	t.Setenv("NETCONFIG_STORAGE_CONFIG", path)
	t.Setenv("NETCONFIG_DSN", "file:old.db")
	t.Setenv("NETCONFIG_DATA_ROOT", "/old")
	t.Setenv("NETCONFIG_MASTER_KEY", "00112233445566778899aabbccddeeff00112233445566778899aabbccddeeff")
	cfg, err := FromEnv()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DSN != "file:/srv/netconfig.db" || cfg.DataRoot != "/srv/snapshots" {
		t.Fatalf("saved storage was not loaded: %#v", cfg)
	}
}

func TestSaveStorageRejectsEmptyPaths(t *testing.T) {
	if err := SaveStorage(filepath.Join(t.TempDir(), "storage.json"), Storage{}); err == nil {
		t.Fatal("expected validation error")
	}
}
