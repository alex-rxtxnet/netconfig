package domain

import "time"

type FieldMapping struct {
	ExternalID string `json:"external_id"`
	Hostname   string `json:"hostname"`
	Address    string `json:"address"`
	Vendor     string `json:"vendor"`
	Model      string `json:"model"`
}

type SourceConfig struct {
	ID              string         `json:"id"`
	Name            string         `json:"name"`
	Type            string         `json:"type"`
	Active          bool           `json:"active"`
	Settings        map[string]any `json:"settings"`
	Mapping         FieldMapping   `json:"mapping"`
	ScheduleEnabled bool           `json:"schedule_enabled"`
	ScheduleTime    string         `json:"schedule_time"`
	Timezone        string         `json:"timezone"`
	TimeoutSeconds  int            `json:"timeout_seconds"`
	MaxRecords      int            `json:"max_records"`
	MissingPolicy   string         `json:"missing_policy"`
	EnableNew       bool           `json:"enable_new"`
	EnableReturning bool           `json:"enable_returning"`
	SecretSet       bool           `json:"secret_set"`
}

type SourceRecord struct {
	SourceID   string `json:"source_id"`
	ExternalID string `json:"external_id"`
	Hostname   string `json:"hostname"`
	Address    string `json:"address"`
	Vendor     string `json:"vendor"`
	Model      string `json:"model"`
}

type ConnectionMethod struct {
	Transport  string `json:"transport"`
	Port       int    `json:"port"`
	JumpHostID string `json:"jump_host_id,omitempty"`
}

func NormalizeMethods(methods []ConnectionMethod, transport string, port int) []ConnectionMethod {
	if len(methods) == 0 && transport != "" && port > 0 {
		return []ConnectionMethod{{Transport: transport, Port: port}}
	}
	return methods
}

type AssignmentRule struct {
	ID                 string             `json:"id"`
	SourceID           string             `json:"source_id"`
	Priority           int                `json:"priority"`
	Vendor             string             `json:"vendor"`
	Models             []string           `json:"models"`
	ProfileName        string             `json:"profile_name"`
	Transport          string             `json:"transport"`
	Port               int                `json:"port"`
	Methods            []ConnectionMethod `json:"methods"`
	CredentialGroupID  string             `json:"credential_group_id"`
	EnableCredentialID string             `json:"enable_credential_id"`
	HostKeyPolicy      string             `json:"host_key_policy"`
}

type EnableCredential struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	SecretSet   bool   `json:"secret_set"`
	SecretCount int    `json:"secret_count"`
}

type CredentialGroup struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Username  string `json:"username"`
	SecretSet bool   `json:"secret_set"`
}

type DeviceDuplicate struct {
	DeviceID      string `json:"device_id"`
	OtherDeviceID string `json:"other_device_id"`
	Hostname      bool   `json:"hostname"`
	Address       bool   `json:"address"`
}

type SyncSummary struct {
	Added      int               `json:"added"`
	Updated    int               `json:"updated"`
	Disabled   int               `json:"disabled"`
	Missing    int               `json:"missing"`
	Skipped    int               `json:"skipped"`
	Errors     int               `json:"errors"`
	Duplicates []DeviceDuplicate `json:"duplicates,omitempty"`
}

type SyncRun struct {
	ID         string      `json:"id"`
	SourceID   string      `json:"source_id"`
	Status     string      `json:"status"`
	StartedAt  time.Time   `json:"started_at"`
	FinishedAt time.Time   `json:"finished_at"`
	Summary    SyncSummary `json:"summary"`
}

type SyncError struct {
	ID         int64  `json:"id"`
	RunID      string `json:"run_id"`
	ExternalID string `json:"external_id"`
	Code       string `json:"code"`
	Message    string `json:"message"`
}
