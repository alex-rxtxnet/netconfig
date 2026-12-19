package domain

import "time"

type KeyMode string

const (
	KeyModeFile   KeyMode = "file"
	KeyModeManual KeyMode = "manual"
)

type SecuritySettings struct {
	Mode          KeyMode
	KeyCheck      []byte
	MasterKeyFile string
	UpdatedAt     time.Time
	UpdatedBy     string
}

func DefaultSecuritySettings() SecuritySettings {
	return SecuritySettings{Mode: KeyModeFile}
}

func (mode KeyMode) Valid() bool { return mode == KeyModeFile || mode == KeyModeManual }
