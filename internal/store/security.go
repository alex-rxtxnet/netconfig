package store

import (
	"context"
	"errors"
	"netconfig/internal/domain"
	"time"

	"gorm.io/gorm"
)

type SecuritySettingsModel struct {
	ID            uint `gorm:"primaryKey"`
	Mode          string
	KeyCheck      []byte
	MasterKeyFile string
	UpdatedAt     time.Time
	UpdatedBy     string
}

type SecurityRepository struct{ db *gorm.DB }

func NewSecurityRepository(db *gorm.DB) *SecurityRepository { return &SecurityRepository{db: db} }

func (r *SecurityRepository) Current(ctx context.Context) (domain.SecuritySettings, error) {
	var model SecuritySettingsModel
	err := r.db.WithContext(ctx).First(&model, 1).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.DefaultSecuritySettings(), nil
	}
	if err != nil {
		return domain.SecuritySettings{}, err
	}
	return domain.SecuritySettings{Mode: domain.KeyMode(model.Mode), KeyCheck: model.KeyCheck, MasterKeyFile: model.MasterKeyFile, UpdatedAt: model.UpdatedAt, UpdatedBy: model.UpdatedBy}, nil
}

func (r *SecurityRepository) Save(ctx context.Context, settings domain.SecuritySettings) error {
	if !settings.Mode.Valid() {
		return errors.New("invalid master key mode")
	}
	model := SecuritySettingsModel{ID: 1, Mode: string(settings.Mode), KeyCheck: settings.KeyCheck, MasterKeyFile: settings.MasterKeyFile, UpdatedAt: settings.UpdatedAt, UpdatedBy: settings.UpdatedBy}
	return r.db.WithContext(ctx).Save(&model).Error
}
