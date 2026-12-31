package models

import "time"

type Api_Keys struct {
	KeyHash   string     `gorm:"column:key_hash;primary_key" json:"keyHash"`
	TenantId  string     `gorm:"column:tenant_id" json:"tenantId"`
	Label     string     `gorm:"column:label" json:"label"`
	RevokedAt *time.Time `gorm:"column:revoked_at" json:"revokedAt"`
	CreatedAt time.Time  `gorm:"column:created_at" json:"createdAt"`
}

// ApiKeyListItem 列表展示用DTO：联表租户名，派生status，key_hash做展示标识（不泄露明文）
type ApiKeyListItem struct {
	KeyHash    string     `gorm:"column:key_hash" json:"keyHash"`
	TenantId   string     `gorm:"column:tenant_id" json:"tenantId"`
	TenantName string     `gorm:"column:tenant_name" json:"tenantName"`
	Label      string     `gorm:"column:label" json:"label"`
	RevokedAt  *time.Time `gorm:"column:revoked_at" json:"revokedAt"`
	CreatedAt  time.Time  `gorm:"column:created_at" json:"createdAt"`
}

type ApiKeyListParams struct {
	Page     int
	PageSize int
	TenantId string
	Label    string
	Status   string // active / revoked，为空则不筛选
	SortBy   string
	SortDesc bool
}
