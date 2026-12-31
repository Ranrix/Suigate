package v1

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"sui-admin/models"
	"sui-admin/service"
)

func GetModelPrices(c *gin.Context) {
	list, err := service.ListModelPrices(c.Query("model"))
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 500, "msg": "获取模型价格失败", "data": nil})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "msg": "success", "data": gin.H{"list": list}})
}

func AddModelPrice(c *gin.Context) {
	var price models.ModelPrice
	if err := c.ShouldBindJSON(&price); err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 400, "msg": "价格参数错误，请检查生效时间格式", "data": nil})
		return
	}
	if err := service.CreateModelPrice(price); err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 400, "msg": err.Error(), "data": nil})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "msg": "价格版本已添加", "data": nil})
}

func DeleteFutureModelPrice(c *gin.Context) {
	effectiveFrom, err := time.Parse(time.RFC3339Nano, c.Query("effective_from"))
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"code": 400, "msg": "生效时间格式必须为 RFC3339", "data": nil})
		return
	}
	err = service.DeleteFutureModelPrice(c.Query("model"), effectiveFrom)
	if err != nil {
		code := 500
		if errors.Is(err, service.ErrModelPriceNotFound) {
			code = 404
		}
		c.JSON(http.StatusOK, gin.H{"code": code, "msg": err.Error(), "data": nil})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "msg": "未来价格版本已删除", "data": nil})
}
