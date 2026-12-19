package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"netconfig/internal/domain"
	"netconfig/internal/transport"
	"testing"
	"time"
)

type runStore struct{ runs map[string]domain.Run }

func (s *runStore) Create(_ context.Context, run *domain.Run) error {
	s.runs[run.ID] = *run
	return nil
}
func (s *runStore) Finish(_ context.Context, run *domain.Run) error {
	s.runs[run.ID] = *run
	return nil
}
func (s *runStore) Get(_ context.Context, id string) (domain.Run, error) {
	run, ok := s.runs[id]
	if !ok {
		return run, errNotFound
	}
	return run, nil
}
func (s *runStore) ListByDevice(_ context.Context, deviceID string) ([]domain.Run, error) {
	var result []domain.Run
	for _, run := range s.runs {
		if run.DeviceID == deviceID {
			result = append(result, run)
		}
	}
	return result, nil
}
func (s *runStore) LatestByDevices(_ context.Context, deviceIDs []string) (map[string]domain.Run, error) {
	latest := make(map[string]domain.Run, len(deviceIDs))
	for _, id := range deviceIDs {
		for _, run := range s.runs {
			if run.DeviceID == id {
				latest[id] = run
			}
		}
	}
	return latest, nil
}

type collectorFunc func(context.Context, domain.Device, domain.Profile, string, transport.Target) (domain.Run, error)

func (f collectorFunc) Collect(ctx context.Context, device domain.Device, profile domain.Profile, id string, target transport.Target) (domain.Run, error) {
	return f(ctx, device, profile, id, target)
}

func TestHealthAndGetRun(t *testing.T) {
	store := &runStore{runs: map[string]domain.Run{"run-1": {ID: "run-1", DeviceID: "dev-1", Status: domain.RunUnchanged}}}
	handler := NewHandler(store, nil, nil, nil, nil)
	request := httptest.NewRequest(http.MethodGet, "/api/v1/runs/run-1", nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status=%d", response.Code)
	}
	var run domain.Run
	if err := json.NewDecoder(response.Body).Decode(&run); err != nil {
		t.Fatal(err)
	}
	if run.Status != domain.RunUnchanged {
		t.Fatalf("unexpected run: %#v", run)
	}
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("health status=%d", response.Code)
	}
}

func TestDevicesHaveStableInventoryOrder(t *testing.T) {
	devices := make([]domain.Device, 125)
	for index := range devices {
		devices[index] = domain.Device{ID: "device-" + string(rune(index+1)), Hostname: "router", Vendor: "Cisco"}
	}
	handler := NewHandler(&runStore{runs: map[string]domain.Run{}}, nil, devices, nil, nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/devices?page=2&page_size=50", nil))
	var got DevicePage
	if err := json.NewDecoder(response.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got.Total != 125 || len(got.Items) != 50 || got.Page != 2 || got.Items[0].ID != devices[50].ID {
		t.Fatalf("page=%+v", got)
	}
	if len(got.Vendors) != 1 || got.Vendors[0] != "Cisco" {
		t.Fatalf("vendor facets=%+v", got.Vendors)
	}

	response = httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/devices?q=router&vendor=huawei", nil))
	if err := json.NewDecoder(response.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got.Total != 0 {
		t.Fatalf("expected no matches: %+v", got)
	}
}

func TestListDevicesIncludesLatestRunDetails(t *testing.T) {
	finished := time.Date(2026, 11, 23, 10, 0, 0, 0, time.UTC)
	store := &runStore{runs: map[string]domain.Run{"run-1": {
		ID: "run-1", DeviceID: "dev-1", Status: domain.RunPartial, FinishedAt: finished,
		Attempts: []domain.ConnectionAttempt{{Transport: "ssh", Status: "success"}},
		Results:  []domain.CommandResult{{CommandID: "config", Status: domain.CommandUnchanged}, {CommandID: "version", Status: domain.CommandFailed}},
	}}}
	handler := NewHandler(store, nil, []domain.Device{{ID: "dev-1", Hostname: "core"}}, nil, nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/devices", nil))
	var page DevicePage
	if err := json.NewDecoder(response.Body).Decode(&page); err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 1 || len(page.Items[0].LastAttempts) != 1 || len(page.Items[0].LastResults) != 2 {
		t.Fatalf("latest run details missing: %#v", page.Items)
	}
}

func TestMissingRunReturns404(t *testing.T) {
	handler := NewHandler(&runStore{runs: map[string]domain.Run{}}, nil, nil, nil, nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/runs/missing", nil))
	if response.Code != http.StatusNotFound {
		t.Fatalf("status=%d", response.Code)
	}
}

func TestInventoryRuntimeUpdatesDevicesAndTargets(t *testing.T) {
	handler := NewHandler(&runStore{runs: map[string]domain.Run{}}, nil, nil, nil, nil)
	device := domain.Device{ID: "chr-1", Hostname: "old", Address: "192.0.2.1", ProfileName: "mikrotik"}
	target := transport.Target{Method: "ssh", Address: "192.0.2.1", Port: 22, Username: "admin"}
	handler.UpsertDevice(device, target)
	device.Hostname = "new"
	device.Address = "192.0.2.2"
	target.Address = device.Address
	handler.UpsertDevice(device, target)
	gotDevice, gotTarget, ok := handler.DeviceTarget("chr-1")
	if !ok || gotDevice.Hostname != "new" || gotTarget.Address != "192.0.2.2" {
		t.Fatalf("runtime was not updated: %+v %+v %v", gotDevice, gotTarget, ok)
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/devices", nil))
	var page DevicePage
	if err := json.NewDecoder(response.Body).Decode(&page); err != nil {
		t.Fatal(err)
	}
	if page.Total != 1 || page.Items[0].Hostname != "new" {
		t.Fatalf("unexpected devices: %+v", page)
	}
	handler.SetDeviceActive("chr-1", false)
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/devices", nil))
	if err := json.NewDecoder(response.Body).Decode(&page); err != nil {
		t.Fatal(err)
	}
	if page.Total != 0 {
		t.Fatalf("disabled device is still visible: %+v", page)
	}
	if _, _, ok = handler.DeviceTarget("chr-1"); ok {
		t.Fatal("disabled device target remains available")
	}
}

type statisticsRunStore struct {
	runStore
	statistics domain.RunStatistics
	err        error
	window     domain.StatisticsWindow
}

func (s *statisticsRunStore) Statistics(_ context.Context, window domain.StatisticsWindow) (domain.RunStatistics, error) {
	s.window = window
	return s.statistics, s.err
}

func TestStatisticsReturnsOperationalDashboard(t *testing.T) {
	finished := time.Date(2026, 11, 17, 10, 0, 0, 0, time.UTC)
	store := &statisticsRunStore{runStore: runStore{runs: map[string]domain.Run{}}, statistics: domain.RunStatistics{
		Total: 3, Changed: 1,
		Daily:  []domain.DailyRunStatistics{{Day: "2026-11-17", Success: 1, Failed: 1}},
		Errors: []domain.ErrorStatistics{{Category: "authentication", Count: 1}},
		Latest: map[string]domain.Run{
			"ok":  {ID: "r1", DeviceID: "ok", Status: domain.RunUnchanged, FinishedAt: finished},
			"bad": {ID: "r2", DeviceID: "bad", Status: domain.RunFailed, FinishedAt: finished, Attempts: []domain.ConnectionAttempt{{Status: "failed", ErrorCode: "authentication_failed", ErrorMessage: "authentication failed"}}},
		},
	}}
	handler := NewHandler(store, nil, []domain.Device{{ID: "ok", Hostname: "core"}, {ID: "bad", Hostname: "edge", Address: "192.0.2.2"}, {ID: "new", Hostname: "new"}}, nil, nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/statistics?period=7d&timezone=UTC", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
	var got struct {
		Devices        int `json:"devices"`
		Runs           int `json:"runs"`
		Changed        int `json:"changed"`
		Healthy        int `json:"healthy"`
		Problems       int `json:"problems"`
		NeverPolled    int `json:"never_polled"`
		ProblemDevices []struct {
			ID       string `json:"id"`
			Hostname string `json:"hostname"`
			Address  string `json:"address"`
			Status   string `json:"status"`
			Category string `json:"category"`
			Message  string `json:"message"`
		} `json:"problem_devices"`
	}
	if err := json.NewDecoder(response.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got.Devices != 3 || got.Runs != 3 || got.Changed != 1 || got.Healthy != 1 || got.Problems != 1 || got.NeverPolled != 1 {
		t.Fatalf("summary=%+v", got)
	}
	if len(got.ProblemDevices) != 1 || got.ProblemDevices[0].ID != "bad" || got.ProblemDevices[0].Category != "authentication" || got.ProblemDevices[0].Message != "authentication failed" {
		t.Fatalf("problems=%+v", got.ProblemDevices)
	}
}

func TestStatisticsRejectsInvalidWindow(t *testing.T) {
	for _, target := range []string{"/api/v1/statistics?period=1h", "/api/v1/statistics?timezone=Mars%2FOlympus"} {
		handler := NewHandler(&statisticsRunStore{}, nil, nil, nil, nil)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, target, nil))
		if response.Code != http.StatusBadRequest {
			t.Fatalf("%s status=%d", target, response.Code)
		}
	}
}

func TestStatisticsUsesDefaultWindow(t *testing.T) {
	store := &statisticsRunStore{statistics: domain.RunStatistics{Total: 17, Changed: 4, Latest: map[string]domain.Run{}}}
	handler := NewHandler(store, nil, []domain.Device{{ID: "one"}, {ID: "two"}}, nil, nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/statistics", nil))
	if response.Code != http.StatusOK || len(store.window.Days) != 7 || store.window.Location.String() != "UTC" {
		t.Fatalf("status=%d window=%+v", response.Code, store.window)
	}
	var got struct {
		Devices     int `json:"devices"`
		Runs        int `json:"runs"`
		Changed     int `json:"changed"`
		NeverPolled int `json:"never_polled"`
	}
	if err := json.NewDecoder(response.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got.Devices != 2 || got.Runs != 17 || got.Changed != 4 || got.NeverPolled != 2 {
		t.Fatalf("statistics=%+v", got)
	}
}

func TestStatisticsReturnsStoreError(t *testing.T) {
	handler := NewHandler(&statisticsRunStore{err: errors.New("database unavailable")}, nil, nil, nil, nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/statistics", nil))
	if response.Code != http.StatusInternalServerError {
		t.Fatalf("status=%d", response.Code)
	}
}

func TestDevicesSortAndAdaptivePageSize(t *testing.T) {
	devices := []domain.Device{
		{ID: "b", Hostname: "zeta", Vendor: "Cisco"},
		{ID: "a", Hostname: "alpha", Vendor: "MikroTik"},
		{ID: "c", Hostname: "middle", Vendor: "Cisco"},
	}
	handler := NewHandler(&runStore{runs: map[string]domain.Run{}}, nil, devices, nil, nil)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/devices?page_size=2&sort=hostname&direction=asc", nil))
	var got DevicePage
	if err := json.NewDecoder(response.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got.PageSize != 2 || got.Total != 3 || len(got.Items) != 2 || got.Items[0].Hostname != "alpha" || got.Items[1].Hostname != "middle" {
		t.Fatalf("unexpected sorted page: %+v", got)
	}
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/devices?sort=vendor&direction=desc", nil))
	if err := json.NewDecoder(response.Body).Decode(&got); err != nil {
		t.Fatal(err)
	}
	if got.Items[0].ID != "a" || got.Items[1].ID != "b" || got.Items[2].ID != "c" {
		t.Fatalf("descending sort is unstable for equal values: %+v", got.Items)
	}
}

func TestRemoveProfileDeletesOnlyRuntimeEntry(t *testing.T) {
	handler := NewHandler(nil, nil, nil, map[string]domain.Profile{"mikrotik": {Name: "MikroTik"}, "cisco": {Name: "Cisco"}}, nil)
	handler.RemoveProfile("mikrotik")
	handler.mu.Lock()
	defer handler.mu.Unlock()
	if _, ok := handler.profiles["mikrotik"]; ok {
		t.Fatal("profile still in runtime")
	}
	if _, ok := handler.profiles["cisco"]; !ok {
		t.Fatal("unrelated profile removed")
	}
}
