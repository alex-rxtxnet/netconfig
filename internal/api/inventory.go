package api

import (
	"context"
	"net/http"
	"netconfig/internal/domain"
)

type InventoryStore interface {
	ListSourceDevices(context.Context, bool) ([]domain.DeviceConfig, error)
}

type InventoryHandler struct {
	mux   *http.ServeMux
	store InventoryStore
}

func NewInventoryHandler(store InventoryStore) *InventoryHandler {
	h := &InventoryHandler{mux: http.NewServeMux(), store: store}
	h.mux.HandleFunc("GET /api/v1/admin/inventory", h.list)
	h.mux.HandleFunc("/api/v1/admin/inventory/{id}", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusMethodNotAllowed)
	})
	return h
}

func (h *InventoryHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) { h.mux.ServeHTTP(w, r) }

func (h *InventoryHandler) list(w http.ResponseWriter, r *http.Request) {
	items, err := h.store.ListSourceDevices(r.Context(), false)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "cannot list inventory"})
		return
	}
	writeJSON(w, http.StatusOK, items)
}
