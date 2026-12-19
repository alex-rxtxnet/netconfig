package store

import (
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"netconfig/internal/domain"
	"testing"
	"time"
)

func TestRunRepositoryPersistsCommandResults(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&RunModel{}, &CommandResultModel{}); err != nil {
		t.Fatal(err)
	}
	repo := NewRunRepository(db)
	run := domain.Run{ID: "run-1", DeviceID: "dev-1", Status: domain.RunRunning}
	if err := repo.Create(t.Context(), &run); err != nil {
		t.Fatal(err)
	}
	run.Status = domain.RunPartial
	run.Transport, run.Port = "telnet", 23
	run.Attempts = []domain.ConnectionAttempt{{Transport: "ssh-jump", Port: 6522, Status: "failed", Stage: "jump_auth", JumpHostID: "lab-jump", JumpHostName: "Lab", JumpHostAddress: "192.0.2.20", JumpHostPort: 22, ErrorCode: "jump_authentication"}, {Transport: "telnet", Port: 23, Status: "success", Stage: "ready"}}
	run.Results = []domain.CommandResult{{CommandID: "config", Session: 2, Status: domain.CommandFailed, ErrorCode: "timeout", ParserStatus: "error", ParserErrorCode: "row_shape", ParserErrorMessage: "unexpected row", ParserRowCount: 0}}
	if err := repo.Finish(t.Context(), &run); err != nil {
		t.Fatal(err)
	}
	got, err := repo.Get(t.Context(), "run-1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != domain.RunPartial || len(got.Results) != 1 || got.Results[0].Session != 2 {
		t.Fatalf("unexpected run: %#v", got)
	}
	if got.Transport != "telnet" || got.Port != 23 || len(got.Attempts) != 2 || got.Attempts[0].Transport != "ssh-jump" || got.Attempts[1].Transport != "telnet" {
		t.Fatalf("attempts not persisted: %#v", got)
	}
	if got.Results[0].ParserStatus != "error" || got.Results[0].ParserErrorCode != "row_shape" || got.Results[0].ParserErrorMessage != "unexpected row" {
		t.Fatalf("parser result not persisted: %#v", got.Results[0])
	}
	if got.Attempts[0].Stage != "jump_auth" || got.Attempts[0].JumpHostID != "lab-jump" || got.Attempts[0].JumpHostPort != 22 || got.Attempts[1].Stage != "ready" {
		t.Fatalf("jump metadata not persisted: %#v", got.Attempts)
	}
}

func TestRunRepositoryLatestByDevicesIncludesResults(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:run_latest_details?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&RunModel{}, &CommandResultModel{}); err != nil {
		t.Fatal(err)
	}
	repo := NewRunRepository(db)
	run := domain.Run{ID: "latest", DeviceID: "dev-1", Status: domain.RunPartial, StartedAt: time.Now(), FinishedAt: time.Now(), Results: []domain.CommandResult{{CommandID: "config", Status: domain.CommandFailed, ErrorCode: "timeout"}}}
	if err := repo.Create(t.Context(), &run); err != nil {
		t.Fatal(err)
	}
	if err := repo.Finish(t.Context(), &run); err != nil {
		t.Fatal(err)
	}
	latest, err := repo.LatestByDevices(t.Context(), []string{"dev-1"})
	if err != nil {
		t.Fatal(err)
	}
	if len(latest["dev-1"].Results) != 1 || latest["dev-1"].Results[0].ErrorCode != "timeout" {
		t.Fatalf("latest results missing: %#v", latest["dev-1"])
	}
}

func TestRunRepositoryStatisticsAggregatesPeriodAndLatestRuns(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:run_statistics_dashboard?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&RunModel{}, &CommandResultModel{}); err != nil {
		t.Fatal(err)
	}
	repo := NewRunRepository(db)
	now := time.Date(2026, 11, 17, 12, 0, 0, 0, time.UTC)
	window, err := domain.NewStatisticsWindow("7d", "UTC", now)
	if err != nil {
		t.Fatal(err)
	}
	runs := []domain.Run{
		{ID: "old", DeviceID: "dev-1", Status: domain.RunSuccess, StartedAt: now.AddDate(0, 0, -8), FinishedAt: now.AddDate(0, 0, -8)},
		{ID: "changed", DeviceID: "dev-1", Status: domain.RunSuccess, StartedAt: now.Add(-2 * time.Hour), FinishedAt: now.Add(-2 * time.Hour)},
		{ID: "failed", DeviceID: "dev-1", Status: domain.RunFailed, StartedAt: now.Add(-time.Hour), FinishedAt: now.Add(-time.Hour), Attempts: []domain.ConnectionAttempt{{Status: "failed", ErrorCode: "authentication_failed"}}},
		{ID: "running", DeviceID: "dev-1", Status: domain.RunRunning, StartedAt: now},
		{ID: "partial", DeviceID: "dev-2", Status: domain.RunPartial, StartedAt: now.Add(-time.Hour), FinishedAt: now.Add(-time.Hour), Results: []domain.CommandResult{{CommandID: "config", Status: domain.CommandFailed, ErrorCode: "timeout"}, {CommandID: "resource", Status: domain.CommandSuccess, ParserStatus: "error", ParserErrorCode: "row_shape"}}},
	}
	for i := range runs {
		run := runs[i]
		if err := repo.Create(t.Context(), &run); err != nil {
			t.Fatal(err)
		}
		if run.Status != domain.RunQueued && run.Status != domain.RunRunning {
			if err := repo.Finish(t.Context(), &run); err != nil {
				t.Fatal(err)
			}
		}
	}
	got, err := repo.Statistics(t.Context(), window)
	if err != nil {
		t.Fatal(err)
	}
	if got.Total != 4 || got.Changed != 1 {
		t.Fatalf("totals=%+v", got)
	}
	if got.Latest["dev-1"].ID != "failed" || got.Latest["dev-2"].ID != "partial" {
		t.Fatalf("latest=%+v", got.Latest)
	}
	if len(got.Daily) != 7 || got.Daily[6].Failed != 1 || got.Daily[6].Partial != 1 || got.Daily[6].Success != 1 {
		t.Fatalf("daily=%+v", got.Daily)
	}
	counts := map[string]int{}
	for _, item := range got.Errors {
		counts[item.Category] = item.Count
	}
	if counts["authentication"] != 1 || counts["command"] != 1 || counts["parser"] != 1 {
		t.Fatalf("errors=%+v", got.Errors)
	}
}

func TestRunRepositoryStatisticsLatestTieBreak(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:run_statistics_ties?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&RunModel{}, &CommandResultModel{}); err != nil {
		t.Fatal(err)
	}
	repo := NewRunRepository(db)
	finished := time.Date(2026, 11, 17, 12, 0, 0, 0, time.UTC)
	for _, run := range []domain.Run{
		{ID: "early", DeviceID: "dev-1", Status: domain.RunSuccess, StartedAt: finished.Add(-2 * time.Hour), FinishedAt: finished},
		{ID: "a", DeviceID: "dev-1", Status: domain.RunFailed, StartedAt: finished.Add(-time.Hour), FinishedAt: finished},
		{ID: "b", DeviceID: "dev-1", Status: domain.RunPartial, StartedAt: finished.Add(-time.Hour), FinishedAt: finished},
	} {
		run := run
		if err := repo.Create(t.Context(), &run); err != nil {
			t.Fatal(err)
		}
	}
	window, _ := domain.NewStatisticsWindow("7d", "UTC", finished)
	got, err := repo.Statistics(t.Context(), window)
	if err != nil {
		t.Fatal(err)
	}
	if got.Latest["dev-1"].ID != "b" {
		t.Fatalf("latest=%+v", got.Latest["dev-1"])
	}
}

func TestRunRepositoryStatisticsEmpty(t *testing.T) {
	db, err := gorm.Open(sqlite.Open("file:run_statistics_empty?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&RunModel{}, &CommandResultModel{}); err != nil {
		t.Fatal(err)
	}
	window, _ := domain.NewStatisticsWindow("7d", "UTC", time.Date(2026, 11, 17, 12, 0, 0, 0, time.UTC))
	got, err := NewRunRepository(db).Statistics(t.Context(), window)
	if err != nil {
		t.Fatal(err)
	}
	if got.Total != 0 || got.Changed != 0 || len(got.Daily) != 7 || len(got.Errors) != 0 || len(got.Latest) != 0 {
		t.Fatalf("statistics=%+v", got)
	}
}
