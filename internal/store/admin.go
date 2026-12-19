package store

import (
	"context"
	"netconfig/internal/domain"
	"strings"
	"time"

	"gorm.io/gorm"
)

type LogEventModel struct {
	ID       string    `gorm:"primaryKey"`
	Time     time.Time `gorm:"index:idx_logs_time"`
	Category string    `gorm:"index"`
	Action   string    `gorm:"index"`
	Result   string    `gorm:"index"`
	Username string
	Subject  string
	RunID    string `gorm:"index"`
	Details  string
}

type SettingsModel struct {
	Version         int `gorm:"primaryKey"`
	Language        string
	MaxConcurrent   int
	ScheduleEnabled bool
	ScheduleTime    string
	Timezone        string
	ConnectTimeout  int
	RunTimeout      int
	Retries         int
	UpdatedBy       string
	UpdatedAt       time.Time
}

type AdminRepository struct{ db *gorm.DB }

func NewAdminRepository(db *gorm.DB) *AdminRepository { return &AdminRepository{db: db} }

func (r *AdminRepository) AddLog(ctx context.Context, e domain.LogEvent) error {
	return r.db.WithContext(ctx).Create(&LogEventModel{ID: e.ID, Time: e.Time, Category: e.Category, Action: e.Action, Result: e.Result, Username: e.Username, Subject: e.Subject, RunID: e.RunID, Details: e.Details}).Error
}
func (r *AdminRepository) ListLogs(ctx context.Context, category, action, result, query string, page, size int, sort, direction string) ([]domain.LogEvent, int64, error) {
	columns := map[string]string{"time": "time", "action": "action", "username": "username", "subject": "subject", "result": "result", "details": "details"}
	column, ok := columns[sort]
	if !ok {
		column = "time"
	}
	order := column + " DESC"
	if direction == "asc" {
		order = column + " ASC"
	}
	q := r.db.WithContext(ctx).Model(&LogEventModel{})
	if category != "" {
		q = q.Where("category = ?", category)
	}
	if action != "" {
		q = q.Where("action = ?", action)
	}
	if result != "" {
		q = q.Where("result = ?", result)
	}
	if query != "" {
		like := "%" + strings.ToLower(query) + "%"
		q = q.Where("lower(username) LIKE ? OR lower(subject) LIKE ? OR lower(details) LIKE ?", like, like, like)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var models []LogEventModel
	if err := q.Order(order).Order("time DESC").Offset((page - 1) * size).Limit(size).Find(&models).Error; err != nil {
		return nil, 0, err
	}
	resultItems := make([]domain.LogEvent, len(models))
	for i, m := range models {
		resultItems[i] = domain.LogEvent{ID: m.ID, Time: m.Time, Category: m.Category, Action: m.Action, Result: m.Result, Username: m.Username, Subject: m.Subject, RunID: m.RunID, Details: m.Details}
	}
	return resultItems, total, nil
}
func settingsFromModel(m SettingsModel) domain.CollectionSettings {
	language := m.Language
	if language == "" {
		language = "en"
	}
	return domain.CollectionSettings{Version: m.Version, Language: language, MaxConcurrent: m.MaxConcurrent, ScheduleEnabled: m.ScheduleEnabled, ScheduleTime: m.ScheduleTime, Timezone: m.Timezone, ConnectTimeout: m.ConnectTimeout, RunTimeout: m.RunTimeout, Retries: m.Retries, UpdatedBy: m.UpdatedBy, UpdatedAt: m.UpdatedAt}
}
func (r *AdminRepository) CurrentSettings(ctx context.Context) (domain.CollectionSettings, error) {
	var m SettingsModel
	err := r.db.WithContext(ctx).Order("version DESC").First(&m).Error
	return settingsFromModel(m), err
}
func (r *AdminRepository) SaveSettings(ctx context.Context, s domain.CollectionSettings) error {
	current, err := r.CurrentSettings(ctx)
	if err == nil {
		s.Version = current.Version + 1
	} else {
		s.Version = 1
	}
	return r.db.WithContext(ctx).Create(&SettingsModel{Version: s.Version, Language: s.Language, MaxConcurrent: s.MaxConcurrent, ScheduleEnabled: s.ScheduleEnabled, ScheduleTime: s.ScheduleTime, Timezone: s.Timezone, ConnectTimeout: s.ConnectTimeout, RunTimeout: s.RunTimeout, Retries: s.Retries, UpdatedBy: s.UpdatedBy, UpdatedAt: s.UpdatedAt}).Error
}
