package store

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"netconfig/internal/domain"
	"netconfig/internal/secret"

	"gorm.io/gorm"
)

type InventorySourceModel struct {
	ID               string `gorm:"primaryKey"`
	Name             string
	Type             string `gorm:"index"`
	Active           bool   `gorm:"index"`
	SettingsJSON     string
	MappingJSON      string
	ScheduleEnabled  bool
	ScheduleTime     string
	Timezone         string
	TimeoutSeconds   int
	MaxRecords       int
	MissingPolicy    string
	EnableNew        bool
	EnableReturning  bool
	SecretCiphertext []byte
	UpdatedAt        time.Time
}

type AssignmentRuleModel struct {
	ID                 string `gorm:"primaryKey"`
	SourceID           string `gorm:"index"`
	Priority           int    `gorm:"index"`
	Vendor             string
	ModelsJSON         string
	ProfileName        string
	Transport          string
	Port               int
	MethodsJSON        string
	CredentialGroupID  string
	EnableCredentialID string `gorm:"index"`
	HostKeyPolicy      string
}

type CredentialGroupModel struct {
	ID                     string `gorm:"primaryKey"`
	Name                   string
	Username               string
	SecretCiphertext       []byte
	EnableSecretCiphertext []byte
}

type InventorySyncRunModel struct {
	ID          string `gorm:"primaryKey"`
	SourceID    string `gorm:"index"`
	Status      string
	StartedAt   time.Time
	FinishedAt  time.Time
	SummaryJSON string
}

type InventorySyncErrorModel struct {
	ID         int64  `gorm:"primaryKey"`
	RunID      string `gorm:"index"`
	ExternalID string
	Code       string
	Message    string
}

type InventorySourceRepository struct {
	db     *gorm.DB
	cipher *secret.Cipher
}

func NewInventorySourceRepository(db *gorm.DB, cipher *secret.Cipher) *InventorySourceRepository {
	return &InventorySourceRepository{db: db, cipher: cipher}
}

func sourceConfigFromModel(model InventorySourceModel) (domain.SourceConfig, error) {
	config := domain.SourceConfig{
		ID: model.ID, Name: model.Name, Type: model.Type, Active: model.Active,
		ScheduleEnabled: model.ScheduleEnabled, ScheduleTime: model.ScheduleTime, Timezone: model.Timezone,
		TimeoutSeconds: model.TimeoutSeconds, MaxRecords: model.MaxRecords, MissingPolicy: model.MissingPolicy,
		EnableNew: model.EnableNew, EnableReturning: model.EnableReturning, SecretSet: len(model.SecretCiphertext) > 0,
	}
	if err := json.Unmarshal([]byte(model.SettingsJSON), &config.Settings); err != nil {
		return domain.SourceConfig{}, err
	}
	if err := json.Unmarshal([]byte(model.MappingJSON), &config.Mapping); err != nil {
		return domain.SourceConfig{}, err
	}
	return config, nil
}

func (r *InventorySourceRepository) SaveSource(ctx context.Context, config domain.SourceConfig, password *string) (domain.SourceConfig, error) {
	var existing InventorySourceModel
	err := r.db.WithContext(ctx).First(&existing, "id = ?", config.ID).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.SourceConfig{}, err
	}
	ciphertext := existing.SecretCiphertext
	if password != nil {
		ciphertext, err = r.cipher.Encrypt([]byte(*password))
		if err != nil {
			return domain.SourceConfig{}, err
		}
	}
	settings, err := json.Marshal(config.Settings)
	if err != nil {
		return domain.SourceConfig{}, err
	}
	mapping, err := json.Marshal(config.Mapping)
	if err != nil {
		return domain.SourceConfig{}, err
	}
	model := InventorySourceModel{
		ID: config.ID, Name: config.Name, Type: config.Type, Active: config.Active,
		SettingsJSON: string(settings), MappingJSON: string(mapping), ScheduleEnabled: config.ScheduleEnabled,
		ScheduleTime: config.ScheduleTime, Timezone: config.Timezone, TimeoutSeconds: config.TimeoutSeconds,
		MaxRecords: config.MaxRecords, MissingPolicy: config.MissingPolicy, EnableNew: config.EnableNew,
		EnableReturning: config.EnableReturning, SecretCiphertext: ciphertext, UpdatedAt: time.Now().UTC(),
	}
	if err = r.db.WithContext(ctx).Save(&model).Error; err != nil {
		return domain.SourceConfig{}, err
	}
	return sourceConfigFromModel(model)
}

func (r *InventorySourceRepository) GetSource(ctx context.Context, id string) (domain.SourceConfig, error) {
	var model InventorySourceModel
	if err := r.db.WithContext(ctx).First(&model, "id = ?", id).Error; err != nil {
		return domain.SourceConfig{}, err
	}
	return sourceConfigFromModel(model)
}

func (r *InventorySourceRepository) ListSources(ctx context.Context) ([]domain.SourceConfig, error) {
	var models []InventorySourceModel
	if err := r.db.WithContext(ctx).Order("name, id").Find(&models).Error; err != nil {
		return nil, err
	}
	items := make([]domain.SourceConfig, 0, len(models))
	for _, model := range models {
		item, err := sourceConfigFromModel(model)
		if err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (r *InventorySourceRepository) AddLog(ctx context.Context, event domain.LogEvent) error {
	return r.db.WithContext(ctx).Create(&LogEventModel{ID: event.ID, Time: event.Time, Category: event.Category, Action: event.Action, Result: event.Result, Username: event.Username, Subject: event.Subject, RunID: event.RunID, Details: event.Details}).Error
}

func (r *InventorySourceRepository) SourceSecret(ctx context.Context, id string) (string, error) {
	var model InventorySourceModel
	if err := r.db.WithContext(ctx).First(&model, "id = ?", id).Error; err != nil {
		return "", err
	}
	if len(model.SecretCiphertext) == 0 {
		return "", nil
	}
	plaintext, err := r.cipher.Decrypt(model.SecretCiphertext)
	return string(plaintext), err
}
