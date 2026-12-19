package security

import (
	"bytes"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type KeySource string

const (
	SourceFile              KeySource = "file"
	SourceCredentials       KeySource = "credentials"
	SourceDatabase          KeySource = "database"
	SourceLegacyEnvironment KeySource = "legacy-environment"
)

type LoadedKey struct {
	Key    []byte
	Source KeySource
	Path   string
}

func LoadKey(getenv func(string) string, savedPath string) (LoadedKey, error) {
	if path := strings.TrimSpace(getenv("MASTER_KEY_FILE")); path != "" {
		return loadKeyFile(path, SourceFile)
	}
	if directory := strings.TrimSpace(getenv("CREDENTIALS_DIRECTORY")); directory != "" {
		return loadKeyFile(filepath.Join(directory, "netconfig_master_key"), SourceCredentials)
	}
	if strings.TrimSpace(savedPath) != "" {
		return loadKeyFile(strings.TrimSpace(savedPath), SourceDatabase)
	}
	encoded := strings.TrimSpace(getenv("NETSTAT_MASTER_KEY"))
	if encoded == "" {
		return LoadedKey{}, errors.New("master key source is not configured")
	}
	key, err := decodeKey(encoded)
	if err != nil {
		return LoadedKey{}, errors.New("legacy master key environment value is invalid")
	}
	return LoadedKey{Key: key, Source: SourceLegacyEnvironment}, nil
}

func loadKeyFile(path string, source KeySource) (LoadedKey, error) {
	file, err := os.Open(path)
	if err != nil {
		return LoadedKey{}, fmt.Errorf("open master key file %s: %w", path, err)
	}
	defer file.Close()
	encoded, err := io.ReadAll(io.LimitReader(file, 4097))
	if err != nil {
		return LoadedKey{}, fmt.Errorf("read master key file %s: %w", path, err)
	}
	if len(encoded) > 4096 {
		return LoadedKey{}, fmt.Errorf("master key file %s is too large", path)
	}
	key, err := decodeKey(string(bytes.TrimSpace(encoded)))
	for index := range encoded {
		encoded[index] = 0
	}
	if err != nil {
		return LoadedKey{}, fmt.Errorf("master key file %s must contain exactly 64 hex characters", path)
	}
	return LoadedKey{Key: key, Source: source, Path: path}, nil
}

func decodeKey(encoded string) ([]byte, error) {
	key, err := hex.DecodeString(encoded)
	if err != nil || len(key) != 32 {
		for index := range key {
			key[index] = 0
		}
		return nil, errors.New("invalid master key")
	}
	return key, nil
}
