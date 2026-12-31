package models

import "time"

type AIProvider struct {
	ID                   string    `json:"id" gorm:"column:id"`
	Name                 string    `json:"name" gorm:"column:name"`
	Protocol             string    `json:"protocol" gorm:"column:protocol"`
	Endpoint             string    `json:"endpoint" gorm:"column:endpoint"`
	Enabled              bool      `json:"enabled" gorm:"column:enabled"`
	CredentialCiphertext []byte    `json:"-" gorm:"column:credential_ciphertext"`
	CredentialNonce      []byte    `json:"-" gorm:"column:credential_nonce"`
	CreatedAt            time.Time `json:"createdAt" gorm:"column:created_at"`
	UpdatedAt            time.Time `json:"updatedAt" gorm:"column:updated_at"`
}

type ProviderView struct {
	ID                   string    `json:"id"`
	Name                 string    `json:"name"`
	Protocol             string    `json:"protocol"`
	Endpoint             string    `json:"endpoint"`
	Enabled              bool      `json:"enabled"`
	CredentialConfigured bool      `json:"credentialConfigured"`
	CreatedAt            time.Time `json:"createdAt"`
	UpdatedAt            time.Time `json:"updatedAt"`
}

type ProviderTestResult struct {
	OK               bool     `json:"ok"`
	LatencyMs        int64    `json:"latencyMs"`
	DiscoveredModels []string `json:"discoveredModels"`
}

type AIModel struct {
	ID          string    `json:"id" gorm:"column:id"`
	ModelID     string    `json:"modelId" gorm:"column:model_id"`
	DisplayName string    `json:"displayName" gorm:"column:display_name"`
	Description string    `json:"description" gorm:"column:description"`
	Enabled     bool      `json:"enabled" gorm:"column:enabled"`
	CreatedAt   time.Time `json:"createdAt" gorm:"column:created_at"`
	UpdatedAt   time.Time `json:"updatedAt" gorm:"column:updated_at"`
}

type AIModelMapping struct {
	ID              string    `json:"id" gorm:"column:id"`
	ModelID         string    `json:"modelId" gorm:"column:model_id"`
	ProviderID      string    `json:"providerId" gorm:"column:provider_id"`
	ProviderName    string    `json:"providerName" gorm:"column:provider_name"`
	ProviderModelID string    `json:"providerModelId" gorm:"column:provider_model_id"`
	Enabled         bool      `json:"enabled" gorm:"column:enabled"`
	Priority        int       `json:"priority" gorm:"column:priority"`
	Weight          int       `json:"weight" gorm:"column:weight"`
	CreatedAt       time.Time `json:"createdAt" gorm:"column:created_at"`
	UpdatedAt       time.Time `json:"updatedAt" gorm:"column:updated_at"`
}

type AIModelView struct {
	AIModel
	Mappings []AIModelMapping `json:"mappings"`
}
