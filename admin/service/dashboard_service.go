package service

import (
	"fmt"
	"sui-admin/models"
	"sui-admin/repository"
	"time"
)

func GetDashboard(year int, roleCode string, userID string) (models.DashboardSummary, error) {
	if year == 0 {
		year = time.Now().Year()
	}
	filter := models.DashboardFilter{
		Year:     year,
		RoleCode: roleCode,
		UserID:   userID,
	}

	kpiRaw, err := repository.GetDashboardKPI(filter)
	if err != nil {
		return models.DashboardSummary{}, err
	}

	trend, err := repository.GetDashboardMonthlyTrend(filter)
	if err != nil {
		return models.DashboardSummary{}, err
	}

	kpi := models.DashboardKPIVO{
		TotalAmount:  kpiRaw.TotalAmount,
		TotalCost:    kpiRaw.TotalCost,
		TotalProfit:  kpiRaw.TotalProfit,
		IssuedAmount: kpiRaw.IssuedAmount,
		//ReceivedAmount: kpiRaw.ReceivedAmount,
		//UnreceivedAmount: kpiRaw.IssuedAmount - kpiRaw.ReceivedAmount,
		PendingIssueAmount: kpiRaw.TotalAmount - kpiRaw.IssuedAmount,
		TotalCount:         kpiRaw.TotalCount,
	}
	if kpiRaw.TotalAmount > 0 {
		kpi.GrossMargin = kpiRaw.TotalProfit / kpiRaw.TotalAmount
	}
	// if kpiRaw.IssuedAmount > 0 {
	// 	kpi.CollectionRate = kpiRaw.ReceivedAmount / kpiRaw.IssuedAmount
	// }
	topByAmount, err := repository.GetTopCustomersByAmount(filter)
	if err != nil {
		return models.DashboardSummary{}, err
	}
	topByProfit, err := repository.GetTopCustomersByProfit(filter)
	if err != nil {
		return models.DashboardSummary{}, err
	}
	return models.DashboardSummary{
		Year:         year,
		KPI:          kpi,
		MonthlyTrend: fillMissingMonths(year, trend),
		TopByAmount:  topByAmount,
		TopByProfit:  topByProfit,
	}, nil
}

// fillMissingMonths 补齐无数据月份为零值，保证折线图连续
func fillMissingMonths(year int, rows []models.DashboardMonthly) []models.DashboardMonthly {
	dataMap := make(map[string]models.DashboardMonthly, len(rows))
	for _, r := range rows {
		dataMap[r.Month] = r
	}

	endMonth := 12
	if year == time.Now().Year() {
		endMonth = int(time.Now().Month())
	}

	result := make([]models.DashboardMonthly, 0, endMonth)
	for m := 1; m <= endMonth; m++ {
		key := fmt.Sprintf("%d-%02d", year, m)
		if v, ok := dataMap[key]; ok {
			result = append(result, v)
		} else {
			result = append(result, models.DashboardMonthly{Month: key})
		}
	}
	return result
}
