package api

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"netconfig/internal/domain"
	"netconfig/internal/secret"
	"netconfig/internal/store"

	"gorm.io/gorm"
)

func adminDeleteRepository(t *testing.T, name string) (*store.InventorySourceRepository, *gorm.DB) {
	t.Helper()
	db, err := store.Open(context.Background(), "file:"+name+"?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	cipher, err := secret.NewCipher(make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	return store.NewInventorySourceRepository(db, cipher), db
}

func TestInventorySourceDeleteAPI(t *testing.T) {
	repository, db := adminDeleteRepository(t, "api_delete_source")
	states := []bool{}
	handler := NewInventorySourceHandler(repository, fakeSourceSync{states: &states})
	body := `{"id":"csv","name":"CSV","type":"csv","active":true,"mapping":{"hostname":"name","address":"ip"},"missing_policy":"disable"}`
	if response := inventoryRequest(handler, http.MethodPost, "/api/v1/admin/inventory-sources", body); response.Code != http.StatusCreated {
		t.Fatal(response.Body.String())
	}

	response := inventoryRequest(handler, http.MethodDelete, "/api/v1/admin/inventory-sources/csv", "")
	if response.Code != http.StatusNoContent {
		t.Fatalf("delete: %d %s", response.Code, response.Body.String())
	}
	if len(states) != 2 || states[1] {
		t.Fatalf("source not disabled in runtime: %+v", states)
	}
	var logs []store.LogEventModel
	if err := db.Where("action = ? AND subject = ?", "inventory-source.delete", "csv").Find(&logs).Error; err != nil {
		t.Fatal(err)
	}
	if len(logs) != 1 || logs[0].Result != "success" {
		t.Fatalf("audit: %+v", logs)
	}

	response = inventoryRequest(handler, http.MethodDelete, "/api/v1/admin/inventory-sources/csv", "")
	if response.Code != http.StatusNotFound {
		t.Fatalf("missing: %d", response.Code)
	}
}

func TestInventorySourceDeleteAPIRejectsDependency(t *testing.T) {
	repository, db := adminDeleteRepository(t, "api_delete_source_used")
	if err := db.Create(&store.InventorySourceModel{ID: "csv", Name: "CSV", SettingsJSON: "{}", MappingJSON: `{}`}).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Create(&store.AssignmentRuleModel{ID: "rule", SourceID: "csv"}).Error; err != nil {
		t.Fatal(err)
	}
	handler := NewInventorySourceHandler(repository, fakeSourceSync{})
	response := inventoryRequest(handler, http.MethodDelete, "/api/v1/admin/inventory-sources/csv", "")
	if response.Code != http.StatusConflict || !strings.Contains(response.Body.String(), "assignment rules") {
		t.Fatalf("dependency: %d %s", response.Code, response.Body.String())
	}
	var logs []store.LogEventModel
	db.Where("action = ? AND result = ?", "inventory-source.delete", "failed").Find(&logs)
	if len(logs) != 1 {
		t.Fatal("failed deletion was not audited")
	}
}

type failingSourceSync struct{ fakeSourceSync }

func (failingSourceSync) ApplySourceState(context.Context, string, bool) error {
	return errors.New("runtime unavailable")
}

func TestInventorySourceDeleteAPIReportsRuntimeFailure(t *testing.T) {
	repository, db := adminDeleteRepository(t, "api_delete_source_runtime")
	if err := db.Create(&store.InventorySourceModel{ID: "csv", Name: "CSV", SettingsJSON: "{}", MappingJSON: `{}`}).Error; err != nil {
		t.Fatal(err)
	}
	handler := NewInventorySourceHandler(repository, failingSourceSync{})
	response := inventoryRequest(handler, http.MethodDelete, "/api/v1/admin/inventory-sources/csv", "")
	if response.Code != http.StatusInternalServerError || !strings.Contains(response.Body.String(), "source deleted") {
		t.Fatalf("runtime failure: %d %s", response.Code, response.Body.String())
	}
	if err := db.First(&store.InventorySourceModel{}, "id = ?", "csv").Error; !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatal("deleted source was artificially restored")
	}
}

func TestCredentialGroupDeleteAPIHidesSecret(t *testing.T) {
	repository, db := adminDeleteRepository(t, "api_delete_group")
	password := "never-return-this"
	if _, err := repository.SaveCredentialGroup(context.Background(), domain.CredentialGroup{ID: "free", Name: "Free", Username: "admin"}, &password); err != nil {
		t.Fatal(err)
	}
	handler := NewInventorySourceHandler(repository, fakeSourceSync{})
	response := inventoryRequest(handler, http.MethodDelete, "/api/v1/admin/credential-groups/free", "")
	if response.Code != http.StatusNoContent || strings.Contains(response.Body.String(), password) {
		t.Fatalf("delete: %d %s", response.Code, response.Body.String())
	}
	var logs []store.LogEventModel
	db.Where("action = ?", "credential-group.delete").Find(&logs)
	if len(logs) != 1 || strings.Contains(logs[0].Details, password) {
		t.Fatalf("unsafe audit: %+v", logs)
	}
	response = inventoryRequest(handler, http.MethodDelete, "/api/v1/admin/credential-groups/free", "")
	if response.Code != http.StatusNotFound {
		t.Fatalf("missing: %d", response.Code)
	}
}

func TestAssignmentRuleDeleteAPI(t *testing.T) {
	repository, db := adminDeleteRepository(t, "api_delete_rule")
	if err := db.Create(&store.AssignmentRuleModel{ID: "rule", Vendor: "MikroTik"}).Error; err != nil {
		t.Fatal(err)
	}
	handler := NewInventorySourceHandler(repository, fakeSourceSync{})
	response := inventoryRequest(handler, http.MethodDelete, "/api/v1/admin/assignment-rules/rule", "")
	if response.Code != http.StatusNoContent {
		t.Fatalf("delete: %d %s", response.Code, response.Body.String())
	}
	var logs []store.LogEventModel
	db.Where("action = ? AND subject = ?", "assignment-rule.delete", "rule").Find(&logs)
	if len(logs) != 1 || logs[0].Result != "success" {
		t.Fatalf("audit: %+v", logs)
	}
}

type profileDeleteStore struct {
	*store.ProfileRepository
	db *gorm.DB
}

func (s profileDeleteStore) AddLog(_ context.Context, event domain.LogEvent) error {
	return s.db.Create(&store.LogEventModel{ID: event.ID, Time: event.Time, Category: event.Category, Action: event.Action, Result: event.Result, Username: event.Username, Subject: event.Subject, RunID: event.RunID, Details: event.Details}).Error
}

func TestProfileDeleteAPIUpdatesRuntimeAndAudit(t *testing.T) {
	db, _ := store.Open(context.Background(), "file:api_delete_profile?mode=memory&cache=shared")
	repository := store.NewProfileRepository(db)
	if _, err := repository.SaveProfile(context.Background(), "free", "name: Free\ncommands: []\n", "admin", true); err != nil {
		t.Fatal(err)
	}
	profileStore := profileDeleteStore{ProfileRepository: repository, db: db}
	runtime := NewHandler(nil, nil, nil, map[string]domain.Profile{"free": {Name: "Free"}, "other": {Name: "Other"}}, nil)
	handler := NewProfileHandler(profileStore, runtime, nil, nil, nil, nil)
	response := inventoryRequest(handler, http.MethodDelete, "/api/v1/admin/profiles/free", "")
	if response.Code != http.StatusNoContent {
		t.Fatalf("delete: %d %s", response.Code, response.Body.String())
	}
	runtime.mu.Lock()
	_, deleted := runtime.profiles["free"]
	_, preserved := runtime.profiles["other"]
	runtime.mu.Unlock()
	if deleted || !preserved {
		t.Fatal("runtime profile map was not updated correctly")
	}
	var logs []store.LogEventModel
	db.Where("action = ? AND subject = ?", "profile.delete", "free").Find(&logs)
	if len(logs) != 1 || logs[0].Result != "success" {
		t.Fatalf("audit: %+v", logs)
	}
	response = inventoryRequest(handler, http.MethodDelete, "/api/v1/admin/profiles/free", "")
	if response.Code != http.StatusNotFound {
		t.Fatalf("missing: %d", response.Code)
	}
}
