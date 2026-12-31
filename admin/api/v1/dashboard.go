package v1

import (
	"net/http"
	"strconv"
	"sui-admin/service"
	util "sui-admin/utils"

	"github.com/gin-gonic/gin"
	"github.com/unknwon/com"
)

// GetDashboard godoc
// GET /api/dashboard?year=2024
func GetDashboard(c *gin.Context) {
	yearStr := c.Query("year")
	var year int
	if yearStr != "" {
		var err error
		year, err = strconv.Atoi(yearStr)
		if err != nil || year < 2000 || year > 2100 {
			c.JSON(http.StatusBadRequest, gin.H{"code": 400, "msg": "year 参数无效"})
			return
		}
	}
	roleCode := util.GetUserRols(c)
	userID := util.GetUserID(c)
	data, err := service.GetDashboard(year, roleCode, com.ToStr(userID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "查询失败: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok", "data": data})
}
