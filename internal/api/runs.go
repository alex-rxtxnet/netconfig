package api

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/google/uuid"
	"net/http"
	"netconfig/internal/domain"
	"netconfig/internal/transport"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

var errNotFound = errors.New("not found")

type RunStore interface {
	Get(context.Context, string) (domain.Run, error)
	ListByDevice(context.Context, string) ([]domain.Run, error)
}

type Collector interface {
	Collect(context.Context, domain.Device, domain.Profile, string, transport.Target) (domain.Run, error)
}

type LatestRunStore interface {
	LatestByDevices(context.Context, []string) (map[string]domain.Run, error)
}

type StatisticsRunStore interface {
	Statistics(context.Context, domain.StatisticsWindow) (domain.RunStatistics, error)
}

type ProblemDevice struct {
	ID         string    `json:"id"`
	Hostname   string    `json:"hostname"`
	Address    string    `json:"address"`
	Status     string    `json:"status"`
	FinishedAt time.Time `json:"finished_at"`
	Category   string    `json:"category,omitempty"`
	Message    string    `json:"message,omitempty"`
}

type StatisticsResponse struct {
	Devices        int                         `json:"devices"`
	Runs           int                         `json:"runs"`
	Changed        int                         `json:"changed"`
	Healthy        int                         `json:"healthy"`
	Problems       int                         `json:"problems"`
	NeverPolled    int                         `json:"never_polled"`
	Daily          []domain.DailyRunStatistics `json:"daily"`
	Errors         []domain.ErrorStatistics    `json:"errors"`
	ProblemDevices []ProblemDevice             `json:"problem_devices"`
	UpdatedAt      time.Time                   `json:"updated_at"`
}

type DeviceView struct {
	domain.Device
	LastRun      *time.Time                 `json:"last_run,omitempty"`
	LastStatus   string                     `json:"last_status,omitempty"`
	LastAttempts []domain.ConnectionAttempt `json:"last_attempts,omitempty"`
	LastResults  []domain.CommandResult     `json:"last_results,omitempty"`
}

type DevicePage struct {
	Items    []DeviceView `json:"items"`
	Total    int          `json:"total"`
	Page     int          `json:"page"`
	PageSize int          `json:"page_size"`
	Vendors  []string     `json:"vendors"`
}

type Handler struct {
	mux       *http.ServeMux
	runs      RunStore
	collector Collector
	devices   map[string]domain.Device
	order     []string
	profiles  map[string]domain.Profile
	targets   map[string]transport.Target
	active    map[string]bool
	running   int
	mu        sync.Mutex
	admin     AdminStore
	audit     AuditStore
}

func (h *Handler) SetAdmin(store AdminStore) { h.admin = store; h.audit = store }
func (h *Handler) UpdateProfile(id string, value domain.Profile) {
	h.mu.Lock()
	h.profiles[id] = value
	h.mu.Unlock()
}

func (h *Handler) RemoveProfile(id string) {
	h.mu.Lock()
	delete(h.profiles, id)
	h.mu.Unlock()
}

func (h *Handler) UpsertDevice(device domain.Device, target transport.Target) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, exists := h.devices[device.ID]; !exists {
		h.order = append(h.order, device.ID)
	}
	h.devices[device.ID] = device
	h.targets[device.ID] = target
}

func (h *Handler) SetDeviceActive(id string, active bool) {
	if active {
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.devices, id)
	delete(h.targets, id)
	for i, deviceID := range h.order {
		if deviceID == id {
			h.order = append(h.order[:i], h.order[i+1:]...)
			break
		}
	}
}

func (h *Handler) DeviceTarget(id string) (domain.Device, transport.Target, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	device, ok := h.devices[id]
	return device, h.targets[id], ok
}

func (h *Handler) ParserConfigured(deviceID, commandID string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	device, ok := h.devices[deviceID]
	if !ok {
		return false
	}
	profile, ok := h.profiles[device.ProfileName]
	if !ok {
		return false
	}
	for _, command := range profile.Commands {
		if command.ID == commandID {
			return command.Parser != nil && command.Parser.Enabled
		}
	}
	return false
}

func NewHandler(runs RunStore, collector Collector, devices []domain.Device, profiles map[string]domain.Profile, targets map[string]transport.Target) *Handler {
	if profiles == nil {
		profiles = map[string]domain.Profile{}
	}
	if targets == nil {
		targets = map[string]transport.Target{}
	}
	h := &Handler{mux: http.NewServeMux(), runs: runs, collector: collector, profiles: profiles, targets: targets, active: map[string]bool{}, devices: map[string]domain.Device{}}
	for _, device := range devices {
		h.devices[device.ID] = device
		h.order = append(h.order, device.ID)
	}
	h.mux.HandleFunc("GET /healthz", h.health)
	h.mux.HandleFunc("GET /api/v1/devices", h.listDevices)
	h.mux.HandleFunc("GET /api/v1/statistics", h.statistics)
	h.mux.HandleFunc("GET /api/v1/devices/{id}/runs", h.listRuns)
	h.mux.HandleFunc("GET /api/v1/runs/{id}", h.getRun)
	h.mux.HandleFunc("POST /api/v1/devices/{id}/collect", h.collect)
	return h
}

func (h *Handler) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	h.mux.ServeHTTP(writer, request)
}
func (h *Handler) health(writer http.ResponseWriter, _ *http.Request) {
	writeJSON(writer, http.StatusOK, map[string]string{"status": "ok"})
}
func statisticsErrorCategory(code string) string {
	switch code {
	case "authentication_failed", "target_authentication", "jump_authentication":
		return "authentication"
	case "enable", "enable_failed":
		return "enable"
	case "row_shape", "invalid_regex", "invalid_delimiter", "parser_failed":
		return "parser"
	case "storage", "database", "git":
		return "storage"
	case "timeout", "previous_session_failed", "command_failed":
		return "command"
	case "":
		return "other"
	default:
		return "connection"
	}
}

func problemReason(run domain.Run) (string, string) {
	for index := len(run.Attempts) - 1; index >= 0; index-- {
		attempt := run.Attempts[index]
		if attempt.Status != "success" && attempt.ErrorMessage != "" {
			return statisticsErrorCategory(attempt.ErrorCode), attempt.ErrorMessage
		}
	}
	for _, result := range run.Results {
		if (result.Status == domain.CommandFailed || result.Status == domain.CommandSkipped) && result.ErrorMessage != "" {
			category := statisticsErrorCategory(result.ErrorCode)
			if result.ErrorCode == "" {
				category = "command"
			}
			return category, result.ErrorMessage
		}
	}
	for _, result := range run.Results {
		if result.ParserStatus == "error" && result.ParserErrorMessage != "" {
			return "parser", result.ParserErrorMessage
		}
	}
	return "", ""
}

func (h *Handler) statistics(writer http.ResponseWriter, request *http.Request) {
	store, ok := h.runs.(StatisticsRunStore)
	if !ok {
		writeJSON(writer, http.StatusNotImplemented, map[string]string{"error": "statistics are unavailable"})
		return
	}
	period := request.URL.Query().Get("period")
	if period == "" {
		period = "7d"
	}
	timezone := request.URL.Query().Get("timezone")
	if timezone == "" {
		timezone = "UTC"
	}
	now := time.Now()
	window, err := domain.NewStatisticsWindow(period, timezone, now)
	if err != nil {
		writeJSON(writer, http.StatusBadRequest, map[string]string{"error": "invalid statistics window"})
		return
	}
	statistics, err := store.Statistics(request.Context(), window)
	if err != nil {
		writeJSON(writer, http.StatusInternalServerError, map[string]string{"error": "cannot load statistics"})
		return
	}
	h.mu.Lock()
	devices := make(map[string]domain.Device, len(h.devices))
	for id, device := range h.devices {
		devices[id] = device
	}
	h.mu.Unlock()
	response := StatisticsResponse{Devices: len(devices), Runs: statistics.Total, Changed: statistics.Changed, Daily: statistics.Daily, Errors: statistics.Errors, ProblemDevices: []ProblemDevice{}, UpdatedAt: now.UTC()}
	if response.Daily == nil {
		response.Daily = []domain.DailyRunStatistics{}
	}
	if response.Errors == nil {
		response.Errors = []domain.ErrorStatistics{}
	}
	for id, device := range devices {
		run, exists := statistics.Latest[id]
		if !exists {
			response.NeverPolled++
			continue
		}
		switch run.Status {
		case domain.RunSuccess, domain.RunUnchanged:
			response.Healthy++
		case domain.RunPartial, domain.RunFailed, domain.RunCancelled:
			response.Problems++
			category, message := problemReason(run)
			response.ProblemDevices = append(response.ProblemDevices, ProblemDevice{ID: id, Hostname: device.Hostname, Address: device.Address, Status: string(run.Status), FinishedAt: run.FinishedAt, Category: category, Message: message})
		}
	}
	sort.Slice(response.ProblemDevices, func(i, j int) bool {
		left, right := response.ProblemDevices[i], response.ProblemDevices[j]
		if !left.FinishedAt.Equal(right.FinishedAt) {
			return left.FinishedAt.After(right.FinishedAt)
		}
		if left.Hostname != right.Hostname {
			return left.Hostname < right.Hostname
		}
		return left.ID < right.ID
	})
	writeJSON(writer, http.StatusOK, response)
}

func (h *Handler) listDevices(writer http.ResponseWriter, request *http.Request) {
	query := request.URL.Query()
	page, _ := strconv.Atoi(query.Get("page"))
	if page < 1 {
		page = 1
	}
	pageSize, _ := strconv.Atoi(query.Get("page_size"))
	if pageSize < 1 || pageSize > 100 {
		pageSize = 50
	}
	search := strings.ToLower(strings.TrimSpace(query.Get("q")))
	vendor := strings.ToLower(query.Get("vendor"))
	h.mu.Lock()
	order := append([]string(nil), h.order...)
	devices := make(map[string]domain.Device, len(h.devices))
	for id, device := range h.devices {
		devices[id] = device
	}
	h.mu.Unlock()
	vendorSet := map[string]bool{}
	for _, device := range devices {
		if device.Vendor != "" {
			vendorSet[device.Vendor] = true
		}
	}
	vendors := make([]string, 0, len(vendorSet))
	for name := range vendorSet {
		vendors = append(vendors, name)
	}
	sort.Strings(vendors)
	filtered := make([]domain.Device, 0, len(order))
	for _, id := range order {
		device := devices[id]
		haystack := strings.ToLower(device.ID + " " + device.Hostname + " " + device.Address)
		if search != "" && !strings.Contains(haystack, search) {
			continue
		}
		if vendor != "" && strings.ToLower(device.Vendor) != vendor {
			continue
		}
		filtered = append(filtered, device)
	}
	latest := map[string]domain.Run{}
	if store, ok := h.runs.(LatestRunStore); ok {
		ids := make([]string, len(filtered))
		for index, device := range filtered {
			ids[index] = device.ID
		}
		var err error
		latest, err = store.LatestByDevices(request.Context(), ids)
		if err != nil {
			writeJSON(writer, http.StatusInternalServerError, map[string]string{"error": "cannot load device states"})
			return
		}
	}
	status := query.Get("status")
	views := make([]DeviceView, 0, len(filtered))
	for _, device := range filtered {
		run, ok := latest[device.ID]
		if status != "" && (!ok || string(run.Status) != status) {
			continue
		}
		view := DeviceView{Device: device}
		if ok {
			view.LastRun = &run.FinishedAt
			view.LastStatus = string(run.Status)
			view.LastAttempts = run.Attempts
			view.LastResults = run.Results
		}
		views = append(views, view)
	}
	sortBy := query.Get("sort")
	direction := query.Get("direction")
	if sortBy != "" {
		sort.SliceStable(views, func(i, j int) bool {
			left, right := views[i], views[j]
			comparison := 0
			switch sortBy {
			case "hostname":
				comparison = strings.Compare(strings.ToLower(left.Hostname), strings.ToLower(right.Hostname))
			case "address":
				comparison = strings.Compare(left.Address, right.Address)
			case "vendor":
				comparison = strings.Compare(strings.ToLower(left.Vendor), strings.ToLower(right.Vendor))
			case "model":
				comparison = strings.Compare(strings.ToLower(left.Model), strings.ToLower(right.Model))
			case "profile_name":
				comparison = strings.Compare(left.ProfileName, right.ProfileName)
			case "last_run":
				switch {
				case left.LastRun == nil && right.LastRun != nil:
					comparison = -1
				case left.LastRun != nil && right.LastRun == nil:
					comparison = 1
				case left.LastRun != nil && right.LastRun != nil:
					if left.LastRun.Before(*right.LastRun) {
						comparison = -1
					} else if left.LastRun.After(*right.LastRun) {
						comparison = 1
					}
				}
			case "last_status":
				comparison = strings.Compare(left.LastStatus, right.LastStatus)
			default:
				comparison = strings.Compare(left.ID, right.ID)
			}
			if direction == "desc" {
				return comparison > 0
			}
			return comparison < 0
		})
	}
	start := min((page-1)*pageSize, len(views))
	end := min(start+pageSize, len(views))
	writeJSON(writer, http.StatusOK, DevicePage{Items: views[start:end], Total: len(views), Page: page, PageSize: pageSize, Vendors: vendors})
}
func (h *Handler) getRun(writer http.ResponseWriter, request *http.Request) {
	run, err := h.runs.Get(request.Context(), request.PathValue("id"))
	if err != nil {
		writeJSON(writer, http.StatusNotFound, map[string]string{"error": "run not found"})
		return
	}
	writeJSON(writer, http.StatusOK, run)
}
func (h *Handler) listRuns(writer http.ResponseWriter, request *http.Request) {
	runs, err := h.runs.ListByDevice(request.Context(), request.PathValue("id"))
	if err != nil {
		writeJSON(writer, http.StatusInternalServerError, map[string]string{"error": "cannot list runs"})
		return
	}
	writeJSON(writer, http.StatusOK, runs)
}
func (h *Handler) collect(writer http.ResponseWriter, request *http.Request) {
	deviceID := request.PathValue("id")
	run, ok := h.start(deviceID)
	if !ok {
		writeJSON(writer, http.StatusConflict, map[string]string{"error": "collection already running"})
		return
	}
	user := request.Context().Value(userKey{}).(domain.User)
	Audit(request.Context(), h.audit, "collection.start", "success", user.Username, deviceID, run.ID, "manual")
	writeJSON(writer, http.StatusAccepted, run)
}

func (h *Handler) start(deviceID string) (domain.Run, bool) {
	h.mu.Lock()
	if _, ok := h.devices[deviceID]; !ok {
		h.mu.Unlock()
		return domain.Run{}, false
	}
	if h.active[deviceID] {
		h.mu.Unlock()
		return domain.Run{}, false
	}
	h.active[deviceID] = true
	h.mu.Unlock()
	settings := domain.DefaultCollectionSettings()
	if h.admin != nil {
		if saved, err := h.admin.CurrentSettings(context.Background()); err == nil {
			settings = saved
		}
	}
	run := domain.Run{ID: uuid.NewString(), DeviceID: deviceID, Status: domain.RunQueued}
	go h.execute(deviceID, run.ID, settings)
	return run, true
}

func (h *Handler) execute(deviceID, runID string, settings domain.CollectionSettings) {
	defer func() { h.mu.Lock(); delete(h.active, deviceID); h.mu.Unlock() }()
	for {
		h.mu.Lock()
		if h.running < settings.MaxConcurrent {
			h.running++
			h.mu.Unlock()
			break
		}
		h.mu.Unlock()
		time.Sleep(100 * time.Millisecond)
	}
	defer func() { h.mu.Lock(); h.running--; h.mu.Unlock() }()
	h.mu.Lock()
	device := h.devices[deviceID]
	selectedProfile := h.profiles[device.ProfileName]
	target := h.targets[deviceID]
	h.mu.Unlock()
	for attempt := 0; attempt <= settings.Retries; attempt++ {
		id := runID
		if attempt > 0 {
			id = uuid.NewString()
		}
		ctx, cancel := context.WithTimeout(context.Background(), time.Duration(settings.RunTimeout)*time.Second)
		target.Timeout = time.Duration(settings.ConnectTimeout) * time.Second
		run, _ := h.collector.Collect(ctx, device, selectedProfile, id, target)
		cancel()
		if run.Status != domain.RunFailed && run.Status != domain.RunPartial {
			break
		}
	}
}

func (h *Handler) CollectScheduled() {
	h.mu.Lock()
	order := append([]string(nil), h.order...)
	h.mu.Unlock()
	for _, id := range order {
		_, _ = h.start(id)
	}
}

func writeJSON(writer http.ResponseWriter, status int, value any) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)
	_ = json.NewEncoder(writer).Encode(value)
}
