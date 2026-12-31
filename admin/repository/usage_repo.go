package repository

import (
	"fmt"
	"strings"

	"sui-admin/models"
)

func GetUsageReport(params models.UsageQuery) (models.UsageReport, error) {
	conditions := []string{"1 = 1"}
	args := make([]interface{}, 0, 5)
	if params.TenantID != "" {
		args = append(args, params.TenantID)
		conditions = append(conditions, fmt.Sprintf("ul.tenant_id = $%d", len(args)))
	}
	if params.APIKeyHash != "" {
		args = append(args, params.APIKeyHash)
		conditions = append(conditions, fmt.Sprintf("ul.api_key_hash = $%d", len(args)))
	}
	if params.Model != "" {
		args = append(args, params.Model)
		conditions = append(conditions, fmt.Sprintf("ul.model = $%d", len(args)))
	}
	if params.StartDate != "" {
		args = append(args, params.StartDate)
		conditions = append(conditions, fmt.Sprintf("ul.created_at >= $%d::date", len(args)))
	}
	if params.EndDate != "" {
		args = append(args, params.EndDate)
		conditions = append(conditions, fmt.Sprintf("ul.created_at < ($%d::date + INTERVAL '1 day')", len(args)))
	}
	switch params.Status {
	case "success":
		conditions = append(conditions, "ul.status >= 200 AND ul.status < 400")
	case "client_error":
		conditions = append(conditions, "ul.status >= 400 AND ul.status < 500")
	case "server_error":
		conditions = append(conditions, "ul.status >= 500")
	}
	whereSQL := strings.Join(conditions, " AND ")

	var report models.UsageReport
	summarySQL := fmt.Sprintf(`
		SELECT COUNT(*) AS requests,
		       COUNT(*) FILTER (WHERE ul.billable) AS billable_requests,
		       COALESCE(SUM(CASE WHEN ul.billable THEN ul.input_tokens ELSE 0 END), 0) AS input_tokens,
		       COALESCE(SUM(CASE WHEN ul.billable THEN ul.output_tokens ELSE 0 END), 0) AS output_tokens,
		       COALESCE(SUM(ul.cost_micro), 0) AS cost_micro
		FROM sui_usage_logs ul
		WHERE %s`, whereSQL)
	if err := db.Raw(summarySQL, args...).Scan(&report.Summary).Error; err != nil {
		return report, err
	}

	countSQL := fmt.Sprintf("SELECT COUNT(*) FROM sui_usage_logs ul WHERE %s", whereSQL)
	if err := db.Raw(countSQL, args...).Row().Scan(&report.Total); err != nil {
		return report, err
	}

	listArgs := append([]interface{}(nil), args...)
	limitPos := len(listArgs) + 1
	listArgs = append(listArgs, params.PageSize)
	offsetPos := len(listArgs) + 1
	listArgs = append(listArgs, (params.Page-1)*params.PageSize)
	listSQL := fmt.Sprintf(`
		SELECT ul.request_id, ul.tenant_id, COALESCE(t.name, '') AS tenant_name,
		       ul.api_key_hash, COALESCE(ak.label, '') AS api_key_label,
		       ul.model, ul.mapping_id, COALESCE(provider.name, '') AS provider_name,
		       ul.request_path, ul.status, ul.error_message, ul.billable, ul.input_tokens, ul.output_tokens,
		       ul.cost_micro, ul.latency_ms, ul.created_at
		FROM sui_usage_logs ul
		LEFT JOIN sui_tenants t ON t.id = ul.tenant_id
		LEFT JOIN sui_api_keys ak ON ak.key_hash = ul.api_key_hash
		LEFT JOIN sui_ai_model_mappings mapping ON mapping.id = ul.mapping_id
		LEFT JOIN sui_ai_providers provider ON provider.id = mapping.provider_id
		WHERE %s
		ORDER BY ul.created_at DESC, ul.request_id DESC
		LIMIT $%d OFFSET $%d`, whereSQL, limitPos, offsetPos)
	if err := db.Raw(listSQL, listArgs...).Scan(&report.List).Error; err != nil {
		return report, err
	}
	if report.List == nil {
		report.List = []models.UsageLogItem{}
	}
	return report, nil
}

func GetOperationsDashboard() (models.OperationsDashboard, error) {
	var result models.OperationsDashboard
	if err := db.Raw(`
		SELECT COUNT(*) AS requests,
		       COALESCE(SUM(CASE WHEN billable THEN input_tokens ELSE 0 END), 0) AS input_tokens,
		       COALESCE(SUM(CASE WHEN billable THEN output_tokens ELSE 0 END), 0) AS output_tokens,
		       COALESCE(SUM(cost_micro), 0) AS cost_micro,
	       COALESCE(100.0 * COUNT(*) FILTER (WHERE status >= 200 AND status < 400) / NULLIF(COUNT(*), 0), 0) AS success_rate
		FROM sui_usage_logs WHERE created_at >= now() - INTERVAL '30 days'`).Scan(&result).Error; err != nil {
		return result, err
	}
	var rows []models.OperationsDashboardDay
	if err := db.Raw(`
		SELECT to_char(created_at::date, 'YYYY-MM-DD') AS day, COUNT(*) AS requests,
		       COALESCE(SUM(CASE WHEN billable THEN input_tokens ELSE 0 END), 0) AS input_tokens,
		       COALESCE(SUM(CASE WHEN billable THEN output_tokens ELSE 0 END), 0) AS output_tokens,
	       COALESCE(SUM(cost_micro), 0) AS cost_micro,
	       COALESCE(100.0 * COUNT(*) FILTER (WHERE status >= 200 AND status < 400) / NULLIF(COUNT(*), 0), 0) AS success_rate
		FROM sui_usage_logs
		WHERE created_at >= CURRENT_DATE - INTERVAL '29 days'
		GROUP BY created_at::date ORDER BY created_at::date`).Scan(&rows).Error; err != nil {
		return result, err
	}
	result.Daily = rows
	if result.Daily == nil {
		result.Daily = []models.OperationsDashboardDay{}
	}
	if err := db.Raw(`
		SELECT provider.id AS provider_id, provider.name AS provider_name,
		       COUNT(usage.request_id) AS requests_15m,
	       COALESCE(100.0 * COUNT(usage.request_id) FILTER (WHERE usage.status < 500) / NULLIF(COUNT(usage.request_id), 0), 0) AS success_rate,
	       COALESCE(AVG(usage.latency_ms), 0) AS avg_latency_ms,
	       MAX(usage.created_at) AS last_request,
	       CASE
	         WHEN COUNT(usage.request_id) = 0 THEN 'unknown'
	         WHEN 100.0 * COUNT(usage.request_id) FILTER (WHERE usage.status < 500) / COUNT(usage.request_id) < 90 THEN 'unavailable'
	         WHEN 100.0 * COUNT(usage.request_id) FILTER (WHERE usage.status < 500) / COUNT(usage.request_id) < 98 THEN 'degraded'
	         ELSE 'healthy'
	       END AS status
		FROM sui_ai_providers provider
		LEFT JOIN sui_ai_model_mappings mapping ON mapping.provider_id = provider.id AND mapping.enabled = TRUE
		LEFT JOIN sui_usage_logs usage ON usage.mapping_id = mapping.id AND usage.created_at >= now() - INTERVAL '15 minutes'
		WHERE provider.enabled = TRUE
		GROUP BY provider.id, provider.name
		ORDER BY provider.name`).Scan(&result.Providers).Error; err != nil {
		return result, err
	}
	if result.Providers == nil {
		result.Providers = []models.ProviderHealth{}
	}
	return result, nil
}
