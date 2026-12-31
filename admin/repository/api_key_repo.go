package repository

import (
	"time"

	"sui-admin/models"
	"sui-admin/pkg/e"

	"github.com/jinzhu/gorm"
)

var apiKeySortWhitelist = map[string]string{
	"created_at": "ak.created_at",
	"revoked_at": "ak.revoked_at",
	"label":      "ak.label",
}

func buildApiKeyBaseQuery(params models.ApiKeyListParams) *gorm.DB {
	q := db.Table("sui_api_keys ak").
		Joins("LEFT JOIN sui_tenants t ON t.id = ak.tenant_id")

	if params.TenantId != "" {
		q = q.Where("ak.tenant_id = ?", params.TenantId)
	}
	if params.Label != "" {
		q = q.Where("ak.label LIKE ?", "%"+params.Label+"%")
	}
	switch params.Status {
	case "active":
		q = q.Where("ak.revoked_at IS NULL")
	case "revoked":
		q = q.Where("ak.revoked_at IS NOT NULL")
	}
	return q
}

func GetApiKeyList(params models.ApiKeyListParams) ([]models.ApiKeyListItem, int64, error) {
	var total int64
	if err := buildApiKeyBaseQuery(params).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	sortField := "ak.created_at"
	if col, ok := apiKeySortWhitelist[params.SortBy]; ok {
		sortField = col
	}
	order := sortField + " ASC"
	if params.SortDesc {
		order = sortField + " DESC"
	}

	offset := (params.Page - 1) * params.PageSize
	var list []models.ApiKeyListItem
	err := buildApiKeyBaseQuery(params).
		Select("ak.key_hash, ak.tenant_id, t.name as tenant_name, ak.label, ak.revoked_at, ak.created_at").
		Order(order).
		Offset(offset).
		Limit(params.PageSize).
		Scan(&list).Error
	if err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func GetApiKeyByHash(keyHash string) (*models.Api_Keys, error) {
	var key models.Api_Keys
	err := db.Where("key_hash = ?", keyHash).First(&key).Error
	if err != nil {
		if gorm.IsRecordNotFoundError(err) {
			return nil, e.ErrApiKeyNotFound
		}
		return nil, err
	}
	return &key, nil
}

func CreateApiKey(key *models.Api_Keys) error {
	return db.Create(key).Error
}

// RevokeApiKey 乐观锁：仅当当前未吊销时才更新，防止重复吊销/竞态
func RevokeApiKey(keyHash string) error {
	result := db.Model(&models.Api_Keys{}).
		Where("key_hash = ? AND revoked_at IS NULL", keyHash).
		Updates(map[string]interface{}{"revoked_at": time.Now()})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		_, err := GetApiKeyByHash(keyHash)
		if err != nil {
			return err // 不存在 -> ErrApiKeyNotFound
		}
		return e.ErrApiKeyAlreadyRevoked
	}
	return nil
}

// DeleteApiKey 仅允许删除已吊销的Key，保留吊销记录的可追溯性作为前置条件
func DeleteApiKey(keyHash string) error {
	key, err := GetApiKeyByHash(keyHash)
	if err != nil {
		return err
	}
	if key.RevokedAt == nil {
		return e.ErrApiKeyNotRevoked
	}
	result := db.Where("key_hash = ?", keyHash).Delete(&models.Api_Keys{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return e.ErrApiKeyNotFound
	}
	return nil
}
