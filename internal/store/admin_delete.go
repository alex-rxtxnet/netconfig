package store

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"
)

var ErrRecordInUse = errors.New("record is in use")

func deleteByID(tx *gorm.DB, model any, id string) error {
	result := tx.Delete(model, "id = ?", id)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *InventorySourceRepository) DeleteSource(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var count int64
		if err := tx.Model(&DeviceModel{}).Where("source_id = ?", id).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return fmt.Errorf("%w: source is referenced by devices", ErrRecordInUse)
		}
		if err := tx.Model(&AssignmentRuleModel{}).Where("source_id = ?", id).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return fmt.Errorf("%w: source is referenced by assignment rules", ErrRecordInUse)
		}
		runs := tx.Model(&InventorySyncRunModel{}).Select("id").Where("source_id = ?", id)
		if err := tx.Where("run_id IN (?)", runs).Delete(&InventorySyncErrorModel{}).Error; err != nil {
			return err
		}
		if err := tx.Where("source_id = ?", id).Delete(&InventorySyncRunModel{}).Error; err != nil {
			return err
		}
		return deleteByID(tx, &InventorySourceModel{}, id)
	})
}

func (r *InventorySourceRepository) DeleteCredentialGroup(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var count int64
		if err := tx.Model(&DeviceModel{}).Where("credential_group_id = ?", id).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return fmt.Errorf("%w: credential group is referenced by devices", ErrRecordInUse)
		}
		if err := tx.Model(&AssignmentRuleModel{}).Where("credential_group_id = ?", id).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return fmt.Errorf("%w: credential group is referenced by assignment rules", ErrRecordInUse)
		}
		return deleteByID(tx, &CredentialGroupModel{}, id)
	})
}

func (r *InventorySourceRepository) DeleteAssignmentRule(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return deleteByID(tx, &AssignmentRuleModel{}, id)
	})
}
