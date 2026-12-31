package models

import "time"

type UsageQuery struct {
	Page       int
	PageSize   int
	TenantID   string
	APIKeyHash string
	Model      string
	StartDate  string
	EndDate    string
	Status     string
}

type UsageSummary struct {
	Requests         int64 `json:"requests" gorm:"column:requests"`
	BillableRequests int64 `json:"billable_requests" gorm:"column:billable_requests"`
	InputTokens      int64 `json:"input_tokens" gorm:"column:input_tokens"`
	OutputTokens     int64 `json:"output_tokens" gorm:"column:output_tokens"`
	CostMicro        int64 `json:"cost_micro" gorm:"column:cost_micro"`
}

type UsageLogItem struct {
	RequestID    string    `json:"request_id" gorm:"column:request_id"`
	TenantID     string    `json:"tenant_id" gorm:"column:tenant_id"`
	TenantName   string    `json:"tenant_name" gorm:"column:tenant_name"`
	APIKeyHash   string    `json:"api_key_hash" gorm:"column:api_key_hash"`
	APIKeyLabel  string    `json:"api_key_label" gorm:"column:api_key_label"`
	Model        string    `json:"model" gorm:"column:model"`
	MappingID    string    `json:"mapping_id" gorm:"column:mapping_id"`
	ProviderName string    `json:"provider_name" gorm:"column:provider_name"`
	RequestPath  string    `json:"request_path" gorm:"column:request_path"`
	Status       int       `json:"status" gorm:"column:status"`
	ErrorMessage string    `json:"error_message" gorm:"column:error_message"`
	Billable     bool      `json:"billable" gorm:"column:billable"`
	InputTokens  int       `json:"input_tokens" gorm:"column:input_tokens"`
	OutputTokens int       `json:"output_tokens" gorm:"column:output_tokens"`
	CostMicro    int64     `json:"cost_micro" gorm:"column:cost_micro"`
	LatencyMs    int       `json:"latency_ms" gorm:"column:latency_ms"`
	CreatedAt    time.Time `json:"created_at" gorm:"column:created_at"`
}

type UsageReport struct {
	Summary UsageSummary   `json:"summary"`
	List    []UsageLogItem `json:"list"`
	Total   int64          `json:"total"`
}

type OperationsDashboard struct {
	Requests     int64                    `json:"requests"`
	InputTokens  int64                    `json:"input_tokens"`
	OutputTokens int64                    `json:"output_tokens"`
	CostMicro    int64                    `json:"cost_micro"`
	SuccessRate  float64                  `json:"success_rate"`
	Daily        []OperationsDashboardDay `json:"daily"`
	Providers    []ProviderHealth         `json:"providers"`
}

type ProviderHealth struct {
	ProviderID   string     `json:"provider_id" gorm:"column:provider_id"`
	ProviderName string     `json:"provider_name" gorm:"column:provider_name"`
	Status       string     `json:"status" gorm:"column:status"`
	Requests15m  int64      `json:"requests_15m" gorm:"column:requests_15m"`
	SuccessRate  float64    `json:"success_rate" gorm:"column:success_rate"`
	AvgLatencyMs float64    `json:"avg_latency_ms" gorm:"column:avg_latency_ms"`
	LastRequest  *time.Time `json:"last_request" gorm:"column:last_request"`
}

type OperationsDashboardDay struct {
	Day          string  `json:"day"`
	Requests     int64   `json:"requests"`
	InputTokens  int64   `json:"input_tokens"`
	OutputTokens int64   `json:"output_tokens"`
	CostMicro    int64   `json:"cost_micro"`
	SuccessRate  float64 `json:"success_rate"`
}

type ModelPrice struct {
	Model            string    `json:"model" gorm:"column:model"`
	InputPriceMicro  int64     `json:"input_price_micro" gorm:"column:input_price_micro"`
	OutputPriceMicro int64     `json:"output_price_micro" gorm:"column:output_price_micro"`
	EffectiveFrom    time.Time `json:"effective_from" gorm:"column:effective_from"`
}
