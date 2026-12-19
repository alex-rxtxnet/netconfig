package api

import (
	"context"
	"errors"
	"net/http"
	"netconfig/internal/configsearch"
	"netconfig/internal/domain"
	"strconv"
	"strings"
	"time"
)

type ConfigurationSearcher interface {
	Search(context.Context, configsearch.Request) (configsearch.Response, error)
}

type searchHandler struct {
	searcher ConfigurationSearcher
	audit    AuditStore
}

func NewSearchHandler(searcher ConfigurationSearcher, audit AuditStore) http.Handler {
	h := &searchHandler{searcher: searcher, audit: audit}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/config-search", h.search)
	return mux
}

func (h *searchHandler) search(writer http.ResponseWriter, request *http.Request) {
	values := request.URL.Query()
	input := configsearch.Request{Query: values.Get("q"), Scope: configsearch.Scope(values.Get("scope")), Device: values.Get("device"), Command: values.Get("command"), Cursor: values.Get("cursor")}
	var err error
	if values.Get("limit") != "" {
		input.Limit, err = strconv.Atoi(values.Get("limit"))
		if err != nil {
			writeJSON(writer, http.StatusBadRequest, map[string]string{"error": "invalid search parameters"})
			return
		}
	}
	for name, target := range map[string]**time.Time{"from": &input.From, "to": &input.To} {
		if values.Get(name) == "" {
			continue
		}
		parsed, parseErr := time.Parse(time.RFC3339, values.Get(name))
		if parseErr != nil {
			writeJSON(writer, http.StatusBadRequest, map[string]string{"error": "invalid search parameters"})
			return
		}
		*target = &parsed
	}
	invalid := strings.TrimSpace(input.Query) == "" || (input.Scope != configsearch.Current && input.Scope != configsearch.History)
	invalid = invalid || (input.Scope == configsearch.Current && (input.From != nil || input.To != nil))
	invalid = invalid || (input.From != nil && input.To != nil && input.From.After(*input.To))
	for _, value := range []string{input.Device, input.Command} {
		invalid = invalid || strings.Contains(value, "..") || strings.ContainsAny(value, "/\\")
	}
	if invalid {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": "invalid search parameters"})
		return
	}
	ctx, cancel := context.WithTimeout(request.Context(), 30*time.Second)
	defer cancel()
	response, err := h.searcher.Search(ctx, input)
	username := "unknown"
	if user, ok := request.Context().Value(userKey{}).(domain.User); ok {
		username = user.Username
	}
	if err != nil {
		Audit(request.Context(), h.audit, "configuration.search", "failed", username, "configurations", "", "scope="+string(input.Scope))
		status := http.StatusInternalServerError
		message := "configuration search failed"
		if errors.Is(err, configsearch.ErrInvalidRequest) {
			status, message = http.StatusBadRequest, "invalid search parameters"
		}
		if errors.Is(err, context.DeadlineExceeded) {
			status, message = http.StatusGatewayTimeout, "configuration search timed out; narrow the filters"
		}
		writeJSON(writer, status, map[string]string{"error": message})
		return
	}
	Audit(request.Context(), h.audit, "configuration.search", "success", username, "configurations", "", "scope="+string(input.Scope))
	writeJSON(writer, http.StatusOK, response)
}
