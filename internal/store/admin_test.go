package store

import (
	"context"
	"testing"
	"time"

	"netconfig/internal/domain"
)

func TestSettingsLanguageRoundTrip(t *testing.T) {
	db, err := Open(t.Context(), "file:settings_language?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	repo := NewAdminRepository(db)
	settings := domain.DefaultCollectionSettings()
	if settings.Language != "en" {
		t.Fatalf("default language=%q", settings.Language)
	}
	settings.Language = "ru"
	if err := repo.SaveSettings(t.Context(), settings); err != nil {
		t.Fatal(err)
	}
	loaded, err := repo.CurrentSettings(t.Context())
	if err != nil || loaded.Language != "ru" {
		t.Fatalf("language=%q err=%v", loaded.Language, err)
	}
}

func TestListLogsSortsAcrossPagesAndRejectsUnknownColumns(t *testing.T) {
	db, err := Open(context.Background(), "file:log_sorting?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	repo := NewAdminRepository(db)
	base := time.Date(2026, 11, 9, 10, 0, 0, 0, time.UTC)
	for _, event := range []domain.LogEvent{
		{ID: "1", Time: base, Username: "zoe", Action: "auth.login", Result: "success"},
		{ID: "2", Time: base.Add(time.Minute), Username: "alex", Action: "auth.login", Result: "success"},
		{ID: "3", Time: base.Add(2 * time.Minute), Username: "mike", Action: "auth.login", Result: "success"},
	} {
		if err := repo.AddLog(context.Background(), event); err != nil {
			t.Fatal(err)
		}
	}
	items, total, err := repo.ListLogs(context.Background(), "", "", "", "", 1, 2, "username", "asc")
	if err != nil || total != 3 {
		t.Fatalf("unexpected page: total=%d err=%v", total, err)
	}
	if len(items) != 2 || items[0].Username != "alex" || items[1].Username != "mike" {
		t.Fatalf("logs were not globally sorted: %+v", items)
	}
	items, _, err = repo.ListLogs(context.Background(), "", "", "", "", 2, 2, "username", "asc")
	if err != nil || len(items) != 1 || items[0].Username != "zoe" {
		t.Fatalf("second sorted page is wrong: %+v err=%v", items, err)
	}
	items, _, err = repo.ListLogs(context.Background(), "", "", "", "", 1, 10, "username; DROP TABLE logs", "desc")
	if err != nil || len(items) != 3 || items[0].ID != "3" {
		t.Fatalf("unsafe sort did not fall back to time: %+v err=%v", items, err)
	}
}
