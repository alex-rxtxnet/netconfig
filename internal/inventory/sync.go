package inventory

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"netconfig/internal/domain"
	"netconfig/internal/store"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type SourceStore interface {
	GetSource(context.Context, string) (domain.SourceConfig, error)
	SourceSecret(context.Context, string) (string, error)
}

type DeviceStore interface {
	ListDevices(context.Context, bool) ([]domain.DeviceConfig, error)
}

type Runtime interface {
	ApplyDevices(context.Context, []domain.DeviceConfig) error
}

type Synchronizer struct {
	DB      *gorm.DB
	Sources SourceStore
	Devices DeviceStore
	Readers map[string]Reader
	Runtime Runtime
	mu      sync.Mutex
	running map[string]bool
}

func NewSynchronizer(db *gorm.DB, sources SourceStore, devices DeviceStore, readers map[string]Reader, runtime Runtime) *Synchronizer {
	return &Synchronizer{DB: db, Sources: sources, Devices: devices, Readers: readers, Runtime: runtime, running: map[string]bool{}}
}

type syncPlan struct {
	source    domain.SourceConfig
	models    []store.DeviceModel
	conflicts []domain.SyncError
	summary   domain.SyncSummary
}

func (s *Synchronizer) Preview(ctx context.Context, sourceID string) (domain.SyncSummary, error) {
	plan, err := s.buildPlan(ctx, sourceID, "preview")
	if err != nil {
		return domain.SyncSummary{}, err
	}
	return plan.summary, nil
}

func (s *Synchronizer) Sync(ctx context.Context, sourceID, actor string) (summary domain.SyncSummary, err error) {
	defer func() {
		result := "success"
		details := fmt.Sprintf("Добавлено: %d; изменено: %d; отключено: %d; отсутствует: %d; ошибок: %d", summary.Added, summary.Updated, summary.Disabled, summary.Missing, summary.Errors)
		if err != nil {
			result = "failed"
			details = "Ошибка синхронизации: " + err.Error()
		}
		_ = s.DB.WithContext(ctx).Create(&store.LogEventModel{ID: uuid.NewString(), Time: time.Now().UTC(), Category: "audit", Action: "inventory-source.sync", Result: result, Username: actor, Subject: sourceID, Details: details}).Error
	}()
	s.mu.Lock()
	if s.running[sourceID] {
		s.mu.Unlock()
		return domain.SyncSummary{}, errors.New("source synchronization is already running")
	}
	s.running[sourceID] = true
	s.mu.Unlock()
	defer func() { s.mu.Lock(); delete(s.running, sourceID); s.mu.Unlock() }()

	source, err := s.Sources.GetSource(ctx, sourceID)
	if err != nil {
		return domain.SyncSummary{}, err
	}
	if !source.Active {
		return domain.SyncSummary{}, errors.New("inventory source is disabled")
	}
	run := store.InventorySyncRunModel{ID: uuid.NewString(), SourceID: sourceID, Status: "running", StartedAt: time.Now().UTC()}
	if err := s.DB.WithContext(ctx).Create(&run).Error; err != nil {
		return domain.SyncSummary{}, err
	}
	plan, err := s.buildPlan(ctx, sourceID, actor)
	if err != nil {
		s.finishRun(ctx, run.ID, "failed", domain.SyncSummary{})
		return domain.SyncSummary{}, err
	}
	if len(plan.models) > 0 || len(plan.conflicts) > 0 {
		if err = s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			for index := range plan.models {
				var stored store.DeviceModel
				if err := tx.First(&stored, "id = ?", plan.models[index].ID).Error; err == nil {
					plan.models[index].PasswordCiphertext = stored.PasswordCiphertext
				} else if !errors.Is(err, gorm.ErrRecordNotFound) {
					return err
				}
				if err := tx.Save(&plan.models[index]).Error; err != nil {
					return err
				}
			}
			for _, conflict := range plan.conflicts {
				if err := tx.Create(&store.InventorySyncErrorModel{RunID: run.ID, ExternalID: conflict.ExternalID, Code: conflict.Code, Message: conflict.Message}).Error; err != nil {
					return err
				}
			}
			return nil
		}); err != nil {
			s.finishRun(ctx, run.ID, "failed", domain.SyncSummary{})
			return domain.SyncSummary{}, err
		}
		if s.Runtime != nil {
			configs, listErr := s.Devices.ListDevices(ctx, false)
			if listErr != nil {
				return plan.summary, listErr
			}
			changed := map[string]bool{}
			for _, model := range plan.models {
				changed[model.ID] = true
			}
			var publish []domain.DeviceConfig
			for _, config := range configs {
				if changed[config.ID] {
					publish = append(publish, config)
				}
			}
			if err = s.Runtime.ApplyDevices(ctx, publish); err != nil {
				return plan.summary, err
			}
		}
	}
	status := "success"
	if plan.summary.Errors > 0 {
		status = "partial"
	}
	s.finishRun(ctx, run.ID, status, plan.summary)
	_ = actor
	return plan.summary, nil
}

func (s *Synchronizer) ApplySourceState(ctx context.Context, sourceID string, sourceActive bool) error {
	if s.Runtime == nil {
		return nil
	}
	configs, err := s.Devices.ListDevices(ctx, false)
	if err != nil {
		return err
	}
	publish := make([]domain.DeviceConfig, 0)
	for _, config := range configs {
		if config.SourceID != sourceID {
			continue
		}
		if !sourceActive {
			config.Active = false
		}
		publish = append(publish, config)
	}
	return s.Runtime.ApplyDevices(ctx, publish)
}

func (s *Synchronizer) finishRun(ctx context.Context, id, status string, summary domain.SyncSummary) {
	encoded, _ := json.Marshal(summary)
	_ = s.DB.WithContext(ctx).Model(&store.InventorySyncRunModel{}).Where("id = ?", id).Updates(map[string]any{"status": status, "finished_at": time.Now().UTC(), "summary_json": string(encoded)}).Error
}

func (s *Synchronizer) buildPlan(ctx context.Context, sourceID, actor string) (*syncPlan, error) {
	source, err := s.Sources.GetSource(ctx, sourceID)
	if err != nil {
		return nil, err
	}
	reader := s.Readers[source.Type]
	if reader == nil {
		return nil, errors.New("unsupported inventory source type")
	}
	secret, err := s.Sources.SourceSecret(ctx, sourceID)
	if err != nil {
		return nil, err
	}
	records, err := reader.Read(ctx, source, secret)
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	for _, record := range records {
		if seen[record.ExternalID] {
			return nil, errors.New("duplicate external ID in source snapshot")
		}
		seen[record.ExternalID] = true
	}
	configs, err := s.Devices.ListDevices(ctx, false)
	if err != nil {
		return nil, err
	}
	byExternal := map[string]domain.DeviceConfig{}
	byID := map[string]domain.DeviceConfig{}
	for _, config := range configs {
		byID[config.ID] = config
		if config.SourceID == sourceID {
			byExternal[config.ExternalID] = config
		}
	}
	var models []store.DeviceModel
	plan := &syncPlan{source: source}
	present := map[string]bool{}
	for _, record := range records {
		present[record.ExternalID] = true
		existing, found := byExternal[record.ExternalID]
		if !found {
			id := StableDeviceID(sourceID, record.ExternalID)
			if conflict, exists := byID[id]; exists && (conflict.SourceID != sourceID || conflict.ExternalID != record.ExternalID) {
				plan.summary.Errors++
				plan.summary.Skipped++
				plan.conflicts = append(plan.conflicts, domain.SyncError{ExternalID: record.ExternalID, Code: "device_id_conflict", Message: "stable device ID belongs to another inventory record"})
				continue
			}
			existing = domain.DeviceConfig{Device: domain.Device{ID: id}, Origin: "source", SourceID: sourceID, ExternalID: record.ExternalID, Active: source.EnableNew, UpdatedBy: actor, UpdatedAt: time.Now().UTC()}
			s.applyAssignment(ctx, &existing, record)
			if existing.ProfileName == "" {
				existing.Active = false
				existing.DisabledReason = "no_assignment"
			}
			applyRecord(&existing, record)
			models = append(models, deviceModel(existing))
			plan.summary.Added++
			continue
		}
		before := existing
		if !existing.SyncProtected {
			applyRecord(&existing, record)
		}
		s.applyAssignment(ctx, &existing, record)
		if existing.ProfileName != "" && existing.DisabledReason == "no_assignment" {
			existing.Active = source.EnableNew
			existing.DisabledReason = ""
		}
		existing.Missing = false
		if !existing.Active && existing.DisabledReason == "missing_from_source" && source.EnableReturning {
			existing.Active = true
			existing.DisabledReason = ""
		}
		if deviceChanged(before, existing) {
			existing.UpdatedBy = actor
			existing.UpdatedAt = time.Now().UTC()
			models = append(models, deviceModel(existing))
			plan.summary.Updated++
		}
	}
	for _, existing := range byExternal {
		if present[existing.ExternalID] {
			continue
		}
		before := existing
		existing.Missing = true
		if source.MissingPolicy == "disable" && existing.Active {
			existing.Active = false
			existing.DisabledReason = "missing_from_source"
			plan.summary.Disabled++
		} else {
			plan.summary.Missing++
		}
		if deviceChanged(before, existing) {
			existing.UpdatedBy = actor
			existing.UpdatedAt = time.Now().UTC()
			models = append(models, deviceModel(existing))
		}
	}
	plan.models = models
	for _, model := range models {
		config := byID[model.ID]
		config.Hostname = model.Hostname
		config.Address = model.Address
		byID[model.ID] = config
	}
	plan.summary.Duplicates = findDuplicates(byID)
	return plan, nil
}

func findDuplicates(devices map[string]domain.DeviceConfig) []domain.DeviceDuplicate {
	ids := make([]string, 0, len(devices))
	for id := range devices {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	var duplicates []domain.DeviceDuplicate
	for i, id := range ids[:max(0, len(ids)-1)] {
		for _, otherID := range ids[i+1:] {
			device, other := devices[id], devices[otherID]
			hostname := device.Hostname != "" && strings.EqualFold(device.Hostname, other.Hostname)
			address := device.Address != "" && device.Address == other.Address
			if hostname || address {
				duplicates = append(duplicates, domain.DeviceDuplicate{DeviceID: id, OtherDeviceID: otherID, Hostname: hostname, Address: address})
			}
		}
	}
	return duplicates
}

func applyRecord(device *domain.DeviceConfig, record SourceRecord) {
	overrides := map[string]bool{}
	for _, field := range device.Overrides {
		overrides[field] = true
	}
	if !overrides["hostname"] {
		device.Hostname = record.Hostname
	}
	if !overrides["address"] {
		device.Address = record.Address
	}
	if !overrides["vendor"] {
		device.Vendor = record.Vendor
	}
	if !overrides["model"] {
		device.Model = record.Model
	}
}

func deviceChanged(a, b domain.DeviceConfig) bool {
	left, _ := json.Marshal(a)
	right, _ := json.Marshal(b)
	return string(left) != string(right)
}

func deviceModel(config domain.DeviceConfig) store.DeviceModel {
	overrides, _ := json.Marshal(config.Overrides)
	methods, _ := json.Marshal(domain.NormalizeMethods(config.Methods, config.Transport, config.Port))
	return store.DeviceModel{
		ID: config.ID, Hostname: config.Hostname, Address: config.Address, Vendor: config.Vendor, Model: config.Model,
		ProfileName: config.ProfileName, Transport: config.Transport, Port: config.Port, MethodsJSON: string(methods), Username: config.Username,
		HostKeyPolicy: config.HostKeyPolicy, Active: config.Active, Origin: "source", SourceID: config.SourceID,
		ExternalID: config.ExternalID, Missing: config.Missing, SyncProtected: config.SyncProtected,
		OverridesJSON: string(overrides), DisabledReason: config.DisabledReason, CredentialGroupID: config.CredentialGroupID,
		EnableCredentialID: config.EnableCredentialID, UpdatedBy: config.UpdatedBy, UpdatedAt: config.UpdatedAt,
	}
}

func (s *Synchronizer) applyAssignment(ctx context.Context, device *domain.DeviceConfig, record SourceRecord) {
	var rules []store.AssignmentRuleModel
	if err := s.DB.WithContext(ctx).Where("source_id = ? OR source_id = ''", device.SourceID).Order("priority, id").Find(&rules).Error; err != nil {
		return
	}
	for _, rule := range rules {
		if !strings.EqualFold(rule.Vendor, record.Vendor) {
			continue
		}
		var models []string
		_ = json.Unmarshal([]byte(rule.ModelsJSON), &models)
		matched := len(models) == 0
		for _, model := range models {
			matched = matched || strings.EqualFold(model, record.Model)
		}
		if !matched {
			continue
		}
		device.ProfileName = rule.ProfileName
		device.Transport = rule.Transport
		device.Port = rule.Port
		_ = json.Unmarshal([]byte(rule.MethodsJSON), &device.Methods)
		device.Methods = domain.NormalizeMethods(device.Methods, rule.Transport, rule.Port)
		device.CredentialGroupID = rule.CredentialGroupID
		device.EnableCredentialID = rule.EnableCredentialID
		device.HostKeyPolicy = rule.HostKeyPolicy
		if rule.CredentialGroupID != "" {
			var group store.CredentialGroupModel
			if s.DB.WithContext(ctx).First(&group, "id = ?", rule.CredentialGroupID).Error == nil {
				device.Username = group.Username
			}
		}
		return
	}
}

func (s *Synchronizer) String() string {
	return fmt.Sprintf("Synchronizer{%p}", s)
}
