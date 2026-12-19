package domain

import "time"

type RunStatus string

const (
	RunQueued    RunStatus = "queued"
	RunRunning   RunStatus = "running"
	RunSuccess   RunStatus = "success"
	RunUnchanged RunStatus = "unchanged"
	RunPartial   RunStatus = "partial"
	RunFailed    RunStatus = "failed"
	RunCancelled RunStatus = "cancelled"
)

type CommandStatus string

const (
	CommandSuccess   CommandStatus = "success"
	CommandChanged   CommandStatus = "changed"
	CommandUnchanged CommandStatus = "unchanged"
	CommandFailed    CommandStatus = "failed"
	CommandSkipped   CommandStatus = "skipped"
)

type CommandResult struct {
	CommandID          string        `json:"command_id"`
	Session            int           `json:"session"`
	Status             CommandStatus `json:"status"`
	ErrorCode          string        `json:"error_code,omitempty"`
	ErrorMessage       string        `json:"error_message,omitempty"`
	StartedAt          time.Time     `json:"started_at"`
	FinishedAt         time.Time     `json:"finished_at"`
	Data               []byte        `json:"-"`
	ParserStatus       string        `json:"parser_status,omitempty"`
	ParserErrorCode    string        `json:"parser_error_code,omitempty"`
	ParserErrorMessage string        `json:"parser_error_message,omitempty"`
	ParserRowCount     int           `json:"parser_row_count,omitempty"`
}

type ConnectionAttempt struct {
	Transport       string    `json:"transport"`
	Port            int       `json:"port"`
	Status          string    `json:"status"`
	Stage           string    `json:"stage,omitempty"`
	JumpHostID      string    `json:"jump_host_id,omitempty"`
	JumpHostName    string    `json:"jump_host_name,omitempty"`
	JumpHostAddress string    `json:"jump_host_address,omitempty"`
	JumpHostPort    int       `json:"jump_host_port,omitempty"`
	ErrorCode       string    `json:"error_code,omitempty"`
	ErrorMessage    string    `json:"error_message,omitempty"`
	StartedAt       time.Time `json:"started_at"`
	FinishedAt      time.Time `json:"finished_at"`
}

type Run struct {
	ID         string              `json:"id"`
	DeviceID   string              `json:"device_id"`
	Status     RunStatus           `json:"status"`
	Transport  string              `json:"transport,omitempty"`
	Port       int                 `json:"port,omitempty"`
	Attempts   []ConnectionAttempt `json:"attempts,omitempty"`
	Results    []CommandResult     `json:"results"`
	StartedAt  time.Time           `json:"started_at"`
	FinishedAt time.Time           `json:"finished_at"`
}

func StatusFromResults(results []CommandResult) RunStatus {
	if len(results) == 0 {
		return RunFailed
	}
	failed, succeeded, changed := false, false, false
	for _, result := range results {
		failed = failed || result.Status == CommandFailed || result.Status == CommandSkipped
		succeeded = succeeded || result.Status == CommandSuccess || result.Status == CommandChanged || result.Status == CommandUnchanged
		changed = changed || result.Status == CommandChanged
	}
	if failed {
		if !succeeded {
			return RunFailed
		}
		return RunPartial
	}
	if changed {
		return RunSuccess
	}
	return RunUnchanged
}

func Batches(commands []CommandSpec, size int) [][]CommandSpec {
	if len(commands) == 0 {
		return nil
	}
	if size <= 0 || size >= len(commands) {
		return [][]CommandSpec{commands}
	}
	var batches [][]CommandSpec
	for start := 0; start < len(commands); start += size {
		end := min(start+size, len(commands))
		batches = append(batches, commands[start:end])
	}
	return batches
}
