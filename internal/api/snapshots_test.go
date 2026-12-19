package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"netconfig/internal/githistory"
	"strings"
	"testing"
)

type historyFake struct{}

func (historyFake) Versions(context.Context, string, string) ([]githistory.VersionInfo, error) {
	return []githistory.VersionInfo{{ID: "version-1", Message: "snapshot"}}, nil
}
func (historyFake) Commands(_ context.Context, device string) ([]string, error) {
	if device != "dev-1" {
		return nil, errNotFound
	}
	return []string{"config", "ports"}, nil
}
func (historyFake) ContentAt(_ context.Context, version, device, command string) ([]byte, error) {
	if version != "version-1" || device != "dev-1" || command != "config" {
		return nil, errNotFound
	}
	return []byte("interface ether1\n"), nil
}
func (historyFake) ParsedAt(_ context.Context, version, device, command string) ([]byte, error) {
	if version != "version-1" || device != "dev-1" || command != "config" {
		return nil, githistory.ErrParsedNotFound
	}
	return []byte(`{"status":"success","columns":["port"],"rows":[{"port":"eth1"}],"row_count":1}`), nil
}
func (historyFake) Diff(_ context.Context, from, to, path string) (string, error) {
	if from != "version-0" || to != "version-1" || path != "dev-1/config.txt" {
		return "", errNotFound
	}
	return "-old\n+new\n", nil
}

type historyMissingParsedFake struct{ historyFake }

func (historyMissingParsedFake) ParsedAt(context.Context, string, string, string) ([]byte, error) {
	return nil, githistory.ErrParsedNotFound
}

func TestSnapshotIncludesParsed(t *testing.T) {
	handler := NewSnapshotHandler(historyFake{})
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/devices/dev-1/commands/config/snapshot?version=version-1", nil))
	if body := response.Body.String(); response.Code != http.StatusOK || !strings.Contains(body, `"parsed_state":"available"`) || !strings.Contains(body, `"port":"eth1"`) {
		t.Fatalf("%d %s", response.Code, body)
	}
}

func TestSnapshotDistinguishesMissingParsed(t *testing.T) {
	handler := NewSnapshotHandler(historyMissingParsedFake{})
	handler.SetParserConfigured(func(string, string) bool { return false })
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/devices/dev-1/commands/config/snapshot?version=version-1", nil))
	if body := response.Body.String(); response.Code != http.StatusOK || !strings.Contains(body, `"parsed_state":"not_configured"`) || !strings.Contains(body, "interface ether1") {
		t.Fatalf("%d %s", response.Code, body)
	}
	handler.SetParserConfigured(func(string, string) bool { return true })
	response = httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/devices/dev-1/commands/config/snapshot?version=version-1", nil))
	if body := response.Body.String(); !strings.Contains(body, `"parsed_state":"not_stored"`) {
		t.Fatalf("%d %s", response.Code, body)
	}
}

func TestCommandsRejectsUnsafeDevice(t *testing.T) {
	handler := NewSnapshotHandler(historyFake{})
	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/api/v1/devices/invalid/commands", nil)
	request.SetPathValue("device", "../dev")
	handler.commands(response, request)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("status=%d body=%s", response.Code, response.Body.String())
	}
}

func TestSnapshotEndpoints(t *testing.T) {
	handler := NewSnapshotHandler(historyFake{})
	tests := []struct{ path, want string }{
		{"/api/v1/devices/dev-1/commands", `"ports"`},
		{"/api/v1/devices/dev-1/commands/config/versions", "version-1"},
		{"/api/v1/devices/dev-1/commands/config/snapshot?version=version-1", "interface ether1"},
		{"/api/v1/devices/dev-1/commands/config/diff?from=version-0&to=version-1", "+new"},
	}
	for _, test := range tests {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, test.path, nil))
		if response.Code != http.StatusOK {
			t.Fatalf("%s: status=%d body=%s", test.path, response.Code, response.Body.String())
		}
		if body := response.Body.String(); !strings.Contains(body, test.want) {
			t.Fatalf("%s: body=%q", test.path, body)
		}
	}
}
