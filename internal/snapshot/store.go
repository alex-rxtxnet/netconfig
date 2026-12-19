package snapshot

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
)

var safeID = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

type Version struct {
	Hash    string
	Changed bool
	Path    string
}

type Store struct{ root string }

func New(root string) *Store { return &Store{root: root} }

func (s *Store) Save(deviceID, commandID string, data []byte) (Version, error) {
	if !safeID.MatchString(deviceID) || !safeID.MatchString(commandID) {
		return Version{}, fmt.Errorf("unsafe snapshot identifier")
	}
	directory := filepath.Join(s.root, deviceID)
	if err := os.MkdirAll(directory, 0750); err != nil {
		return Version{}, err
	}
	path := filepath.Join(directory, commandID+".txt")
	digest := sha256.Sum256(data)
	hash := hex.EncodeToString(digest[:])
	changed, err := changedContent(path, data)
	if err != nil {
		return Version{}, err
	}
	if !changed {
		return Version{Hash: hash, Path: path}, nil
	}
	if err := writeFile(directory, path, data); err != nil {
		return Version{}, err
	}
	return Version{Hash: hash, Changed: true, Path: path}, nil
}

func (s *Store) SaveParsed(deviceID, commandID string, data []byte) (bool, error) {
	if !safeID.MatchString(deviceID) || !safeID.MatchString(commandID) {
		return false, fmt.Errorf("unsafe snapshot identifier")
	}
	directory := filepath.Join(s.root, deviceID)
	if err := os.MkdirAll(directory, 0750); err != nil {
		return false, err
	}
	path := filepath.Join(directory, commandID+".parsed.json")
	changed, err := changedContent(path, data)
	if err != nil || !changed {
		return changed, err
	}
	return true, writeFile(directory, path, data)
}

func (s *Store) RemoveParsed(deviceID, commandID string) (bool, error) {
	if !safeID.MatchString(deviceID) || !safeID.MatchString(commandID) {
		return false, fmt.Errorf("unsafe snapshot identifier")
	}
	path := filepath.Join(s.root, deviceID, commandID+".parsed.json")
	if err := os.Remove(path); err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func changedContent(path string, data []byte) (bool, error) {
	current, err := os.ReadFile(path)
	if err == nil {
		return sha256.Sum256(current) != sha256.Sum256(data), nil
	}
	if os.IsNotExist(err) {
		return true, nil
	}
	return false, err
}

func writeFile(directory, path string, data []byte) error {
	temporary, err := os.CreateTemp(directory, ".snapshot-*")
	if err != nil {
		return err
	}
	temporaryPath := temporary.Name()
	defer os.Remove(temporaryPath)
	if err := temporary.Chmod(0600); err != nil {
		temporary.Close()
		return err
	}
	if _, err := temporary.Write(data); err != nil {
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
	if err := os.Chmod(temporaryPath, 0640); err != nil {
		return err
	}
	return os.Rename(temporaryPath, path)
}
