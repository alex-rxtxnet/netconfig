package inventory

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	_ "github.com/mattn/go-sqlite3"
)

func TestSettingStringPreservesNumericJSONPort(t *testing.T) {
	config := SourceConfig{Settings: map[string]any{"port": float64(3307)}}
	if got := settingString(config, "port"); got != "3307" {
		t.Fatalf("numeric port changed to %q", got)
	}
}

func TestSQLiteMapsRowsFromConfiguredFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "inventory.db")
	db, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec("CREATE TABLE devices (id TEXT, name TEXT, ip_address TEXT, vendor TEXT, model TEXT)"); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Exec("INSERT INTO devices VALUES ('7', 'sw1', '192.0.2.7', 'Cisco', 'C9300')"); err != nil {
		t.Fatal(err)
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}

	config := SourceConfig{
		ID: "sqlite", Type: "sqlite",
		Settings: map[string]any{"path": path, "query": "SELECT * FROM devices"},
		Mapping:  FieldMapping{ExternalID: "id", Hostname: "name", Address: "ip_address", Vendor: "vendor", Model: "model"},
	}
	records, err := (SQLReader{}).Read(context.Background(), config, "")
	if err != nil || len(records) != 1 || records[0].Hostname != "sw1" || records[0].Address != "192.0.2.7" {
		t.Fatalf("unexpected SQLite rows: %v %#v", err, records)
	}
}

func TestMySQLUsesReadOnlyRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT").WillReturnRows(sqlmock.NewRows([]string{"name", "ip_address"}).AddRow("sw2", "192.0.2.8"))
	mock.ExpectRollback()
	config := SourceConfig{ID: "mysql", Type: "mysql", Settings: map[string]any{"query": "SELECT name, ip_address FROM devices"}, Mapping: FieldMapping{Hostname: "name", Address: "ip_address"}}
	records, err := (SQLReader{DB: db}).Read(context.Background(), config, "")
	if err != nil || len(records) != 1 || records[0].ExternalID != "sw2" {
		t.Fatalf("unexpected MySQL rows: %v %#v", err, records)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
