package store

import (
	"context"
	"fmt"
	"time"

	"gorm.io/gorm"
)

type ProfileModel struct {
	ID        string `gorm:"primaryKey"`
	Version   int    `gorm:"primaryKey"`
	YAML      string `gorm:"not null"`
	Active    bool   `gorm:"index"`
	UpdatedBy string
	UpdatedAt time.Time
}
type ProfileRecord struct {
	ID        string    `json:"id"`
	YAML      string    `json:"yaml"`
	UpdatedBy string    `json:"updated_by"`
	Version   int       `json:"version"`
	Active    bool      `json:"active"`
	UpdatedAt time.Time `json:"updated_at"`
}
type ProfileRepository struct{ db *gorm.DB }

func NewProfileRepository(db *gorm.DB) *ProfileRepository { return &ProfileRepository{db: db} }
func (r *ProfileRepository) ListProfiles(ctx context.Context) ([]ProfileRecord, error) {
	var models []ProfileModel
	if err := r.db.WithContext(ctx).Where("active = ?", true).Order("id").Find(&models).Error; err != nil {
		return nil, err
	}
	items := make([]ProfileRecord, len(models))
	for i, m := range models {
		items[i] = ProfileRecord{ID: m.ID, YAML: m.YAML, Version: m.Version, Active: m.Active, UpdatedBy: m.UpdatedBy, UpdatedAt: m.UpdatedAt}
	}
	return items, nil
}
func (r *ProfileRepository) SaveProfile(ctx context.Context, id, yaml, username string, active bool) (ProfileRecord, error) {
	var record ProfileRecord
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var version int
		if err := tx.Model(&ProfileModel{}).Where("id = ?", id).Select("COALESCE(MAX(version),0)").Scan(&version).Error; err != nil {
			return err
		}
		if active {
			if err := tx.Model(&ProfileModel{}).Where("id = ?", id).Update("active", false).Error; err != nil {
				return err
			}
		}
		m := ProfileModel{ID: id, Version: version + 1, YAML: yaml, Active: active, UpdatedBy: username, UpdatedAt: time.Now().UTC()}
		if err := tx.Create(&m).Error; err != nil {
			return err
		}
		record = ProfileRecord{ID: m.ID, YAML: m.YAML, Version: m.Version, Active: m.Active, UpdatedBy: m.UpdatedBy, UpdatedAt: m.UpdatedAt}
		return nil
	})
	return record, err
}

func (r *ProfileRepository) DeleteProfile(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var versions int64
		if err := tx.Model(&ProfileModel{}).Where("id = ? AND active = ?", id, true).Count(&versions).Error; err != nil {
			return err
		}
		if versions == 0 {
			return gorm.ErrRecordNotFound
		}
		var count int64
		if err := tx.Model(&DeviceModel{}).Where("profile_name = ?", id).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return fmt.Errorf("%w: profile is referenced by devices", ErrRecordInUse)
		}
		if err := tx.Model(&AssignmentRuleModel{}).Where("profile_name = ?", id).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return fmt.Errorf("%w: profile is referenced by assignment rules", ErrRecordInUse)
		}
		return tx.Model(&ProfileModel{}).Where("id = ?", id).Update("active", false).Error
	})
}
