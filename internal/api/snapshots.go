package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"netconfig/internal/githistory"
	"netconfig/internal/outputparse"
	"strings"
)

type SnapshotHistory interface {
	Commands(context.Context, string) ([]string, error)
	Versions(context.Context, string, string) ([]githistory.VersionInfo, error)
	ContentAt(context.Context, string, string, string) ([]byte, error)
	ParsedAt(context.Context, string, string, string) ([]byte, error)
	Diff(context.Context, string, string, string) (string, error)
}

type SnapshotHandler struct {
	history          SnapshotHistory
	mux              *http.ServeMux
	parserConfigured func(string, string) bool
}

func NewSnapshotHandler(history SnapshotHistory) *SnapshotHandler {
	h := &SnapshotHandler{history: history, mux: http.NewServeMux()}
	h.mux.HandleFunc("GET /api/v1/devices/{device}/commands", h.commands)
	h.mux.HandleFunc("GET /api/v1/devices/{device}/commands/{command}/versions", h.versions)
	h.mux.HandleFunc("GET /api/v1/devices/{device}/commands/{command}/snapshot", h.snapshot)
	h.mux.HandleFunc("GET /api/v1/devices/{device}/commands/{command}/diff", h.diff)
	return h
}

func (h *SnapshotHandler) SetParserConfigured(resolver func(string, string) bool) {
	h.parserConfigured = resolver
}

func (h *SnapshotHandler) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	h.mux.ServeHTTP(writer, request)
}

func (h *SnapshotHandler) commands(writer http.ResponseWriter, request *http.Request) {
	device := request.PathValue("device")
	if device == "" || strings.Contains(device, "..") || strings.ContainsAny(device, "/\\") {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": "invalid device id"})
		return
	}
	commands, err := h.history.Commands(request.Context(), device)
	if err != nil {
		writeJSON(writer, http.StatusInternalServerError, map[string]string{"error": "cannot list snapshot commands"})
		return
	}
	writeJSON(writer, http.StatusOK, commands)
}

func (h *SnapshotHandler) versions(writer http.ResponseWriter, request *http.Request) {
	versions, err := h.history.Versions(request.Context(), request.PathValue("device"), request.PathValue("command"))
	if err != nil {
		writeJSON(writer, http.StatusInternalServerError, map[string]string{"error": "cannot list snapshot versions"})
		return
	}
	writeJSON(writer, http.StatusOK, versions)
}

func (h *SnapshotHandler) snapshot(writer http.ResponseWriter, request *http.Request) {
	device, command := request.PathValue("device"), request.PathValue("command")
	version := request.URL.Query().Get("version")
	content, err := h.history.ContentAt(request.Context(), version, device, command)
	if err != nil {
		writeJSON(writer, http.StatusNotFound, map[string]string{"error": "snapshot version not found"})
		return
	}
	response := struct {
		Content     string              `json:"content"`
		ParsedState string              `json:"parsed_state"`
		Parsed      *outputparse.Result `json:"parsed"`
	}{Content: string(content), ParsedState: "not_stored"}
	parsedContent, parsedErr := h.history.ParsedAt(request.Context(), version, device, command)
	if parsedErr == nil {
		var parsed outputparse.Result
		if err := json.Unmarshal(parsedContent, &parsed); err != nil || (parsed.Status != "success" && parsed.Status != "error") {
			writeJSON(writer, http.StatusInternalServerError, map[string]string{"error": "cannot read parsed snapshot"})
			return
		}
		response.ParsedState, response.Parsed = "available", &parsed
	} else if errors.Is(parsedErr, githistory.ErrParsedNotFound) {
		if h.parserConfigured != nil && !h.parserConfigured(device, command) {
			response.ParsedState = "not_configured"
		}
	} else {
		writeJSON(writer, http.StatusInternalServerError, map[string]string{"error": "cannot read parsed snapshot"})
		return
	}
	writeJSON(writer, http.StatusOK, response)
}

func (h *SnapshotHandler) diff(writer http.ResponseWriter, request *http.Request) {
	path := request.PathValue("device") + "/" + request.PathValue("command") + ".txt"
	diff, err := h.history.Diff(request.Context(), request.URL.Query().Get("from"), request.URL.Query().Get("to"), path)
	if err != nil {
		writeJSON(writer, http.StatusNotFound, map[string]string{"error": "cannot compare snapshot versions"})
		return
	}
	writeJSON(writer, http.StatusOK, map[string]string{"diff": diff})
}
