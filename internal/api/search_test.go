package api

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"netconfig/internal/configsearch"
	"netconfig/internal/domain"
	"strings"
	"testing"
)

type searchFake struct {
	request  configsearch.Request
	response configsearch.Response
	err      error
}

func (f *searchFake) Search(_ context.Context, request configsearch.Request) (configsearch.Response, error) {
	f.request = request
	return f.response, f.err
}

type searchAuditFake struct{ events []domain.LogEvent }

func (f *searchAuditFake) AddLog(_ context.Context, event domain.LogEvent) error {
	f.events = append(f.events, event)
	return nil
}

func TestConfigSearchEndpoint(t *testing.T) {
	fake := &searchFake{response: configsearch.Response{Matches: []configsearch.SearchMatch{{DeviceID: "sw-1", CommandID: "config", Match: configsearch.Match{Line: 4, Text: "interface"}}}}}
	audit := &searchAuditFake{}
	handler := NewSearchHandler(fake, audit)
	request := httptest.NewRequest(http.MethodGet, "/api/v1/config-search?q=Interface&scope=history&device=sw-1&command=config&from=2026-01-01T00%3A00%3A00Z&to=2026-01-02T00%3A00%3A00Z&limit=20", nil)
	request = request.WithContext(context.WithValue(request.Context(), userKey{}, domain.User{Username: "viewer"}))
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
	}
	if body := response.Body.String(); !strings.Contains(body, `"matches"`) || !strings.Contains(body, `"line":4`) {
		t.Fatalf("body = %s", body)
	}
	if fake.request.Query != "Interface" || fake.request.Scope != configsearch.History || fake.request.From == nil || fake.request.Limit != 20 {
		t.Fatalf("request = %#v", fake.request)
	}
	if len(audit.events) != 1 || audit.events[0].Details != "scope=history" || strings.Contains(audit.events[0].Details, "Interface") {
		t.Fatalf("audit = %#v", audit.events)
	}
}

func TestConfigSearchValidation(t *testing.T) {
	paths := []string{
		"/api/v1/config-search?scope=current",
		"/api/v1/config-search?q=x",
		"/api/v1/config-search?q=x&scope=bad",
		"/api/v1/config-search?q=x&scope=current&from=2026-01-01T00%3A00%3A00Z",
		"/api/v1/config-search?q=x&scope=history&from=2026-01-03T00%3A00%3A00Z&to=2026-01-02T00%3A00%3A00Z",
		"/api/v1/config-search?q=x&scope=current&device=..",
		"/api/v1/config-search?q=x&scope=current&limit=bad",
	}
	for _, path := range paths {
		response := httptest.NewRecorder()
		NewSearchHandler(&searchFake{}, nil).ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
		if response.Code != http.StatusBadRequest {
			t.Fatalf("%s: status = %d", path, response.Code)
		}
	}
}

func TestConfigSearchSafeErrors(t *testing.T) {
	for _, test := range []struct {
		err    error
		status int
	}{{errors.New("/secret/root is corrupt"), 500}, {context.DeadlineExceeded, 504}} {
		response := httptest.NewRecorder()
		NewSearchHandler(&searchFake{err: test.err}, nil).ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/config-search?q=x&scope=current", nil))
		if response.Code != test.status || strings.Contains(response.Body.String(), "secret/root") {
			t.Fatalf("status = %d, body = %s", response.Code, response.Body.String())
		}
	}
}
