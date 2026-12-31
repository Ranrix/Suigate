package repository

import (
	"time"

	"sui-admin/models"

	"github.com/jinzhu/gorm"
)

func ListAIProviders() ([]models.AIProvider, error) {
	list := make([]models.AIProvider, 0)
	err := db.Table("sui_ai_providers").Order("created_at DESC, id ASC").Find(&list).Error
	return list, err
}

func GetAIProvider(id string) (*models.AIProvider, error) {
	var provider models.AIProvider
	err := db.Table("sui_ai_providers").Where("id = ?", id).First(&provider).Error
	if err != nil {
		if gorm.IsRecordNotFoundError(err) {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}
	return &provider, nil
}

func CreateAIProvider(provider *models.AIProvider) error {
	return db.Table("sui_ai_providers").Create(provider).Error
}

func UpdateAIProvider(id string, updates map[string]interface{}) error {
	updates["updated_at"] = time.Now()
	result := db.Table("sui_ai_providers").Where("id = ?", id).Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrRecordNotFound
	}
	return nil
}

func DeleteAIProvider(id string) error {
	result := db.Table("sui_ai_providers").Where("id = ?", id).Delete(&models.AIProvider{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return ErrRecordNotFound
	}
	return nil
}
