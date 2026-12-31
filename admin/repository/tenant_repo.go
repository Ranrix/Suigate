package repository

import (
	"sui-admin/models"
	"sui-admin/pkg/e"

	"github.com/jinzhu/gorm"
)

// 排序字段白名单，防止 SQL 注入
var tenantSortWhitelist = map[string]string{
	"created_at": "created_at",
	"updated_at": "updated_at",
	"name":       "name",
	"rps":        "rps",
	"daily_cap":  "daily_cap",
}

// 统一拼接查询条件，避免 Count 和 Find 复用同一条链（GORM v1 链污染坑）
func buildTenantBaseQuery(params models.TenantListParams) *gorm.DB {
	q := db.Model(&models.Tenants{})
	if params.Name != "" {
		q = q.Where("name LIKE ?", "%"+params.Name+"%")
	}
	if params.Status != "" {
		q = q.Where("status = ?", params.Status)
	}
	return q
}

func GetTenantList(params models.TenantListParams) ([]models.Tenants, int64, error) {
	var total int64
	if err := buildTenantBaseQuery(params).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	sortField := "created_at"
	if col, ok := tenantSortWhitelist[params.SortBy]; ok {
		sortField = col
	}
	order := sortField + " ASC"
	if params.SortDesc {
		order = sortField + " DESC"
	}

	offset := (params.Page - 1) * params.PageSize
	var list []models.Tenants
	err := buildTenantBaseQuery(params).
		Order(order).
		Offset(offset).
		Limit(params.PageSize).
		Find(&list).Error
	if err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func GetTenantById(id string) (*models.Tenants, error) {
	var tenant models.Tenants
	err := db.Where("id = ?", id).First(&tenant).Error
	if err != nil {
		if gorm.IsRecordNotFoundError(err) {
			return nil, e.ErrTenantNotFound
		}
		return nil, err
	}
	return &tenant, nil
}

func CheckTenantIdExists(id string) (bool, error) {
	var count int64
	err := db.Model(&models.Tenants{}).Where("id = ?", id).Count(&count).Error
	return count > 0, err
}

func CreateTenant(tenant *models.Tenants) error {
	return db.Create(tenant).Error
}

// UpdateTenant 使用 map 更新，兼容 0 值字段（如 burst=0 不会被跳过）
func UpdateTenant(id string, updates map[string]interface{}) error {
	result := db.Model(&models.Tenants{}).Where("id = ?", id).Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return e.ErrTenantNotFound
	}
	return nil
}

// UpdateTenantStatus 乐观锁：仅当当前 status = expectedStatus 时才更新
func UpdateTenantStatus(id, expectedStatus, newStatus string) error {
	result := db.Model(&models.Tenants{}).
		Where("id = ? AND status = ?", id, expectedStatus).
		Updates(map[string]interface{}{"status": newStatus})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		exists, err := CheckTenantIdExists(id)
		if err != nil {
			return err
		}
		if !exists {
			return e.ErrTenantNotFound
		}
		return e.ErrTenantStatusConflict
	}
	return nil
}

func DeleteTenant(id string) error {
	result := db.Where("id = ?", id).Delete(&models.Tenants{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return e.ErrTenantNotFound
	}
	return nil
}
