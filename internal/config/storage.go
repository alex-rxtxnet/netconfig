package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type RemoteStorage struct {
	Enabled         bool   `json:"enabled"`
	URL             string `json:"url"`
	Branch          string `json:"branch"`
	Auth            string `json:"auth"`
	Username        string `json:"username"`
	InsecureSkipTLS bool   `json:"insecure_skip_tls"`
	EncryptedSecret []byte `json:"encrypted_secret,omitempty"`
}

type Storage struct {
	DatabasePath string        `json:"database_path"`
	DataRoot     string        `json:"data_root"`
	Remote       RemoteStorage `json:"remote"`
}

func (s Storage) DSN() string { return "file:" + s.DatabasePath }

func StorageConfigPath() string {
	if path := os.Getenv("NETCONFIG_STORAGE_CONFIG"); path != "" {
		return path
	}
	return "storage.json"
}

func LoadStorage(path string) (Storage, error) {
	var storage Storage
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return storage, nil
	}
	if err != nil {
		return storage, err
	}
	var legacy struct {
		Storage
		DSN string `json:"dsn"`
	}
	if err := json.Unmarshal(data, &legacy); err != nil {
		return storage, fmt.Errorf("parse storage config: %w", err)
	}
	storage = legacy.Storage
	if storage.DatabasePath == "" && legacy.DSN != "" {
		storage.DatabasePath = strings.TrimPrefix(legacy.DSN, "file:")
	}
	return storage, ValidateStorage(storage)
}

func ValidateStorage(storage Storage) error {
	if strings.TrimSpace(storage.DatabasePath) == "" || strings.TrimSpace(storage.DataRoot) == "" {
		return errors.New("database path and snapshot directory are required")
	}
	if strings.HasPrefix(storage.DatabasePath, "file:") {
		return errors.New("database path must not contain the file: prefix")
	}
	if len(storage.DatabasePath) > 4096 || len(storage.DataRoot) > 4096 || strings.ContainsRune(storage.DatabasePath, '\x00') || strings.ContainsRune(storage.DataRoot, '\x00') {
		return errors.New("invalid storage path")
	}
	if storage.Remote.Enabled {
		if !strings.HasPrefix(storage.Remote.URL, "ssh://") && !strings.HasPrefix(storage.Remote.URL, "http://") && !strings.HasPrefix(storage.Remote.URL, "https://") {
			return errors.New("remote URL must use ssh, http or https")
		}
		if storage.Remote.Branch == "" || strings.ContainsAny(storage.Remote.Branch, " \t\r\n") {
			return errors.New("invalid remote branch")
		}
		if storage.Remote.Auth != "ssh_key" && storage.Remote.Auth != "ssh_password" && storage.Remote.Auth != "http" {
			return errors.New("invalid remote authentication")
		}
	}
	return nil
}

func SaveStorage(path string, storage Storage) error {
	if err := ValidateStorage(storage); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(storage, "", "  ")
	if err != nil {
		return err
	}
	temporary, err := os.CreateTemp(filepath.Dir(path), ".storage-*.json")
	if err != nil {
		return err
	}
	name := temporary.Name()
	defer os.Remove(name)
	if err := temporary.Chmod(0o600); err != nil {
		temporary.Close()
		return err
	}
	if _, err := temporary.Write(append(data, '\n')); err != nil {
		temporary.Close()
		return err
	}
	if err := temporary.Sync(); err != nil {
		temporary.Close()
		return err
	}
	if err := temporary.Close(); err != nil {
		return err
	}
	return os.Rename(name, path)
}
