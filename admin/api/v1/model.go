package v1

import (
	"errors"
	"github.com/gin-gonic/gin"
	"net/http"
	"sui-admin/service"
)

type aiModelRequest struct {
	ModelID     string `json:"modelId"`
	DisplayName string `json:"displayName"`
	Description string `json:"description"`
	Enabled     *bool  `json:"enabled"`
}
type aiModelMappingRequest struct {
	ProviderID      string `json:"providerId"`
	ProviderModelID string `json:"providerModelId"`
	Enabled         *bool  `json:"enabled"`
	Priority        *int   `json:"priority"`
	Weight          *int   `json:"weight"`
}

func GetAIModels(c *gin.Context) {
	items, err := service.ListAIModels()
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 500, "msg": "获取模型列表失败", "data": nil})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "msg": "success", "data": gin.H{"list": items}})
}
func AddAIModel(c *gin.Context) {
	var req aiModelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 400, "msg": "参数错误", "data": nil})
		return
	}
	item, err := service.CreateAIModel(service.AIModelParams{ModelID: req.ModelID, DisplayName: req.DisplayName, Description: req.Description, Enabled: req.Enabled})
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 400, "msg": err.Error(), "data": nil})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "msg": "模型已创建", "data": item})
}
func UpdateAIModel(c *gin.Context) {
	var req aiModelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 400, "msg": "参数错误", "data": nil})
		return
	}
	item, err := service.UpdateAIModel(c.Param("id"), service.AIModelParams{ModelID: req.ModelID, DisplayName: req.DisplayName, Description: req.Description, Enabled: req.Enabled})
	if err != nil {
		code := 400
		if errors.Is(err, service.ErrAIModelNotFound) {
			code = 404
		}
		c.JSON(http.StatusOK, gin.H{"code": code, "msg": err.Error(), "data": nil})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "msg": "模型已更新", "data": item})
}
func DeleteAIModel(c *gin.Context) {
	if err := service.DeleteAIModel(c.Param("id")); err != nil {
		code := 500
		if errors.Is(err, service.ErrAIModelNotFound) {
			code = 404
		}
		c.JSON(http.StatusOK, gin.H{"code": code, "msg": err.Error(), "data": nil})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "msg": "模型已删除", "data": nil})
}
func AddAIModelMapping(c *gin.Context) {
	var req aiModelMappingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 400, "msg": "参数错误", "data": nil})
		return
	}
	item, err := service.CreateAIModelMapping(c.Param("id"), service.AIModelMappingParams{ProviderID: req.ProviderID, ProviderModelID: req.ProviderModelID, Enabled: req.Enabled, Priority: req.Priority, Weight: req.Weight})
	if err != nil {
		code := 400
		if errors.Is(err, service.ErrAIModelNotFound) || errors.Is(err, service.ErrProviderNotFound) {
			code = 404
		}
		c.JSON(http.StatusOK, gin.H{"code": code, "msg": err.Error(), "data": nil})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "msg": "映射已创建", "data": item})
}
func UpdateAIModelMapping(c *gin.Context) {
	var req aiModelMappingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 400, "msg": "参数错误", "data": nil})
		return
	}
	item, err := service.UpdateAIModelMapping(c.Param("id"), c.Param("mappingId"), service.AIModelMappingParams{ProviderID: req.ProviderID, ProviderModelID: req.ProviderModelID, Enabled: req.Enabled, Priority: req.Priority, Weight: req.Weight})
	if err != nil {
		code := 400
		if errors.Is(err, service.ErrAIModelNotFound) || errors.Is(err, service.ErrAIModelMappingNotFound) || errors.Is(err, service.ErrProviderNotFound) {
			code = 404
		}
		c.JSON(http.StatusOK, gin.H{"code": code, "msg": err.Error(), "data": nil})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "msg": "映射已更新", "data": item})
}
func DeleteAIModelMapping(c *gin.Context) {
	if err := service.DeleteAIModelMapping(c.Param("id"), c.Param("mappingId")); err != nil {
		code := 500
		if errors.Is(err, service.ErrAIModelMappingNotFound) {
			code = 404
		}
		c.JSON(http.StatusOK, gin.H{"code": code, "msg": err.Error(), "data": nil})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "msg": "映射已删除", "data": nil})
}
