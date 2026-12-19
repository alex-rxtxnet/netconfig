package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"netconfig/internal/domain"
	"netconfig/internal/transport"
	"strconv"
	"strings"
	"testing"
)

type profileTestStore struct{ events []domain.LogEvent }

func (s *profileTestStore) ListProfiles(context.Context) ([]ProfileRecord, error) { return nil, nil }
func (s *profileTestStore) SaveProfile(context.Context, string, string, string, bool) (ProfileRecord, error) {
	return ProfileRecord{}, nil
}
func (s *profileTestStore) DeleteProfile(context.Context, string) error { return nil }
func (s *profileTestStore) AddLog(_ context.Context, event domain.LogEvent) error {
	s.events = append(s.events, event)
	return nil
}

type profileTestDialer struct{}

func (profileTestDialer) Dial(context.Context, transport.Target) (transport.Session, error) {
	return profileTestSession{}, nil
}

type profileTestSession struct{}

func (profileTestSession) Run(context.Context, string) ([]byte, error) {
	return []byte("password=secret"), nil
}
func (profileTestSession) Close() error { return nil }

type profileOutputDialer struct{ output string }

func (d profileOutputDialer) Dial(context.Context, transport.Target) (transport.Session, error) {
	return profileOutputSession(d.output), nil
}

type profileOutputSession string

func (s profileOutputSession) Run(context.Context, string) ([]byte, error) { return []byte(s), nil }
func (profileOutputSession) Close() error                                  { return nil }

type profileCapturingDialer struct{ targets []transport.Target }

func (d *profileCapturingDialer) Dial(_ context.Context, target transport.Target) (transport.Session, error) {
	d.targets = append(d.targets, target)
	return profileTestSession{}, nil
}

func TestProfileTestResolvesEnableCredentialFromUnsavedProfile(t *testing.T) {
	devices := map[string]domain.Device{"sw1": {ID: "sw1", ProfileName: "cisco"}}
	targets := map[string]transport.Target{"sw1": {Address: "192.0.2.1"}}
	runtime := NewHandler(nil, nil, []domain.Device{devices["sw1"]}, nil, targets)
	dialer := &profileCapturingDialer{}
	handler := NewProfileHandler(&profileTestStore{}, runtime, dialer, devices, targets, nil)
	handler.SetTargetResolver(func(_ context.Context, _ string, parsed domain.Profile) (transport.Target, error) {
		return transport.Target{Address: "192.0.2.1", EnablePasswords: []string{parsed.Enable.CredentialID}}, nil
	})
	request := httptest.NewRequest(http.MethodPost, "/api/v1/admin/profiles/test", strings.NewReader(`{"device_id":"sw1","yaml":"name: Cisco\nenable:\n  enabled: true\n  credential_id: selected-enable\ncommands_per_session: 0\nmax_batches: 1\ncommands:\n  - id: config\n    command: show run\n    output: config.txt\n"}`))
	request = request.WithContext(context.WithValue(request.Context(), userKey{}, domain.User{Username: "admin"}))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK || len(dialer.targets) != 1 || len(dialer.targets[0].EnablePasswords) != 1 || dialer.targets[0].EnablePasswords[0] != "selected-enable" {
		t.Fatalf("unsaved profile credential was not resolved: %d %#v %s", response.Code, dialer.targets, response.Body.String())
	}
}

func TestProfileSaveRefreshesDeviceTargets(t *testing.T) {
	runtime := NewHandler(nil, nil, nil, nil, nil)
	handler := NewProfileHandler(&profileTestStore{}, runtime, profileTestDialer{}, nil, nil, nil)
	var refreshed string
	handler.SetTargetRefresher(func(_ context.Context, profileID string) error { refreshed = profileID; return nil })
	request := httptest.NewRequest(http.MethodPut, "/api/v1/admin/profiles/cisco", strings.NewReader(`{"yaml":"name: Cisco\ncommands_per_session: 0\nmax_batches: 1\ncommands:\n  - id: config\n    command: show run\n    output: config.txt\n"}`))
	request = request.WithContext(context.WithValue(request.Context(), userKey{}, domain.User{Username: "admin"}))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK || refreshed != "cisco" {
		t.Fatalf("profile targets were not refreshed: %d %q %s", response.Code, refreshed, response.Body.String())
	}
}

func TestProfileTestAcceptsDeviceID(t *testing.T) {
	devices := map[string]domain.Device{"chr-lab": {ID: "chr-lab", ProfileName: "test"}}
	targets := map[string]transport.Target{"chr-lab": {Address: "192.0.2.1"}}
	runtime := NewHandler(nil, nil, []domain.Device{devices["chr-lab"]}, nil, targets)
	profileStore := &profileTestStore{}
	handler := NewProfileHandler(profileStore, runtime, profileTestDialer{}, devices, targets, nil)
	request := httptest.NewRequest(http.MethodPost, "/api/v1/admin/profiles/test", strings.NewReader(`{
		"device_id":"chr-lab",
		"yaml":"name: Test\ncommands_per_session: 0\nmax_batches: 1\nreplacements:\n  - pattern: '(password=)[^ ]+'\n    replacement: '${1}XXXXX'\ncommands:\n  - id: config\n    command: show config\n    output: config.txt\n    required: false\n"
	}`))
	request = request.WithContext(context.WithValue(request.Context(), userKey{}, domain.User{Username: "admin"}))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("profile test: got %d, want %d: %s", response.Code, http.StatusOK, response.Body.String())
	}
	if !strings.Contains(response.Body.String(), `"device_id":"chr-lab"`) {
		t.Fatalf("selected device missing from result: %s", response.Body.String())
	}
	if !strings.Contains(response.Body.String(), `"data":"cGFzc3dvcmQ9WFhYWFg="`) {
		t.Fatalf("sanitized command output missing from result: %s", response.Body.String())
	}
	if len(profileStore.events) != 1 || profileStore.events[0].Result != "success" {
		t.Fatalf("successful profile validation must be audited as success: %+v", profileStore.events)
	}
}

func runParsedProfileTest(t *testing.T, output, strict string) *httptest.ResponseRecorder {
	t.Helper()
	device := domain.Device{ID: "sw1", ProfileName: "test"}
	runtime := NewHandler(nil, nil, []domain.Device{device}, nil, map[string]transport.Target{"sw1": {Address: "192.0.2.1"}})
	handler := NewProfileHandler(&profileTestStore{}, runtime, profileOutputDialer{output: output}, nil, nil, nil)
	yaml := "name: Test\ncommands_per_session: 0\nmax_batches: 1\ncommands:\n  - id: ports\n    command: show ports\n    output: ports.txt\n    parser:\n      enabled: true\n      operations:\n        - type: delimited_rows\n          delimiter: ','\n          strict: " + strict + "\n          columns: [{name: port}, {name: status}]\n"
	body := `{"device_id":"sw1","yaml":` + strconv.Quote(yaml) + `}`
	request := httptest.NewRequest(http.MethodPost, "/api/v1/admin/profiles/test", strings.NewReader(body))
	request = request.WithContext(context.WithValue(request.Context(), userKey{}, domain.User{Username: "admin"}))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}

func TestProfileTestReturnsParsedPreview(t *testing.T) {
	response := runParsedProfileTest(t, "eth1,up\n", "true")
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"parser_status":"success"`) || !strings.Contains(response.Body.String(), `"port":"eth1"`) || !strings.Contains(response.Body.String(), `"status":"up"`) {
		t.Fatalf("%d %s", response.Code, response.Body.String())
	}
}

func TestProfileTestParserErrorDoesNotClearRawData(t *testing.T) {
	response := runParsedProfileTest(t, "eth1\n", "true")
	body := response.Body.String()
	if response.Code != http.StatusOK || !strings.Contains(body, `"parser_status":"error"`) || !strings.Contains(body, `"code":"row_shape"`) || !strings.Contains(body, `"data":"ZXRoMQo="`) || !strings.Contains(body, `"status":"success"`) {
		t.Fatalf("%d %s", response.Code, body)
	}
}
