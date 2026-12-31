package service

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"sui-admin/models"
	"sui-admin/repository"
)

var ErrAIModelNotFound = errors.New("model not found")
var ErrAIModelMappingNotFound = errors.New("model mapping not found")

type AIModelParams struct {
	ModelID, DisplayName, Description string
	Enabled                           *bool
}
type AIModelMappingParams struct {
	ProviderID, ProviderModelID string
	Enabled                     *bool
	Priority                    *int
	Weight                      *int
}

func ListAIModels() ([]models.AIModelView, error) {
	items, err := repository.ListAIModels()
	if err != nil {
		return nil, err
	}
	result := make([]models.AIModelView, 0, len(items))
	for _, item := range items {
		mappings, err := repository.ListAIModelMappings(item.ID)
		if err != nil {
			return nil, err
		}
		result = append(result, models.AIModelView{AIModel: item, Mappings: mappings})
	}
	return result, nil
}

func CreateAIModel(params AIModelParams) (models.AIModelView, error) {
	modelID, displayName, description, err := validateAIModel(params.ModelID, params.DisplayName, params.Description)
	if err != nil {
		return models.AIModelView{}, err
	}
	enabled := true
	if params.Enabled != nil {
		enabled = *params.Enabled
	}
	id, err := newEntityID("model_")
	if err != nil {
		return models.AIModelView{}, err
	}
	now := time.Now()
	model := models.AIModel{ID: id, ModelID: modelID, DisplayName: displayName, Description: description, Enabled: enabled, CreatedAt: now, UpdatedAt: now}
	if err := repository.CreateAIModel(&model); err != nil {
		return models.AIModelView{}, err
	}
	return models.AIModelView{AIModel: model, Mappings: []models.AIModelMapping{}}, nil
}

func UpdateAIModel(id string, params AIModelParams) (models.AIModelView, error) {
	model, err := repository.GetAIModel(id)
	if errors.Is(err, repository.ErrRecordNotFound) {
		return models.AIModelView{}, ErrAIModelNotFound
	}
	if err != nil {
		return models.AIModelView{}, err
	}
	if params.ModelID == "" {
		params.ModelID = model.ModelID
	}
	if params.DisplayName == "" {
		params.DisplayName = model.DisplayName
	}
	if params.Description == "" {
		params.Description = model.Description
	}
	modelID, displayName, description, err := validateAIModel(params.ModelID, params.DisplayName, params.Description)
	if err != nil {
		return models.AIModelView{}, err
	}
	updates := map[string]interface{}{"model_id": modelID, "display_name": displayName, "description": description}
	if params.Enabled != nil {
		updates["enabled"] = *params.Enabled
	}
	if err := repository.UpdateAIModel(id, updates); err != nil {
		return models.AIModelView{}, err
	}
	return getAIModelView(id)
}

func DeleteAIModel(id string) error {
	err := repository.DeleteAIModel(id)
	if errors.Is(err, repository.ErrRecordNotFound) {
		return ErrAIModelNotFound
	}
	return err
}

func CreateAIModelMapping(modelID string, params AIModelMappingParams) (models.AIModelMapping, error) {
	if _, err := repository.GetAIModel(modelID); errors.Is(err, repository.ErrRecordNotFound) {
		return models.AIModelMapping{}, ErrAIModelNotFound
	} else if err != nil {
		return models.AIModelMapping{}, err
	}
	if _, err := repository.GetAIProvider(params.ProviderID); errors.Is(err, repository.ErrRecordNotFound) {
		return models.AIModelMapping{}, ErrProviderNotFound
	} else if err != nil {
		return models.AIModelMapping{}, err
	}
	providerModelID := strings.TrimSpace(params.ProviderModelID)
	if providerModelID == "" {
		return models.AIModelMapping{}, errors.New("Provider 模型 ID 不能为空")
	}
	enabled, priority, weight := true, 100, 1
	if params.Enabled != nil {
		enabled = *params.Enabled
	}
	if params.Priority != nil {
		priority = *params.Priority
	}
	if params.Weight != nil {
		weight = *params.Weight
	}
	if weight < 1 || weight > 1000 {
		return models.AIModelMapping{}, errors.New("权重必须在 1 到 1000 之间")
	}
	id, err := newEntityID("map_")
	if err != nil {
		return models.AIModelMapping{}, err
	}
	now := time.Now()
	mapping := models.AIModelMapping{ID: id, ModelID: modelID, ProviderID: params.ProviderID, ProviderModelID: providerModelID, Enabled: enabled, Priority: priority, Weight: weight, CreatedAt: now, UpdatedAt: now}
	if err := repository.CreateAIModelMapping(&mapping); err != nil {
		return models.AIModelMapping{}, err
	}
	return getAIModelMapping(id)
}

func UpdateAIModelMapping(modelID, mappingID string, params AIModelMappingParams) (models.AIModelMapping, error) {
	mapping, err := repository.GetAIModelMapping(mappingID)
	if errors.Is(err, repository.ErrRecordNotFound) || (err == nil && mapping.ModelID != modelID) {
		return models.AIModelMapping{}, ErrAIModelMappingNotFound
	}
	if err != nil {
		return models.AIModelMapping{}, err
	}
	updates := map[string]interface{}{}
	if params.ProviderID != "" {
		if _, err := repository.GetAIProvider(params.ProviderID); errors.Is(err, repository.ErrRecordNotFound) {
			return models.AIModelMapping{}, ErrProviderNotFound
		} else if err != nil {
			return models.AIModelMapping{}, err
		}
		updates["provider_id"] = params.ProviderID
	}
	if params.ProviderModelID != "" {
		updates["provider_model_id"] = strings.TrimSpace(params.ProviderModelID)
	}
	if params.Enabled != nil {
		updates["enabled"] = *params.Enabled
	}
	if params.Priority != nil {
		updates["priority"] = *params.Priority
	}
	if params.Weight != nil {
		if *params.Weight < 1 || *params.Weight > 1000 {
			return models.AIModelMapping{}, errors.New("权重必须在 1 到 1000 之间")
		}
		updates["weight"] = *params.Weight
	}
	if len(updates) > 0 {
		if err := repository.UpdateAIModelMapping(mappingID, updates); err != nil {
			return models.AIModelMapping{}, err
		}
	}
	return getAIModelMapping(mappingID)
}

func DeleteAIModelMapping(modelID, mappingID string) error {
	mapping, err := repository.GetAIModelMapping(mappingID)
	if errors.Is(err, repository.ErrRecordNotFound) || (err == nil && mapping.ModelID != modelID) {
		return ErrAIModelMappingNotFound
	}
	if err != nil {
		return err
	}
	return repository.DeleteAIModelMapping(mappingID)
}

func getAIModelView(id string) (models.AIModelView, error) {
	model, err := repository.GetAIModel(id)
	if err != nil {
		return models.AIModelView{}, err
	}
	mappings, err := repository.ListAIModelMappings(id)
	if err != nil {
		return models.AIModelView{}, err
	}
	return models.AIModelView{AIModel: *model, Mappings: mappings}, nil
}
func getAIModelMapping(id string) (models.AIModelMapping, error) {
	mapping, err := repository.GetAIModelMapping(id)
	if err != nil {
		return models.AIModelMapping{}, err
	}
	return *mapping, nil
}
func validateAIModel(modelID, displayName, description string) (string, string, string, error) {
	modelID, displayName, description = strings.TrimSpace(modelID), strings.TrimSpace(displayName), strings.TrimSpace(description)
	if modelID == "" || len(modelID) > 160 {
		return "", "", "", errors.New("模型 ID 不能为空且不能超过 160 个字符")
	}
	if displayName == "" {
		displayName = modelID
	}
	return modelID, displayName, description, nil
}
func newEntityID(prefix string) (string, error) {
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return prefix + hex.EncodeToString(raw), nil
}
