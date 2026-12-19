package domain

import "time"

type LogEvent struct {
	ID       string    `json:"id"`
	Time     time.Time `json:"time"`
	Category string    `json:"category"`
	Action   string    `json:"action"`
	Result   string    `json:"result"`
	Username string    `json:"username,omitempty"`
	Subject  string    `json:"subject,omitempty"`
	RunID    string    `json:"run_id,omitempty"`
	Details  string    `json:"details,omitempty"`
}

type CollectionSettings struct {
	Version         int       `json:"version"`
	Language        string    `json:"language"`
	MaxConcurrent   int       `json:"max_concurrent"`
	ScheduleEnabled bool      `json:"schedule_enabled"`
	ScheduleTime    string    `json:"schedule_time"`
	Timezone        string    `json:"timezone"`
	ConnectTimeout  int       `json:"connect_timeout"`
	RunTimeout      int       `json:"run_timeout"`
	Retries         int       `json:"retries"`
	UpdatedBy       string    `json:"updated_by"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func DefaultCollectionSettings() CollectionSettings {
	return CollectionSettings{Language: "en", MaxConcurrent: 10, ScheduleTime: "04:10", Timezone: "Europe/Moscow", ConnectTimeout: 20, RunTimeout: 600, Retries: 1}
}
