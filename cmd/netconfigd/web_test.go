package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWebUIServesBuiltApplication(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "assets"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "index.html"), []byte("<!doctype html><title>NetConfig</title>"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "assets", "app.js"), []byte("console.log('netconfig')"), 0o600); err != nil {
		t.Fatal(err)
	}
	api := http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.URL.Path == "/healthz" {
			writer.Header().Set("Content-Type", "application/json")
			_, _ = writer.Write([]byte(`{"status":"ok"}`))
			return
		}
		http.Error(writer, "api route", http.StatusTeapot)
	})
	handler := withWebUI(api, root)

	for _, path := range []string{"/", "/devices/123", "/assets/app.js"} {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
		if response.Code != http.StatusOK {
			t.Fatalf("%s: status=%d", path, response.Code)
		}
		if path == "/assets/app.js" && !strings.Contains(response.Body.String(), "console.log") {
			t.Fatalf("asset was not served: %s", response.Body.String())
		}
		if path != "/assets/app.js" && !strings.Contains(response.Body.String(), "NetConfig") {
			t.Fatalf("SPA index was not served for %s: %s", path, response.Body.String())
		}
	}

	for _, path := range []string{"/healthz", "/api/v1/unknown"} {
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
		if path == "/healthz" && response.Code != http.StatusOK {
			t.Fatalf("health status=%d", response.Code)
		}
		if path == "/api/v1/unknown" && (response.Code != http.StatusTeapot || strings.Contains(response.Body.String(), "NetConfig")) {
			t.Fatalf("unknown API was replaced by HTML: status=%d body=%s", response.Code, response.Body.String())
		}
	}
}

func TestWebUIWithoutRootLeavesAPIUnchanged(t *testing.T) {
	api := http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		writer.WriteHeader(http.StatusNoContent)
	})
	response := httptest.NewRecorder()
	withWebUI(api, "").ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/", nil))
	if response.Code != http.StatusNoContent {
		t.Fatalf("status=%d", response.Code)
	}
}
