package v1

import (
	"errors"
	"net/http"
	"strconv"

	"sui-admin/models"
	"sui-admin/pkg/e"
	"sui-admin/service"

	"github.com/gin-gonic/gin"
)

func GetApiKeyList(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "20"))

	params := models.ApiKeyListParams{
		Page:     page,
		PageSize: pageSize,
		TenantId: c.Query("tenantId"),
		Label:    c.Query("label"),
		Status:   c.Query("status"),
		SortBy:   c.Query("sortBy"),
		SortDesc: c.Query("sortDesc") == "true",
	}

	list, total, err := service.ListApiKeys(params)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 500, "msg": "查询API Key列表失败", "data": nil})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "msg": "success", "data": gin.H{"list": list, "total": total}})
}

type addApiKeyReq struct {
	TenantId string `json:"tenantId" binding:"required"`
	Label    string `json:"label"`
}

func AddApiKey(c *gin.Context) {
	var req addApiKeyReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 400, "msg": "参数错误", "data": nil})
		return
	}

	result, err := service.CreateApiKey(req.TenantId, req.Label)
	if err != nil {
		switch {
		case errors.Is(err, e.ErrTenantNotFound):
			c.JSON(http.StatusOK, gin.H{"code": 404, "msg": "关联租户不存在", "data": nil})
		case errors.Is(err, e.ErrParamsInvalid):
			c.JSON(http.StatusOK, gin.H{"code": 400, "msg": "参数不合法", "data": nil})
		default:
			c.JSON(http.StatusOK, gin.H{"code": 500, "msg": "创建API Key失败", "data": nil})
		}
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "msg": "创建成功，请立即保存该Key，关闭后将无法再次查看", "data": result})
}

func RevokeApiKey(c *gin.Context) {
	keyHash := c.Param("keyHash")
	err := service.RevokeApiKey(keyHash)
	if err != nil {
		switch {
		case errors.Is(err, e.ErrApiKeyNotFound):
			c.JSON(http.StatusOK, gin.H{"code": 404, "msg": "API Key不存在", "data": nil})
		case errors.Is(err, e.ErrApiKeyAlreadyRevoked):
			c.JSON(http.StatusOK, gin.H{"code": 409, "msg": "该Key已被吊销", "data": nil})
		default:
			c.JSON(http.StatusOK, gin.H{"code": 500, "msg": "吊销API Key失败", "data": nil})
		}
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "msg": "吊销成功", "data": nil})
}

func DeleteApiKey(c *gin.Context) {
	keyHash := c.Param("keyHash")
	err := service.DeleteApiKey(keyHash)
	if err != nil {
		switch {
		case errors.Is(err, e.ErrApiKeyNotFound):
			c.JSON(http.StatusOK, gin.H{"code": 404, "msg": "API Key不存在", "data": nil})
		case errors.Is(err, e.ErrApiKeyNotRevoked):
			c.JSON(http.StatusOK, gin.H{"code": 400, "msg": "仅可删除已吊销的API Key", "data": nil})
		default:
			c.JSON(http.StatusOK, gin.H{"code": 500, "msg": "删除API Key失败", "data": nil})
		}
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "msg": "删除成功", "data": nil})
}
