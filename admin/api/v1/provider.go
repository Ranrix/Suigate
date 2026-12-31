package v1

import (
	"errors"
	"net/http"

	"sui-admin/service"

	"github.com/gin-gonic/gin"
)

type createProviderRequest struct {
	Name       string `json:"name" binding:"required"`
	Protocol   string `json:"protocol" binding:"required"`
	Endpoint   string `json:"endpoint" binding:"required"`
	Enabled    bool   `json:"enabled"`
	Credential string `json:"credential"`
}

type updateProviderRequest struct {
	Name       *string `json:"name"`
	Protocol   *string `json:"protocol"`
	Endpoint   *string `json:"endpoint"`
	Enabled    *bool   `json:"enabled"`
	Credential *string `json:"credential"`
}

func GetAIProviders(c *gin.Context) {
	list, err := service.ListAIProviders()
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 500, "msg": "获取 Provider 列表失败", "data": nil})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "msg": "success", "data": gin.H{"list": list}})
}

func AddAIProvider(c *gin.Context) {
	var req createProviderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 400, "msg": "参数错误", "data": nil})
		return
	}
	provider, err := service.CreateAIProvider(service.ProviderCreateParams{
		Name: req.Name, Protocol: req.Protocol, Endpoint: req.Endpoint,
		Enabled: req.Enabled, Credential: req.Credential,
	})
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 400, "msg": err.Error(), "data": nil})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "msg": "创建成功", "data": provider})
}

func UpdateAIProvider(c *gin.Context) {
	var req updateProviderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 400, "msg": "参数错误", "data": nil})
		return
	}
	provider, err := service.UpdateAIProvider(c.Param("id"), service.ProviderUpdateParams{
		Name: req.Name, Protocol: req.Protocol, Endpoint: req.Endpoint,
		Enabled: req.Enabled, Credential: req.Credential,
	})
	if err != nil {
		code := 400
		if errors.Is(err, service.ErrProviderNotFound) {
			code = 404
		}
		c.JSON(http.StatusOK, gin.H{"code": code, "msg": err.Error(), "data": nil})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "msg": "更新成功", "data": provider})
}

func DeleteAIProvider(c *gin.Context) {
	if err := service.DeleteAIProvider(c.Param("id")); err != nil {
		code := 500
		if errors.Is(err, service.ErrProviderNotFound) {
			code = 404
		}
		c.JSON(http.StatusOK, gin.H{"code": code, "msg": err.Error(), "data": nil})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "msg": "删除成功", "data": nil})
}

func TestAIProvider(c *gin.Context) {
	result, err := service.TestAIProvider(c.Param("id"))
	if err != nil {
		code := 502
		if errors.Is(err, service.ErrProviderNotFound) {
			code = 404
		}
		c.JSON(http.StatusOK, gin.H{"code": code, "msg": err.Error(), "data": result})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "msg": "连接成功", "data": result})
}
