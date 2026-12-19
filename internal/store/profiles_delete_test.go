package store

import (
	"context"
	"errors"
	"testing"

	"gorm.io/gorm"
)

func TestDeleteProfileDeactivatesAllVersions(t *testing.T) {
	db, _ := Open(context.Background(), "file:delete_profile_free?mode=memory&cache=shared")
	repo := NewProfileRepository(db)
	if _, err := repo.SaveProfile(context.Background(), "mikrotik", "name: one\ncommands: []\n", "admin", true); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.SaveProfile(context.Background(), "mikrotik", "name: two\ncommands: []\n", "admin", true); err != nil {
		t.Fatal(err)
	}
	if err := repo.DeleteProfile(context.Background(), "mikrotik"); err != nil {
		t.Fatal(err)
	}
	var active, versions int64
	db.Model(&ProfileModel{}).Where("id = ? AND active = ?", "mikrotik", true).Count(&active)
	db.Model(&ProfileModel{}).Where("id = ?", "mikrotik").Count(&versions)
	if active != 0 || versions != 2 {
		t.Fatalf("active=%d versions=%d", active, versions)
	}
}

func TestDeleteProfileRejectsRuleAndPreservesActiveVersion(t *testing.T) {
	db, _ := Open(context.Background(), "file:delete_profile_rule?mode=memory&cache=shared")
	repo := NewProfileRepository(db)
	if _, err := repo.SaveProfile(context.Background(), "mikrotik", "name: one\ncommands: []\n", "admin", true); err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&AssignmentRuleModel{ID: "rule", ProfileName: "mikrotik"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := repo.DeleteProfile(context.Background(), "mikrotik"); !errors.Is(err, ErrRecordInUse) {
		t.Fatalf("want ErrRecordInUse, got %v", err)
	}
	items, _ := repo.ListProfiles(context.Background())
	if len(items) != 1 {
		t.Fatal("active profile was removed")
	}
}

func TestDeleteProfileRejectsDevice(t *testing.T) {
	db, _ := Open(context.Background(), "file:delete_profile_device?mode=memory&cache=shared")
	repo := NewProfileRepository(db)
	if _, err := repo.SaveProfile(context.Background(), "mikrotik", "name: one\ncommands: []\n", "admin", true); err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&DeviceModel{ID: "sw1", Hostname: "sw1", ProfileName: "mikrotik"}).Error; err != nil {
		t.Fatal(err)
	}
	if err := repo.DeleteProfile(context.Background(), "mikrotik"); !errors.Is(err, ErrRecordInUse) {
		t.Fatalf("want ErrRecordInUse, got %v", err)
	}
}

func TestDeleteProfileReturnsNotFound(t *testing.T) {
	db, _ := Open(context.Background(), "file:delete_profile_missing?mode=memory&cache=shared")
	if err := NewProfileRepository(db).DeleteProfile(context.Background(), "missing"); !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("want gorm.ErrRecordNotFound, got %v", err)
	}
}
