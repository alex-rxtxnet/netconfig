package store

import (
	"context"
	"gorm.io/gorm"
	"netconfig/internal/domain"
)

type RunRepository struct{ db *gorm.DB }

func NewRunRepository(db *gorm.DB) *RunRepository { return &RunRepository{db: db} }

func (r *RunRepository) Create(ctx context.Context, run *domain.Run) error {
	return r.db.WithContext(ctx).Create(runToModel(*run)).Error
}

func (r *RunRepository) Finish(ctx context.Context, run *domain.Run) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&RunModel{}).Where("id = ?", run.ID).Updates(map[string]any{"status": run.Status, "transport": run.Transport, "port": run.Port, "attempts_json": runToModel(*run).AttemptsJSON, "started_at": run.StartedAt, "finished_at": run.FinishedAt}).Error; err != nil {
			return err
		}
		if err := tx.Where("run_id = ?", run.ID).Delete(&CommandResultModel{}).Error; err != nil {
			return err
		}
		model := runToModel(*run)
		if len(model.Results) > 0 {
			return tx.Create(&model.Results).Error
		}
		return nil
	})
}

func (r *RunRepository) Get(ctx context.Context, id string) (domain.Run, error) {
	var model RunModel
	if err := r.db.WithContext(ctx).Preload("Results").First(&model, "id = ?", id).Error; err != nil {
		return domain.Run{}, err
	}
	return runFromModel(model)
}

func (r *RunRepository) LatestByDevices(ctx context.Context, deviceIDs []string) (map[string]domain.Run, error) {
	latest := make(map[string]domain.Run, len(deviceIDs))
	if len(deviceIDs) == 0 {
		return latest, nil
	}
	var models []RunModel
	if err := r.db.WithContext(ctx).Preload("Results").Where("device_id IN ?", deviceIDs).Order("started_at DESC").Find(&models).Error; err != nil {
		return nil, err
	}
	for _, model := range models {
		if _, exists := latest[model.DeviceID]; !exists {
			run, err := runFromModel(model)
			if err != nil {
				return nil, err
			}
			latest[model.DeviceID] = run
		}
	}
	return latest, nil
}

var terminalStatuses = []domain.RunStatus{domain.RunSuccess, domain.RunUnchanged, domain.RunPartial, domain.RunFailed, domain.RunCancelled}

func ErrorCategory(code string) string {
	switch code {
	case "authentication_failed", "target_authentication", "jump_authentication":
		return "authentication"
	case "enable", "enable_failed":
		return "enable"
	case "row_shape", "invalid_regex", "invalid_delimiter", "parser_failed":
		return "parser"
	case "storage", "database", "git":
		return "storage"
	case "timeout", "previous_session_failed", "command_failed":
		return "command"
	case "":
		return "other"
	default:
		return "connection"
	}
}

func (r *RunRepository) Statistics(ctx context.Context, window domain.StatisticsWindow) (domain.RunStatistics, error) {
	result := domain.RunStatistics{Daily: make([]domain.DailyRunStatistics, len(window.Days)), Latest: map[string]domain.Run{}}
	dayIndexes := make(map[string]int, len(window.Days))
	for index, day := range window.Days {
		result.Daily[index].Day = day
		dayIndexes[day] = index
	}
	var models []RunModel
	if err := r.db.WithContext(ctx).Preload("Results").Where("started_at >= ? AND started_at <= ?", window.From, window.To).Order("started_at").Find(&models).Error; err != nil {
		return domain.RunStatistics{}, err
	}
	errorCounts := map[string]int{}
	for _, model := range models {
		run, err := runFromModel(model)
		if err != nil {
			return domain.RunStatistics{}, err
		}
		result.Total++
		if run.Status == domain.RunSuccess {
			result.Changed++
		}
		if index, ok := dayIndexes[run.StartedAt.In(window.Location).Format("2006-01-02")]; ok {
			day := &result.Daily[index]
			switch run.Status {
			case domain.RunSuccess:
				day.Success++
			case domain.RunUnchanged:
				day.Unchanged++
			case domain.RunPartial:
				day.Partial++
			case domain.RunFailed:
				day.Failed++
			case domain.RunCancelled:
				day.Cancelled++
			}
		}
		for _, attempt := range run.Attempts {
			if attempt.Status != "success" {
				errorCounts[ErrorCategory(attempt.ErrorCode)]++
			}
		}
		for _, command := range run.Results {
			if command.Status == domain.CommandFailed || command.Status == domain.CommandSkipped {
				category := ErrorCategory(command.ErrorCode)
				if command.ErrorCode == "" {
					category = "command"
				}
				errorCounts[category]++
			}
			if command.ParserStatus == "error" {
				errorCounts["parser"]++
			}
		}
	}
	for _, category := range []string{"connection", "authentication", "enable", "command", "parser", "storage", "other"} {
		if errorCounts[category] > 0 {
			result.Errors = append(result.Errors, domain.ErrorStatistics{Category: category, Count: errorCounts[category]})
		}
	}
	var latestModels []RunModel
	if err := r.db.WithContext(ctx).Preload("Results").Where("status IN ?", terminalStatuses).Order("finished_at DESC, started_at DESC, id DESC").Find(&latestModels).Error; err != nil {
		return domain.RunStatistics{}, err
	}
	for _, model := range latestModels {
		if _, exists := result.Latest[model.DeviceID]; exists {
			continue
		}
		run, err := runFromModel(model)
		if err != nil {
			return domain.RunStatistics{}, err
		}
		result.Latest[model.DeviceID] = run
	}
	return result, nil
}

func (r *RunRepository) ListByDevice(ctx context.Context, deviceID string) ([]domain.Run, error) {
	var models []RunModel
	if err := r.db.WithContext(ctx).Preload("Results").Where("device_id = ?", deviceID).Order("started_at DESC").Find(&models).Error; err != nil {
		return nil, err
	}
	runs := make([]domain.Run, 0, len(models))
	for _, model := range models {
		run, err := runFromModel(model)
		if err != nil {
			return nil, err
		}
		runs = append(runs, run)
	}
	return runs, nil
}
