package api

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

var errTestUnlock = errors.New("invalid")

type testUnlockService struct {
	state    string
	err      error
	calls    int
	sourceIP string
}

func (s *testUnlockService) Status(context.Context) (string, string, string) {
	return "manual", s.state, ""
}
func (s *testUnlockService) Unlock(_ context.Context, _ string, sourceIP string) error {
	s.calls++
	s.sourceIP = sourceIP
	if s.state == "unlocked" {
		return nil
	}
	if s.err == nil {
		s.state = "unlocked"
	}
	return s.err
}

func TestUnlockHandlerLocksOrdinaryAPI(t *testing.T) {
	service := &testUnlockService{state: "locked"}
	handler := NewUnlockHandler(service)
	for _, path := range []string{"/api/v1/devices", "/api/v1/admin/settings", "/api/v1/runs/1"} {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
		if recorder.Code != http.StatusLocked {
			t.Fatalf("%s status=%d", path, recorder.Code)
		}
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), `"state":"locked"`) {
		t.Fatalf("health=%d %s", recorder.Code, recorder.Body.String())
	}
}

func TestUnlockHandlerRejectsCrossOrigin(t *testing.T) {
	handler := NewUnlockHandler(&testUnlockService{state: "locked"})
	request := httptest.NewRequest(http.MethodPost, "/api/v1/security/unlock", bytes.NewBufferString(`{"master_key":"abcd"}`))
	request.Header.Set("Origin", "https://attacker.invalid")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusForbidden {
		t.Fatalf("status=%d", recorder.Code)
	}
}

func TestUnlockHandlerUsesNeutralErrorsAndUnlocksWithoutSession(t *testing.T) {
	service := &testUnlockService{state: "locked", err: errTestUnlock}
	handler := NewUnlockHandler(service)
	handler.SetFailureDelay(0)
	bodies := []string{`{"master_key":"bad"}`, `{"master_key":"0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"}`}
	var expected string
	for _, body := range bodies {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/api/v1/security/unlock", bytes.NewBufferString(body)))
		if recorder.Code != http.StatusUnauthorized {
			t.Fatalf("status=%d", recorder.Code)
		}
		if expected == "" {
			expected = recorder.Body.String()
		} else if recorder.Body.String() != expected {
			t.Fatal("errors differ")
		}
		if strings.Contains(recorder.Body.String(), "0123456789") {
			t.Fatal("key leaked")
		}
	}
	service.err = nil
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/api/v1/security/unlock", bytes.NewBufferString(bodies[1])))
	if recorder.Code != http.StatusOK || recorder.Header().Get("Set-Cookie") != "" {
		t.Fatalf("status=%d cookies=%s", recorder.Code, recorder.Header().Get("Set-Cookie"))
	}
	calls := service.calls
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/api/v1/security/unlock", bytes.NewBufferString(bodies[1])))
	if recorder.Code != http.StatusOK || service.calls != calls {
		t.Fatal("repeat unlock reinitialized service")
	}
}

func TestUnlockHandlerExtractsIPv6SourceAddress(t *testing.T) {
	service := &testUnlockService{state: "locked"}
	handler := NewUnlockHandler(service)
	handler.SetFailureDelay(0)
	request := httptest.NewRequest(http.MethodPost, "/api/v1/security/unlock", bytes.NewBufferString(`{"master_key":"0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"}`))
	request.RemoteAddr = "[2001:db8::1]:4321"
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status=%d", recorder.Code)
	}
	if service.sourceIP != "2001:db8::1" {
		t.Fatalf("source IP=%q", service.sourceIP)
	}
}
