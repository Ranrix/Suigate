package models

import "time"

type Tenants struct {
	Id        string    `gorm:"column:id;primary_key" json:"id"`
	Name      string    `gorm:"column:name" json:"name"`
	Rps       float64   `gorm:"column:rps" json:"rps"`
	Burst     int       `gorm:"column:burst" json:"burst"`
	DailyCap  int       `gorm:"column:daily_cap" json:"dailyCap"`
	Status    string    `gorm:"column:status" json:"status"` // active / suspended
	CreatedAt time.Time `gorm:"column:created_at" json:"createdAt"`
	UpdatedAt time.Time `gorm:"column:updated_at" json:"updatedAt"`
}

type TenantListParams struct {
	Page     int
	PageSize int
	Name     string
	Status   string
	SortBy   string
	SortDesc bool
}
