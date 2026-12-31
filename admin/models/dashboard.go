package models

// DashboardKPI 年度 KPI 汇总
// type DashboardKPI struct {
// 	TotalAmount    float64 `json:"total_amount"`
// 	TotalCost      float64 `json:"total_cost"`
// 	TotalProfit    float64 `json:"total_profit"`
// 	IssuedAmount   float64 `json:"issued_amount"`
// 	ReceivedAmount float64 `json:"received_amount"`
// }

// DashboardMonthly 月度趋势单条数据
type DashboardMonthly struct {
	Month          string  `json:"month"` // "2024-01"
	TotalAmount    float64 `json:"total_amount"`
	TotalCost      float64 `json:"total_cost"`
	TotalProfit    float64 `json:"total_profit"`
	IssuedAmount   float64 `json:"issued_amount"`
	ReceivedAmount float64 `json:"received_amount"`
}

// service
// type DashboardKPIVO struct {
// 	TotalAmount        float64 `json:"total_amount"`
// 	TotalCost          float64 `json:"total_cost"`
// 	TotalProfit        float64 `json:"total_profit"`
// 	IssuedAmount       float64 `json:"issued_amount"`
// 	ReceivedAmount     float64 `json:"received_amount"`
// 	UnreceivedAmount   float64 `json:"unreceived_amount"`
// 	GrossMargin        float64 `json:"gross_margin"`         // 毛利率 0~1
// 	CollectionRate     float64 `json:"collection_rate"`      // 收款率 0~1
// 	PendingIssueAmount float64 `json:"pending_issue_amount"` // 待核发
// }

type DashboardKPI struct {
	TotalAmount  float64 `json:"total_amount"`
	TotalCost    float64 `json:"total_cost"`
	TotalProfit  float64 `json:"total_profit"`
	IssuedAmount float64 `json:"issued_amount"`
	TotalCount   int     `json:"total_count"`
}

// service VO
type DashboardKPIVO struct {
	TotalAmount        float64 `json:"total_amount"`
	TotalCost          float64 `json:"total_cost"`
	TotalProfit        float64 `json:"total_profit"`
	IssuedAmount       float64 `json:"issued_amount"`
	PendingIssueAmount float64 `json:"pending_issue_amount"`
	GrossMargin        float64 `json:"gross_margin"`
	TotalCount         int     `json:"total_count"`
}

type DashboardSummary struct {
	Year         int                `json:"year"`
	KPI          DashboardKPIVO     `json:"kpi"`
	MonthlyTrend []DashboardMonthly `json:"monthly_trend"`
	TopByAmount  []CustomerRank     `json:"top_by_amount"`
	TopByProfit  []CustomerRank     `json:"top_by_profit"`
}

type DashboardFilter struct {
	Year     int
	RoleCode string
	UserID   string
}

type CustomerRank struct {
	CustomerNo   string  `json:"customer_no"`
	CustomerName string  `json:"customer_name"`
	TotalAmount  float64 `json:"total_amount"`
	TotalProfit  float64 `json:"total_profit"`
}
