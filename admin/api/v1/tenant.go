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

func GetTenantList(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "20"))

	params := models.TenantListParams{
		Page:     page,
		PageSize: pageSize,
		Name:     c.Query("name"),
		Status:   c.Query("status"),
		SortBy:   c.Query("sortBy"),
		SortDesc: c.Query("sortDesc") == "true",
	}

	list, total, err := service.ListTenants(params)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 500, "msg": "查询租户列表失败", "data": nil})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "msg": "success", "data": gin.H{"list": list, "total": total}})
}

func GetTenantDetail(c *gin.Context) {
	id := c.Param("id")
	tenant, err := service.GetTenantDetail(id)
	if err != nil {
		if errors.Is(err, e.ErrTenantNotFound) {
			c.JSON(http.StatusOK, gin.H{"code": 404, "msg": "租户不存在", "data": nil})
			return
		}
		c.JSON(http.StatusOK, gin.H{"code": 500, "msg": "查询租户详情失败", "data": nil})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "msg": "success", "data": tenant})
}

type addTenantReq struct {
	Id       string  `json:"id" binding:"required"`
	Name     string  `json:"name" binding:"required"`
	Rps      float64 `json:"rps" binding:"required"`
	Burst    int     `json:"burst" binding:"required"`
	DailyCap int     `json:"dailyCap"`
}

func AddTenant(c *gin.Context) {
	var req addTenantReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 400, "msg": "参数错误", "data": nil})
		return
	}

	err := service.CreateTenant(service.TenantCreateParams{
		Id: req.Id, Name: req.Name, Rps: req.Rps, Burst: req.Burst, DailyCap: req.DailyCap,
	})
	if err != nil {
		switch {
		case errors.Is(err, e.ErrTenantIdExists):
			c.JSON(http.StatusOK, gin.H{"code": 409, "msg": "租户ID已存在", "data": nil})
		case errors.Is(err, e.ErrParamsInvalid):
			c.JSON(http.StatusOK, gin.H{"code": 400, "msg": "参数不合法", "data": nil})
		default:
			c.JSON(http.StatusOK, gin.H{"code": 500, "msg": "创建租户失败", "data": nil})
		}
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "msg": "创建成功", "data": nil})
}

type updateTenantReq struct {
	Name     *string  `json:"name"`
	Rps      *float64 `json:"rps"`
	Burst    *int     `json:"burst"`
	DailyCap *int     `json:"dailyCap"`
}

func UpdateTenant(c *gin.Context) {
	id := c.Param("id")
	var req updateTenantReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 400, "msg": "参数错误", "data": nil})
		return
	}

	err := service.UpdateTenant(id, service.TenantUpdateParams{
		Name: req.Name, Rps: req.Rps, Burst: req.Burst, DailyCap: req.DailyCap,
	})
	if err != nil {
		switch {
		case errors.Is(err, service.ErrTenantCacheInvalidation):
			c.JSON(http.StatusOK, gin.H{"code": 503, "msg": "租户数据已写入，但 Redis 缓存同步失败；请检查 Admin 与 Gateway 的 Redis 配置", "data": nil})
		case errors.Is(err, e.ErrTenantNotFound):
			c.JSON(http.StatusOK, gin.H{"code": 404, "msg": "租户不存在", "data": nil})
		case errors.Is(err, e.ErrParamsInvalid):
			c.JSON(http.StatusOK, gin.H{"code": 400, "msg": "参数不合法", "data": nil})
		default:
			c.JSON(http.StatusOK, gin.H{"code": 500, "msg": "更新租户失败", "data": nil})
		}
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "msg": "更新成功", "data": nil})
}

func handleTenantStatusErr(c *gin.Context, err error, action string) {
	if err != nil {
		switch {
		case errors.Is(err, service.ErrTenantCacheInvalidation):
			c.JSON(http.StatusOK, gin.H{"code": 503, "msg": action + "状态已写入，但 Redis 缓存同步失败；请检查 Admin 与 Gateway 的 Redis 配置", "data": nil})
		case errors.Is(err, e.ErrTenantNotFound):
			c.JSON(http.StatusOK, gin.H{"code": 404, "msg": "租户不存在", "data": nil})
		case errors.Is(err, e.ErrTenantStatusConflict):
			c.JSON(http.StatusOK, gin.H{"code": 409, "msg": "租户状态已变更，请刷新后重试", "data": nil})
		default:
			c.JSON(http.StatusOK, gin.H{"code": 500, "msg": action + "租户失败", "data": nil})
		}
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "msg": action + "成功", "data": nil})
}

func SuspendTenant(c *gin.Context) {
	handleTenantStatusErr(c, service.SuspendTenant(c.Param("id")), "挂起")
}
func ActivateTenant(c *gin.Context) {
	handleTenantStatusErr(c, service.ActivateTenant(c.Param("id")), "启用")
}

func DeleteTenant(c *gin.Context) {
	id := c.Param("id")
	if err := service.DeleteTenant(id); err != nil {
		if errors.Is(err, e.ErrTenantNotFound) {
			c.JSON(http.StatusOK, gin.H{"code": 404, "msg": "租户不存在", "data": nil})
			return
		}
		c.JSON(http.StatusOK, gin.H{"code": 500, "msg": "删除租户失败", "data": nil})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "msg": "删除成功", "data": nil})
}
