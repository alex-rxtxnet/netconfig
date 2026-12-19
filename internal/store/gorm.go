package store

import (
	"context"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func Open(ctx context.Context, dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}
	return db, db.WithContext(ctx).AutoMigrate(&RunModel{}, &CommandResultModel{}, &UserModel{}, &SessionModel{}, &LogEventModel{}, &SettingsModel{}, &ProfileModel{}, &DeviceModel{}, &InventorySourceModel{}, &AssignmentRuleModel{}, &CredentialGroupModel{}, &EnableCredentialModel{}, &JumpHostModel{}, &InventorySyncRunModel{}, &InventorySyncErrorModel{}, &LDAPConfigModel{}, &RadiusServerModel{}, &AuthPolicyModel{}, &ExternalIdentityModel{}, &TOTPChallengeModel{}, &SecuritySettingsModel{})
}
