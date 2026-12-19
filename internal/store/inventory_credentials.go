package store

import (
	"context"
	"encoding/json"
	"errors"

	"netconfig/internal/domain"

	"gorm.io/gorm"
)

func (r *InventorySourceRepository) SaveCredentialGroup(ctx context.Context, config domain.CredentialGroup, password *string) (domain.CredentialGroup, error) {
	var existing CredentialGroupModel
	err := r.db.WithContext(ctx).First(&existing, "id = ?", config.ID).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.CredentialGroup{}, err
	}
	ciphertext := existing.SecretCiphertext
	if password != nil {
		ciphertext, err = r.cipher.Encrypt([]byte(*password))
		if err != nil {
			return domain.CredentialGroup{}, err
		}
	}
	model := CredentialGroupModel{ID: config.ID, Name: config.Name, Username: config.Username, SecretCiphertext: ciphertext, EnableSecretCiphertext: existing.EnableSecretCiphertext}
	if err = r.db.WithContext(ctx).Save(&model).Error; err != nil {
		return domain.CredentialGroup{}, err
	}
	return r.credentialGroupFromModel(model)
}

func (r *InventorySourceRepository) credentialGroupFromModel(model CredentialGroupModel) (domain.CredentialGroup, error) {
	return domain.CredentialGroup{ID: model.ID, Name: model.Name, Username: model.Username, SecretSet: len(model.SecretCiphertext) > 0}, nil
}

func (r *InventorySourceRepository) ListCredentialGroups(ctx context.Context) ([]domain.CredentialGroup, error) {
	var models []CredentialGroupModel
	if err := r.db.WithContext(ctx).Order("name, id").Find(&models).Error; err != nil {
		return nil, err
	}
	items := make([]domain.CredentialGroup, len(models))
	for index, model := range models {
		item, err := r.credentialGroupFromModel(model)
		if err != nil {
			return nil, err
		}
		items[index] = item
	}
	return items, nil
}

func (r *InventorySourceRepository) SaveAssignmentRule(ctx context.Context, config domain.AssignmentRule) (domain.AssignmentRule, error) {
	config.Methods = domain.NormalizeMethods(config.Methods, config.Transport, config.Port)
	if len(config.Methods) > 0 {
		config.Transport, config.Port = config.Methods[0].Transport, config.Methods[0].Port
	}
	models, err := json.Marshal(config.Models)
	if err != nil {
		return domain.AssignmentRule{}, err
	}
	methods, err := json.Marshal(config.Methods)
	if err != nil {
		return domain.AssignmentRule{}, err
	}
	model := AssignmentRuleModel{ID: config.ID, SourceID: config.SourceID, Priority: config.Priority, Vendor: config.Vendor, ModelsJSON: string(models), ProfileName: config.ProfileName, Transport: config.Transport, Port: config.Port, MethodsJSON: string(methods), CredentialGroupID: config.CredentialGroupID, EnableCredentialID: config.EnableCredentialID, HostKeyPolicy: config.HostKeyPolicy}
	if err = r.db.WithContext(ctx).Save(&model).Error; err != nil {
		return domain.AssignmentRule{}, err
	}
	return config, nil
}

func (r *InventorySourceRepository) ListAssignmentRules(ctx context.Context) ([]domain.AssignmentRule, error) {
	var models []AssignmentRuleModel
	if err := r.db.WithContext(ctx).Order("priority, id").Find(&models).Error; err != nil {
		return nil, err
	}
	items := make([]domain.AssignmentRule, 0, len(models))
	for _, model := range models {
		var deviceModels []string
		_ = json.Unmarshal([]byte(model.ModelsJSON), &deviceModels)
		var methods []domain.ConnectionMethod
		_ = json.Unmarshal([]byte(model.MethodsJSON), &methods)
		methods = domain.NormalizeMethods(methods, model.Transport, model.Port)
		items = append(items, domain.AssignmentRule{ID: model.ID, SourceID: model.SourceID, Priority: model.Priority, Vendor: model.Vendor, Models: deviceModels, ProfileName: model.ProfileName, Transport: model.Transport, Port: model.Port, Methods: methods, CredentialGroupID: model.CredentialGroupID, EnableCredentialID: model.EnableCredentialID, HostKeyPolicy: model.HostKeyPolicy})
	}
	return items, nil
}

func (r *InventorySourceRepository) ListSyncRuns(ctx context.Context, sourceID string) ([]domain.SyncRun, error) {
	var models []InventorySyncRunModel
	if err := r.db.WithContext(ctx).Where("source_id = ?", sourceID).Order("started_at DESC").Limit(100).Find(&models).Error; err != nil {
		return nil, err
	}
	items := make([]domain.SyncRun, 0, len(models))
	for _, model := range models {
		var summary domain.SyncSummary
		_ = json.Unmarshal([]byte(model.SummaryJSON), &summary)
		items = append(items, domain.SyncRun{ID: model.ID, SourceID: model.SourceID, Status: model.Status, StartedAt: model.StartedAt, FinishedAt: model.FinishedAt, Summary: summary})
	}
	return items, nil
}

func (r *InventorySourceRepository) ListSyncErrors(ctx context.Context, runID string) ([]domain.SyncError, error) {
	var models []InventorySyncErrorModel
	if err := r.db.WithContext(ctx).Where("run_id = ?", runID).Order("id").Limit(1000).Find(&models).Error; err != nil {
		return nil, err
	}
	items := make([]domain.SyncError, len(models))
	for index, model := range models {
		items[index] = domain.SyncError{ID: model.ID, RunID: model.RunID, ExternalID: model.ExternalID, Code: model.Code, Message: model.Message}
	}
	return items, nil
}
