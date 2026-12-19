package inventory

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestValidateReadOnlyQuery(t *testing.T) {
	valid := []string{
		"SELECT name,ip_address FROM devices",
		"WITH d AS (SELECT 1) SELECT * FROM d",
		"SELECT '; DELETE FROM devices' AS note",
		"-- read-only comment\nSELECT * FROM devices",
	}
	invalid := []string{
		"DELETE FROM devices", "SELECT 1; DROP TABLE devices", "UPDATE devices SET name='x'",
		"COPY devices TO STDOUT", "WITH d AS (DELETE FROM devices RETURNING *) SELECT * FROM d",
	}
	for _, query := range valid {
		if err := ValidateReadOnlyQuery(query); err != nil {
			t.Errorf("rejected valid query %q: %v", query, err)
		}
	}
	for _, query := range invalid {
		if err := ValidateReadOnlyQuery(query); err == nil {
			t.Errorf("accepted unsafe query %q", query)
		}
	}
}

func TestPostgresMapsRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	mock.ExpectBegin()
	rows := sqlmock.NewRows([]string{"id", "name", "ip_address", "manufacturer", "device_type"}).AddRow("7", "sw1", "192.0.2.7", "Cisco", "C9300")
	mock.ExpectQuery("SELECT").WillReturnRows(rows)
	mock.ExpectRollback()
	reader := PostgresReader{DB: db}
	config := SourceConfig{ID: "sql", Settings: map[string]any{"query": "SELECT * FROM devices"}, Mapping: FieldMapping{ExternalID: "id", Hostname: "name", Address: "ip_address", Vendor: "manufacturer", Model: "device_type"}}
	records, err := reader.Read(context.Background(), config, "")
	if err != nil || len(records) != 1 || records[0].ExternalID != "7" || records[0].Hostname != "sw1" {
		t.Fatalf("unexpected rows: %v %#v", err, records)
	}
	if err = mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
