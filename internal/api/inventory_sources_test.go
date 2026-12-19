package api

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"netconfig/internal/domain"
	"netconfig/internal/secret"
	"netconfig/internal/store"
)

type fakeSourceSync struct {
	preview  domain.SyncSummary
	states   *[]bool
	stateErr error
}

func (f fakeSourceSync) Preview(context.Context, string) (domain.SyncSummary, error) {
	return f.preview, nil
}
func (f fakeSourceSync) Sync(context.Context, string, string) (domain.SyncSummary, error) {
	return domain.SyncSummary{Added: 3}, nil
}
func (f fakeSourceSync) ApplySourceState(_ context.Context, _ string, active bool) error {
	if f.states != nil {
		*f.states = append(*f.states, active)
	}
	return nil
}

func TestInventorySourceAPISavesSecretWithoutReturningIt(t *testing.T) {
	db, err := store.Open(context.Background(), "file:api_sources?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	cipher, _ := secret.NewCipher(make([]byte, 32))
	repository := store.NewInventorySourceRepository(db, cipher)
	handler := NewInventorySourceHandler(repository, fakeSourceSync{})
	body := `{"id":"sql","name":"SQL","type":"postgresql","active":true,"settings":{"host":"db.example","query":"SELECT name,ip FROM devices"},"mapping":{"hostname":"name","address":"ip"},"missing_policy":"disable","secret":"db-secret"}`
	response := inventoryRequest(handler, http.MethodPost, "/api/v1/admin/inventory-sources", body)
	if response.Code != http.StatusCreated || strings.Contains(response.Body.String(), "db-secret") || !strings.Contains(response.Body.String(), `"secret_set":true`) {
		t.Fatalf("unexpected response: %d %s", response.Code, response.Body.String())
	}
	loaded, err := repository.SourceSecret(context.Background(), "sql")
	if err != nil || loaded != "db-secret" {
		t.Fatalf("secret not saved: %v", err)
	}
}

func TestCredentialGroupAPIHidesSecret(t *testing.T) {
	db, _ := store.Open(context.Background(), "file:api_credentials?mode=memory&cache=shared")
	cipher, _ := secret.NewCipher(make([]byte, 32))
	handler := NewInventorySourceHandler(store.NewInventorySourceRepository(db, cipher), fakeSourceSync{})
	response := inventoryRequest(handler, http.MethodPost, "/api/v1/admin/credential-groups", `{"id":"network","name":"Network","username":"collector","secret":"group-secret","enable_secrets":["enable-one","enable-two"]}`)
	body := response.Body.String()
	if response.Code != http.StatusCreated || strings.Contains(body, "group-secret") || strings.Contains(body, "enable-one") || strings.Contains(body, "enable-two") || !strings.Contains(body, `"secret_set":true`) || strings.Contains(body, "enable_secret") {
		t.Fatalf("unsafe or legacy credential response: %d %s", response.Code, body)
	}
}

func TestInventorySourceSavePublishesActiveState(t *testing.T) {
	db, err := store.Open(context.Background(), "file:api_source_state?mode=memory&cache=shared")
	if err != nil {
		t.Fatal(err)
	}
	cipher, _ := secret.NewCipher(make([]byte, 32))
	repository := store.NewInventorySourceRepository(db, cipher)
	states := []bool{}
	handler := NewInventorySourceHandler(repository, fakeSourceSync{states: &states})
	body := `{"id":"csv","name":"CSV","type":"csv","active":true,"mapping":{"hostname":"name","address":"ip"},"missing_policy":"disable"}`
	response := inventoryRequest(handler, http.MethodPost, "/api/v1/admin/inventory-sources", body)
	if response.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", response.Code, response.Body.String())
	}
	body = strings.Replace(body, `"active":true`, `"active":false`, 1)
	response = inventoryRequest(handler, http.MethodPut, "/api/v1/admin/inventory-sources/csv", body)
	if response.Code != http.StatusOK {
		t.Fatalf("update: %d %s", response.Code, response.Body.String())
	}
	if len(states) != 2 || !states[0] || states[1] {
		t.Fatalf("source states were not published: %+v", states)
	}
}

func TestAssignmentRulePreservesConnectionMethods(t *testing.T) {
	db, _ := store.Open(context.Background(), "file:api_rule_methods?mode=memory&cache=shared")
	cipher, _ := secret.NewCipher(make([]byte, 32))
	repository := store.NewInventorySourceRepository(db, cipher)
	handler := NewInventorySourceHandler(repository, fakeSourceSync{})
	body := `{"id":"fallback","vendor":"MikroTik","profile_name":"mikrotik","transport":"ssh","port":6522,"methods":[{"transport":"ssh","port":6522},{"transport":"telnet","port":23}]}`
	response := inventoryRequest(handler, http.MethodPost, "/api/v1/admin/assignment-rules", body)
	if response.Code != http.StatusCreated || !strings.Contains(response.Body.String(), `"methods":[{"transport":"ssh","port":6522},{"transport":"telnet","port":23}]`) {
		t.Fatalf("methods not preserved: %d %s", response.Code, response.Body.String())
	}
	rules, err := repository.ListAssignmentRules(context.Background())
	if err != nil || len(rules) != 1 || len(rules[0].Methods) != 2 || rules[0].Methods[1].Port != 23 {
		t.Fatalf("stored methods: %#v %v", rules, err)
	}
}

func TestInventorySourceAcceptsSupportedSQLTypes(t *testing.T) {
	for _, sourceType := range []string{"postgresql", "mysql", "sqlite"} {
		config := domain.SourceConfig{ID: "sql", Name: "SQL", Type: sourceType, MissingPolicy: "disable", Mapping: domain.FieldMapping{Hostname: "name", Address: "ip"}}
		if err := validateSource(config); err != nil {
			t.Errorf("source type %q rejected: %v", sourceType, err)
		}
	}
}

func TestInventorySourcePreviewDoesNotApplyChanges(t *testing.T) {
	db, _ := store.Open(context.Background(), "file:api_source_preview?mode=memory&cache=shared")
	cipher, _ := secret.NewCipher(make([]byte, 32))
	repository := store.NewInventorySourceRepository(db, cipher)
	handler := NewInventorySourceHandler(repository, fakeSourceSync{preview: domain.SyncSummary{Added: 5}})
	response := inventoryRequest(handler, http.MethodPost, "/api/v1/admin/inventory-sources/csv/preview", `{}`)
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"added":5`) {
		t.Fatalf("unexpected preview: %d %s", response.Code, response.Body.String())
	}
}
