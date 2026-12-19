package api

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestBuildStorageMismatchReport(t *testing.T) {
	directory := t.TempDir()
	db, err := gorm.Open(sqlite.Open(filepath.Join(directory, "report.db")), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("CREATE TABLE device_models (id TEXT PRIMARY KEY)").Error; err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"alpha", "orphan-db"} {
		if err := db.Exec("INSERT INTO device_models VALUES (?)", id).Error; err != nil {
			t.Fatal(err)
		}
	}
	dataRoot := filepath.Join(directory, "data")
	for _, name := range []string{".git", "alpha", "orphan-git", ".temporary"} {
		if err := os.MkdirAll(filepath.Join(dataRoot, name), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dataRoot, "root-file"), []byte("ignored"), 0o600); err != nil {
		t.Fatal(err)
	}
	report, err := buildStorageMismatchReport(db, dataRoot)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(report.DevicesWithoutGit, []string{"orphan-db"}) {
		t.Fatalf("report=%#v", report)
	}
	if !slices.Equal(report.GitWithoutDevices, []string{"orphan-git"}) {
		t.Fatalf("report=%#v", report)
	}
}
