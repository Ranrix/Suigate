package v1

import (
	"net/http"
	"strconv"

	"sui-admin/models"
	"sui-admin/service"

	"github.com/gin-gonic/gin"
)

func GetUsageReport(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "20"))
	params := models.UsageQuery{
		Page:       page,
		PageSize:   pageSize,
		TenantID:   c.Query("tenantId"),
		APIKeyHash: c.Query("apiKeyHash"),
		Model:      c.Query("model"),
		StartDate:  c.Query("startDate"),
		EndDate:    c.Query("endDate"),
		Status:     c.Query("status"),
	}
	report, err := service.GetUsageReport(params)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 400, "msg": err.Error(), "data": nil})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "msg": "success", "data": report})
}

func GetOperationsDashboard(c *gin.Context) {
	data, err := service.GetOperationsDashboard()
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 500, "msg": "运营数据查询失败", "data": nil})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "msg": "success", "data": data})
}
