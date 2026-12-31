package repository

import (
	"fmt"
	"sui-admin/models"
)

func buildRoleCondition(filter models.DashboardFilter) (sql string, arg string) {
	switch filter.RoleCode {
	case "business":
		return "AND created_by = ?", filter.UserID
	case "medium":
		return "AND executor_name = ?", filter.UserID
	case "finance":
		return "AND issue_user = ?", filter.UserID
	default:
		return "", ""
	}
}

// func GetDashboardKPI(year int) (kpi models.DashboardKPI, err error) {
// 	err = db.Raw(`
// 		SELECT
// 			COALESCE(SUM(amount), 0)                                           AS total_amount,
// 			COALESCE(SUM(cost_amount + cost_amount2), 0)                       AS total_cost,
// 			COALESCE(SUM(profit_amount), 0)                                    AS total_profit,
// 			COALESCE(SUM(CASE WHEN issue_time IS NOT NULL THEN amount END), 0) AS issued_amount,
// 			COALESCE(SUM(CASE WHEN is_full_payment = 1  THEN amount END), 0)   AS received_amount
// 		FROM media_order
// 		WHERE deleted_at IS NULL
// 		 AND execute_time IS NOT NULL
// 		  AND YEAR(execute_time) = ?
// 	`, year).Scan(&kpi).Error
// 	return
// } //--AND issue_time IS NOT NULL

// func GetDashboardMonthlyTrend(year int) (rows []models.DashboardMonthly, err error) {
// 	err = db.Raw(`
// 		SELECT
// 			DATE_FORMAT(execute_time, '%Y-%m')                                   AS month,
// 			COALESCE(SUM(amount), 0)                                           AS total_amount,
// 			COALESCE(SUM(cost_amount + cost_amount2), 0)                       AS total_cost,
// 			COALESCE(SUM(profit_amount), 0)                                    AS total_profit,
// 			COALESCE(SUM(CASE WHEN issue_time IS NOT NULL THEN amount END), 0) AS issued_amount,
// 			COALESCE(SUM(CASE WHEN is_full_payment = 1  THEN amount END), 0)   AS received_amount
// 		FROM media_order
// 		WHERE deleted_at IS NULL
// 		   AND execute_time IS NOT NULL
// 		  AND YEAR(execute_time) = ?
// 		GROUP BY DATE_FORMAT(execute_time, '%Y-%m')
// 		ORDER BY month ASC
// 	`, year).Scan(&rows).Error
// 	return
// }

func GetDashboardKPI(filter models.DashboardFilter) (kpi models.DashboardKPI, err error) {
	roleSQL, roleArg := buildRoleCondition(filter)
	query := fmt.Sprintf(`
		SELECT
			COALESCE(SUM(amount), 0)                                           AS total_amount,
			COALESCE(SUM(cost_amount + cost_amount2), 0)                       AS total_cost,
			COALESCE(SUM(profit_amount), 0)                                    AS total_profit,
			COALESCE(SUM(CASE WHEN issue_time IS NOT NULL THEN amount END), 0) AS issued_amount,
			COUNT(*)                                                           AS total_count
		FROM media_order
		WHERE deleted_at IS NULL
		  AND execute_time IS NOT NULL
		  AND YEAR(execute_time) = ?
		  %s
	`, roleSQL)

	args := []interface{}{filter.Year}
	if roleArg != "" {
		args = append(args, roleArg)
	}

	err = db.Raw(query, args...).Scan(&kpi).Error
	return
}

func GetDashboardMonthlyTrend(filter models.DashboardFilter) (rows []models.DashboardMonthly, err error) {
	roleSQL, roleArg := buildRoleCondition(filter)
	query := fmt.Sprintf(`
		SELECT
			DATE_FORMAT(execute_time, '%%Y-%%m')                               AS month,
			COALESCE(SUM(amount), 0)                                           AS total_amount,
			COALESCE(SUM(cost_amount + cost_amount2), 0)                       AS total_cost,
			COALESCE(SUM(profit_amount), 0)                                    AS total_profit,
			COALESCE(SUM(CASE WHEN issue_time IS NOT NULL THEN amount END), 0) AS issued_amount
		FROM media_order
		WHERE deleted_at IS NULL
		  AND execute_time IS NOT NULL
		  AND YEAR(execute_time) = ?
		  %s
		GROUP BY DATE_FORMAT(execute_time, '%%Y-%%m')
		ORDER BY month ASC
	`, roleSQL)

	args := []interface{}{filter.Year}
	if roleArg != "" {
		args = append(args, roleArg)
	}

	err = db.Raw(query, args...).Scan(&rows).Error
	return
}

//

func GetTopCustomersByAmount(filter models.DashboardFilter) (rows []models.CustomerRank, err error) {
	roleSQL, roleArg := buildRoleCondition(filter)
	query := fmt.Sprintf(`
		SELECT
			customer_no,
			customer_name,
			COALESCE(SUM(amount), 0)        AS total_amount,
			COALESCE(SUM(profit_amount), 0) AS total_profit
		FROM media_order
		WHERE deleted_at IS NULL
		  AND execute_time IS NOT NULL
		  AND YEAR(execute_time) = ?
		  %s
		GROUP BY customer_no, customer_name
		ORDER BY total_amount DESC
		LIMIT 6
	`, roleSQL)

	args := []interface{}{filter.Year}
	if roleArg != "" {
		args = append(args, roleArg)
	}
	err = db.Raw(query, args...).Scan(&rows).Error
	return
}

func GetTopCustomersByProfit(filter models.DashboardFilter) (rows []models.CustomerRank, err error) {
	roleSQL, roleArg := buildRoleCondition(filter)
	query := fmt.Sprintf(`
		SELECT
			customer_no,
			customer_name,
			COALESCE(SUM(amount), 0)        AS total_amount,
			COALESCE(SUM(profit_amount), 0) AS total_profit
		FROM media_order
		WHERE deleted_at IS NULL
		  AND execute_time IS NOT NULL
		  AND YEAR(execute_time) = ?
		  %s
		GROUP BY customer_no, customer_name
		ORDER BY total_profit DESC
		LIMIT 6
	`, roleSQL)

	args := []interface{}{filter.Year}
	if roleArg != "" {
		args = append(args, roleArg)
	}
	err = db.Raw(query, args...).Scan(&rows).Error
	return
}
