package store

import (
	"encoding/json"
	"netconfig/internal/domain"
	"time"
)

type RunModel struct {
	ID           string `gorm:"primaryKey"`
	DeviceID     string `gorm:"index:idx_runs_device_started,priority:1"`
	Status       string
	Transport    string
	Port         int
	AttemptsJSON string
	StartedAt    time.Time `gorm:"index:idx_runs_device_started,priority:2"`
	FinishedAt   time.Time
	Results      []CommandResultModel `gorm:"foreignKey:RunID;constraint:OnDelete:CASCADE"`
}

type CommandResultModel struct {
	ID                 uint   `gorm:"primaryKey"`
	RunID              string `gorm:"index:idx_results_run_command,priority:1"`
	CommandID          string `gorm:"index:idx_results_run_command,priority:2"`
	Session            int
	Status             string
	ErrorCode          string
	ErrorMessage       string
	ParserStatus       string
	ParserErrorCode    string
	ParserErrorMessage string
	ParserRowCount     int
	StartedAt          time.Time
	FinishedAt         time.Time
}

func runToModel(run domain.Run) RunModel {
	attempts, _ := json.Marshal(run.Attempts)
	model := RunModel{ID: run.ID, DeviceID: run.DeviceID, Status: string(run.Status), Transport: run.Transport, Port: run.Port, AttemptsJSON: string(attempts), StartedAt: run.StartedAt, FinishedAt: run.FinishedAt}
	for _, result := range run.Results {
		model.Results = append(model.Results, CommandResultModel{RunID: run.ID, CommandID: result.CommandID, Session: result.Session, Status: string(result.Status), ErrorCode: result.ErrorCode, ErrorMessage: result.ErrorMessage, ParserStatus: result.ParserStatus, ParserErrorCode: result.ParserErrorCode, ParserErrorMessage: result.ParserErrorMessage, ParserRowCount: result.ParserRowCount, StartedAt: result.StartedAt, FinishedAt: result.FinishedAt})
	}
	return model
}

func runFromModel(model RunModel) (domain.Run, error) {
	run := domain.Run{ID: model.ID, DeviceID: model.DeviceID, Status: domain.RunStatus(model.Status), Transport: model.Transport, Port: model.Port, StartedAt: model.StartedAt, FinishedAt: model.FinishedAt}
	if model.AttemptsJSON != "" && model.AttemptsJSON != "null" {
		if err := json.Unmarshal([]byte(model.AttemptsJSON), &run.Attempts); err != nil {
			return domain.Run{}, err
		}
	}
	for _, result := range model.Results {
		run.Results = append(run.Results, domain.CommandResult{CommandID: result.CommandID, Session: result.Session, Status: domain.CommandStatus(result.Status), ErrorCode: result.ErrorCode, ErrorMessage: result.ErrorMessage, ParserStatus: result.ParserStatus, ParserErrorCode: result.ParserErrorCode, ParserErrorMessage: result.ParserErrorMessage, ParserRowCount: result.ParserRowCount, StartedAt: result.StartedAt, FinishedAt: result.FinishedAt})
	}
	return run, nil
}
