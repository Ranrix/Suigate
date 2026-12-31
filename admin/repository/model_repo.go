package repository

import (
	"sui-admin/models"
	"time"

	"github.com/jinzhu/gorm"
)

func ListAIModels() ([]models.AIModel, error) {
	list := make([]models.AIModel, 0)
	err := db.Table("sui_ai_models").Order("model_id ASC").Find(&list).Error
	return list, err
}

func GetAIModel(id string) (*models.AIModel, error) {
	var model models.AIModel
	err := db.Table("sui_ai_models").Where("id = ?", id).First(&model).Error
	if gorm.IsRecordNotFoundError(err) {
		return nil, ErrRecordNotFound
	}
	return &model, err
}

func CreateAIModel(model *models.AIModel) error { return db.Table("sui_ai_models").Create(model).Error }

func UpdateAIModel(id string, updates map[string]interface{}) error {
	updates["updated_at"] = time.Now()
	result := db.Table("sui_ai_models").Where("id = ?", id).Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrRecordNotFound
	}
	return nil
}

func DeleteAIModel(id string) error {
	result := db.Table("sui_ai_models").Where("id = ?", id).Delete(&models.AIModel{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrRecordNotFound
	}
	return nil
}

func ListAIModelMappings(modelID string) ([]models.AIModelMapping, error) {
	list := make([]models.AIModelMapping, 0)
	err := db.Raw(`
		SELECT mapping.id, mapping.model_id, mapping.provider_id,
		       provider.name AS provider_name, mapping.provider_model_id,
		       mapping.enabled, mapping.priority, mapping.weight, mapping.created_at, mapping.updated_at
		FROM sui_ai_model_mappings AS mapping
		LEFT JOIN sui_ai_providers AS provider ON provider.id = mapping.provider_id
		WHERE mapping.model_id = ?
		ORDER BY mapping.priority ASC, mapping.created_at ASC`, modelID).Scan(&list).Error
	return list, err
}

func GetAIModelMapping(id string) (*models.AIModelMapping, error) {
	var mapping models.AIModelMapping
	err := db.Raw(`
		SELECT mapping.id, mapping.model_id, mapping.provider_id,
		       provider.name AS provider_name, mapping.provider_model_id,
		       mapping.enabled, mapping.priority, mapping.weight, mapping.created_at, mapping.updated_at
		FROM sui_ai_model_mappings AS mapping
		LEFT JOIN sui_ai_providers AS provider ON provider.id = mapping.provider_id
		WHERE mapping.id = ?`, id).Scan(&mapping).Error
	if err == nil && mapping.ID == "" {
		return nil, ErrRecordNotFound
	}
	return &mapping, err
}

func CreateAIModelMapping(mapping *models.AIModelMapping) error {
	return db.Exec(`
		INSERT INTO sui_ai_model_mappings
			(id, model_id, provider_id, provider_model_id, enabled, priority, weight, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		mapping.ID, mapping.ModelID, mapping.ProviderID, mapping.ProviderModelID,
		mapping.Enabled, mapping.Priority, mapping.Weight, mapping.CreatedAt, mapping.UpdatedAt,
	).Error
}

func UpdateAIModelMapping(id string, updates map[string]interface{}) error {
	updates["updated_at"] = time.Now()
	result := db.Table("sui_ai_model_mappings").Where("id = ?", id).Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrRecordNotFound
	}
	return nil
}

func DeleteAIModelMapping(id string) error {
	result := db.Table("sui_ai_model_mappings").Where("id = ?", id).Delete(&models.AIModelMapping{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrRecordNotFound
	}
	return nil
}
