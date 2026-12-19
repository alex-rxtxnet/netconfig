package store

import (
	"context"
	"errors"
	"testing"
	"time"

	"netconfig/internal/domain"
	"netconfig/internal/secret"

	"gorm.io/gorm"
)

func deleteTestRepository(t *testing.T, name string) (*InventorySourceRepository, *gorm.DB) {
	t.Helper()
	db, err := Open(context.Background(), "file:"+name+"?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	cipher, err := secret.NewCipher(make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	return NewInventorySourceRepository(db, cipher), db
}

func TestDeleteSourceRemovesSyncHistory(t *testing.T) {
	repo, db := deleteTestRepository(t, "delete_source_free")
	source := domain.SourceConfig{ID: "csv", Name: "CSV", Type: "csv", MissingPolicy: "disable", Mapping: domain.FieldMapping{Hostname: "name", Address: "ip"}}
	if _, err := repo.SaveSource(context.Background(), source, nil); err != nil {
		t.Fatal(err)
	}
	run := InventorySyncRunModel{ID: "run-1", SourceID: "csv", Status: "success", StartedAt: time.Now()}
	if err := db.Create(&run).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&InventorySyncErrorModel{RunID: "run-1", Code: "test"}).Error; err != nil {
		t.Fatal(err)
	}

	if err := repo.DeleteSource(context.Background(), "csv"); err != nil {
		t.Fatal(err)
	}
	var sources, runs, syncErrors int64
	db.Model(&InventorySourceModel{}).Count(&sources)
	db.Model(&InventorySyncRunModel{}).Count(&runs)
	db.Model(&InventorySyncErrorModel{}).Count(&syncErrors)
	if sources != 0 || runs != 0 || syncErrors != 0 {
		t.Fatalf("not deleted: sources=%d runs=%d errors=%d", sources, runs, syncErrors)
	}
}

func TestDeleteSourceRejectsRule(t *testing.T) {
	repo, db := deleteTestRepository(t, "delete_source_rule")
	if err := db.Create(&InventorySourceModel{ID: "csv", Name: "CSV", SettingsJSON: "{}", MappingJSON: `{}`}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&AssignmentRuleModel{ID: "rule", SourceID: "csv"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := repo.DeleteSource(context.Background(), "csv"); !errors.Is(err, ErrRecordInUse) {
		t.Fatalf("want ErrRecordInUse, got %v", err)
	}
	if err := db.First(&InventorySourceModel{}, "id = ?", "csv").Error; err != nil {
		t.Fatal("dependent source was deleted")
	}
}

func TestDeleteSourceRejectsDevice(t *testing.T) {
	repo, db := deleteTestRepository(t, "delete_source_device")
	if err := db.Create(&InventorySourceModel{ID: "csv", Name: "CSV", SettingsJSON: "{}", MappingJSON: `{}`}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&DeviceModel{ID: "sw1", Hostname: "sw1", SourceID: "csv"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := repo.DeleteSource(context.Background(), "csv"); !errors.Is(err, ErrRecordInUse) {
		t.Fatalf("want ErrRecordInUse, got %v", err)
	}
}

func TestDeleteCredentialGroupRejectsDeviceAndDeletesFreeGroup(t *testing.T) {
	repo, _ := deleteTestRepository(t, "delete_group_device")
	password := "never-log-this"
	if _, err := repo.SaveCredentialGroup(context.Background(), domain.CredentialGroup{ID: "used", Name: "Used", Username: "admin"}, &password); err != nil {
		t.Fatal(err)
	}
	if err := repo.db.Create(&DeviceModel{ID: "sw1", Hostname: "sw1", CredentialGroupID: "used"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := repo.DeleteCredentialGroup(context.Background(), "used"); !errors.Is(err, ErrRecordInUse) {
		t.Fatalf("want ErrRecordInUse, got %v", err)
	}
	if _, err := repo.SaveCredentialGroup(context.Background(), domain.CredentialGroup{ID: "free", Name: "Free", Username: "admin"}, nil); err != nil {
		t.Fatal(err)
	}
	if err := repo.DeleteCredentialGroup(context.Background(), "free"); err != nil {
		t.Fatal(err)
	}
}

func TestDeleteCredentialGroupRejectsRule(t *testing.T) {
	repo, db := deleteTestRepository(t, "delete_group_rule")
	if err := db.Create(&CredentialGroupModel{ID: "group", Name: "Group"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&AssignmentRuleModel{ID: "rule", CredentialGroupID: "group"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := repo.DeleteCredentialGroup(context.Background(), "group"); !errors.Is(err, ErrRecordInUse) {
		t.Fatalf("want ErrRecordInUse, got %v", err)
	}
}

func TestDeleteAssignmentRuleDoesNotDeleteRelatedRows(t *testing.T) {
	repo, db := deleteTestRepository(t, "delete_rule")
	if err := db.Create(&CredentialGroupModel{ID: "group", Name: "Group"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&AssignmentRuleModel{ID: "rule", CredentialGroupID: "group"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := repo.DeleteAssignmentRule(context.Background(), "rule"); err != nil {
		t.Fatal(err)
	}
	var groups int64
	db.Model(&CredentialGroupModel{}).Count(&groups)
	if groups != 1 {
		t.Fatal("related credential group was deleted")
	}
}

func TestDeleteAdminRecordsReturnsNotFound(t *testing.T) {
	repo, _ := deleteTestRepository(t, "delete_not_found")
	for name, remove := range map[string]func() error{
		"source": func() error { return repo.DeleteSource(context.Background(), "missing") },
		"group":  func() error { return repo.DeleteCredentialGroup(context.Background(), "missing") },
		"rule":   func() error { return repo.DeleteAssignmentRule(context.Background(), "missing") },
	} {
		t.Run(name, func(t *testing.T) {
			if err := remove(); !errors.Is(err, gorm.ErrRecordNotFound) {
				t.Fatalf("want gorm.ErrRecordNotFound, got %v", err)
			}
		})
	}
}
