package store

import (
	"context"
	"netconfig/internal/domain"
	"path/filepath"
	"testing"
	"time"
)

func TestSecurityRepositoryDefaultsToFile(t *testing.T) {
	db, err := Open(context.Background(), "file:"+filepath.Join(t.TempDir(), "security.db"))
	if err != nil {
		t.Fatal(err)
	}
	settings, err := NewSecurityRepository(db).Current(context.Background())
	if err != nil || settings.Mode != domain.KeyModeFile || len(settings.KeyCheck) != 0 {
		t.Fatalf("unexpected defaults: %#v %v", settings, err)
	}
}

func TestSecurityRepositoryRoundTrip(t *testing.T) {
	db, err := Open(context.Background(), "file:"+filepath.Join(t.TempDir(), "security.db"))
	if err != nil {
		t.Fatal(err)
	}
	repo := NewSecurityRepository(db)
	now := time.Now().UTC().Truncate(time.Second)
	expected := domain.SecuritySettings{Mode: domain.KeyModeManual, KeyCheck: []byte{1, 2, 3}, MasterKeyFile: "/run/secrets/netconfig_master_key", UpdatedAt: now, UpdatedBy: "admin"}
	if err := repo.Save(context.Background(), expected); err != nil {
		t.Fatal(err)
	}
	actual, err := repo.Current(context.Background())
	if err != nil || actual.Mode != expected.Mode || actual.MasterKeyFile != expected.MasterKeyFile || actual.UpdatedBy != "admin" || string(actual.KeyCheck) != string(expected.KeyCheck) {
		t.Fatalf("unexpected settings: %#v %v", actual, err)
	}
	var count int64
	if err := db.Model(&SecuritySettingsModel{}).Count(&count).Error; err != nil || count != 1 {
		t.Fatalf("singleton count=%d err=%v", count, err)
	}
	var columns []string
	if err := db.Raw("SELECT name FROM pragma_table_info('security_settings')").Scan(&columns).Error; err != nil {
		t.Fatal(err)
	}
	for _, column := range columns {
		if column == "master_key" {
			t.Fatal("master key column must not exist")
		}
	}
}
