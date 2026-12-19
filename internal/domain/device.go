package domain

import (
	"netconfig/internal/outputparse"
	"netconfig/internal/sanitize"
	"time"
)

type Device struct {
	ID          string `json:"id"`
	Hostname    string `json:"hostname"`
	Address     string `json:"address"`
	Vendor      string `json:"vendor"`
	Model       string `json:"model"`
	ProfileName string `json:"profile_name"`
}

type DeviceConfig struct {
	Device
	Transport          string             `json:"transport"`
	Port               int                `json:"port"`
	Methods            []ConnectionMethod `json:"methods"`
	Username           string             `json:"username"`
	HostKeyPolicy      string             `json:"host_key_policy"`
	PasswordSet        bool               `json:"password_set"`
	Active             bool               `json:"active"`
	Origin             string             `json:"origin"`
	SourceID           string             `json:"source_id,omitempty"`
	ExternalID         string             `json:"external_id,omitempty"`
	Missing            bool               `json:"missing"`
	SyncProtected      bool               `json:"sync_protected"`
	Overrides          []string           `json:"overrides"`
	DisabledReason     string             `json:"disabled_reason,omitempty"`
	CredentialGroupID  string             `json:"credential_group_id,omitempty"`
	EnableCredentialID string             `json:"enable_credential_id,omitempty"`
	UpdatedBy          string             `json:"updated_by"`
	UpdatedAt          time.Time          `json:"updated_at"`
}

type CommandSpec struct {
	ID       string              `yaml:"id" json:"id"`
	Command  string              `yaml:"command" json:"command"`
	Output   string              `yaml:"output" json:"output"`
	Required bool                `yaml:"required" json:"required"`
	Timeout  time.Duration       `yaml:"timeout" json:"timeout"`
	Parser   *outputparse.Config `yaml:"parser,omitempty" json:"parser,omitempty"`
}

type CLIPrompts struct {
	Prompt         string `yaml:"prompt"`
	LoginPrompt    string `yaml:"login_prompt"`
	PasswordPrompt string `yaml:"password_prompt"`
	ContinuePrompt string `yaml:"continue_prompt"`
}

type EnableConfig struct {
	Enabled        bool   `yaml:"enabled"`
	Command        string `yaml:"command"`
	PasswordPrompt string `yaml:"password_prompt"`
	CredentialID   string `yaml:"credential_id"`
}

type Profile struct {
	Name               string          `yaml:"name"`
	Prompts            CLIPrompts      `yaml:",inline"`
	Enable             EnableConfig    `yaml:"enable"`
	SetupCommands      []string        `yaml:"setup_commands"`
	CommandsPerSession int             `yaml:"commands_per_session"`
	InterSessionDelay  time.Duration   `yaml:"inter_session_delay"`
	MaxBatches         int             `yaml:"max_batches"`
	Commands           []CommandSpec   `yaml:"commands"`
	Replacements       []sanitize.Rule `yaml:"replacements"`
}
