package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"netconfig/internal/domain"
	"strings"
	"testing"
)

type languageAdminStore struct{ settings domain.CollectionSettings }

func (s *languageAdminStore) AddLog(context.Context, domain.LogEvent) error { return nil }
func (s *languageAdminStore) ListLogs(context.Context, string, string, string, string, int, int, string, string) ([]domain.LogEvent, int64, error) {
	return nil, 0, nil
}
func (s *languageAdminStore) CurrentSettings(context.Context) (domain.CollectionSettings, error) {
	return s.settings, nil
}
func (s *languageAdminStore) SaveSettings(_ context.Context, settings domain.CollectionSettings) error {
	s.settings = settings
	return nil
}

func TestValidateCollectionSettings(t *testing.T) {
	valid := domain.DefaultCollectionSettings()
	if err := ValidateCollectionSettings(valid); err != nil {
		t.Fatal(err)
	}
	for _, language := range []string{"en", "ru", "de", "es", "zh-CN"} {
		s := valid
		s.Language = language
		if err := ValidateCollectionSettings(s); err != nil {
			t.Fatalf("language %q rejected: %v", language, err)
		}
	}
	cases := []func(*domain.CollectionSettings){func(s *domain.CollectionSettings) { s.MaxConcurrent = 0 }, func(s *domain.CollectionSettings) { s.ScheduleTime = "25:00" }, func(s *domain.CollectionSettings) { s.Timezone = "Invalid/Nowhere" }, func(s *domain.CollectionSettings) { s.Retries = 6 }, func(s *domain.CollectionSettings) { s.RunTimeout = 1 }, func(s *domain.CollectionSettings) { s.Language = "fr" }}
	for _, mutate := range cases {
		s := valid
		mutate(&s)
		if ValidateCollectionSettings(s) == nil {
			t.Fatalf("invalid settings accepted: %+v", s)
		}
	}
}

func TestLanguagePreservedAndUIConfig(t *testing.T) {
	settings := domain.DefaultCollectionSettings()
	settings.Language = "ru"
	store := &languageAdminStore{settings: settings}
	handler := NewAdminHandler(store)
	withoutLanguage, _ := json.Marshal(settings)
	var fields map[string]any
	_ = json.Unmarshal(withoutLanguage, &fields)
	delete(fields, "language")
	withoutLanguage, _ = json.Marshal(fields)
	request := httptest.NewRequest(http.MethodPut, "/api/v1/admin/settings", bytes.NewReader(withoutLanguage))
	request = request.WithContext(context.WithValue(request.Context(), userKey{}, domain.User{Username: "admin", Role: domain.RoleAdmin}))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK || store.settings.Language != "ru" {
		t.Fatalf("language was not preserved: status=%d language=%q body=%s", response.Code, store.settings.Language, response.Body.String())
	}
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/ui-config", nil))
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"language":"ru"`) || !strings.Contains(response.Body.String(), `"supported_languages":["en","ru","de","es","zh-CN"]`) || strings.Contains(response.Body.String(), "max_concurrent") {
		t.Fatalf("unexpected public UI config: status=%d body=%s", response.Code, response.Body.String())
	}
}
