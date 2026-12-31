package service

import (
	"fmt"
	"strings"
	"time"

	"sui-admin/models"
	"sui-admin/repository"
)

func GetUsageReport(params models.UsageQuery) (models.UsageReport, error) {
	if params.Page <= 0 {
		params.Page = 1
	}
	if params.PageSize <= 0 || params.PageSize > 100 {
		params.PageSize = 20
	}
	params.TenantID = strings.TrimSpace(params.TenantID)
	params.APIKeyHash = strings.TrimSpace(params.APIKeyHash)
	params.Model = strings.TrimSpace(params.Model)
	for _, date := range []string{params.StartDate, params.EndDate} {
		if date == "" {
			continue
		}
		if _, err := time.Parse("2006-01-02", date); err != nil {
			return models.UsageReport{}, fmt.Errorf("日期格式必须为 YYYY-MM-DD")
		}
	}
	if params.StartDate != "" && params.EndDate != "" && params.StartDate > params.EndDate {
		return models.UsageReport{}, fmt.Errorf("开始日期不能晚于结束日期")
	}
	return repository.GetUsageReport(params)
}

func GetOperationsDashboard() (models.OperationsDashboard, error) {
	return repository.GetOperationsDashboard()
}
