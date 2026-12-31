package service

import (
	"strings"
	"time"

	"sui-admin/models"
	"sui-admin/pkg/e"
	"sui-admin/repository"
	util "sui-admin/utils"
)

type ApiKeyCreateResult struct {
	PlainKey string          `json:"plainKey"` // 仅此次响应返回，前端需提示用户立即保存
	Record   models.Api_Keys `json:"record"`
}

func ListApiKeys(params models.ApiKeyListParams) ([]models.ApiKeyListItem, int64, error) {
	if params.Page <= 0 {
		params.Page = 1
	}
	if params.PageSize <= 0 || params.PageSize > 200 {
		params.PageSize = 20
	}
	return repository.GetApiKeyList(params)
}

func CreateApiKey(tenantId, label string) (*ApiKeyCreateResult, error) {
	if strings.TrimSpace(tenantId) == "" {
		return nil, e.ErrParamsInvalid
	}

	// 复用租户模块的存在性校验，保证外键有效
	if _, err := repository.GetTenantById(tenantId); err != nil {
		return nil, err // 租户不存在 -> e.ErrTenantNotFound
	}

	plainKey, keyHash, err := util.GenerateApiKey()
	if err != nil {
		return nil, err
	}

	record := models.Api_Keys{
		KeyHash:   keyHash,
		TenantId:  tenantId,
		Label:     label,
		CreatedAt: time.Now(),
	}
	if err := repository.CreateApiKey(&record); err != nil {
		return nil, err
	}

	return &ApiKeyCreateResult{PlainKey: plainKey, Record: record}, nil
}

func RevokeApiKey(keyHash string) error {
	if strings.TrimSpace(keyHash) == "" {
		return e.ErrApiKeyNotFound
	}
	if err := repository.RevokeApiKey(keyHash); err != nil {
		return err
	}
	return repository.InvalidateApiKeyCache(keyHash)
}

func DeleteApiKey(keyHash string) error {
	return repository.DeleteApiKey(keyHash)
}
