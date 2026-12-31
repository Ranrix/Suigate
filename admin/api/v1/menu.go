package v1

import (
	"errors"
	"strconv"
	"sui-admin/models"
	"sui-admin/pkg/e"
	"sui-admin/service"

	"github.com/gin-gonic/gin"
)

func GetMenuList(c *gin.Context) {
	list, total, err := service.GetMenuList()
	if err != nil {
		c.JSON(500, gin.H{
			"code": 500,
			"msg":  "获取菜单列表失败",
			"data": nil,
		})
		return
	}
	c.JSON(200, gin.H{
		"code": 200,
		"msg":  "获取菜单列表成功",
		"data": gin.H{
			"list":  list,
			"total": total,
		},
	})
}

func GetAllMenus(c *gin.Context) {
	list, err := service.GetAllMenus()
	if err != nil {
		c.JSON(500, gin.H{
			"code": 500,
			"msg":  "获取菜单列表失败",
			"data": nil,
		})
		return
	}
	c.JSON(200, gin.H{
		"code": 200,
		"msg":  "获取菜单列表成功",
		"data": list,
	})
}

func GetMenuTree(c *gin.Context) {
	tree, err := service.GetMenuTree()
	if err != nil {
		c.JSON(500, gin.H{"code": e.ERROR, "msg": e.GetMsg(e.ERROR), "data": nil})
		return
	}
	c.JSON(200, gin.H{"code": e.SUCCESS, "msg": e.GetMsg(e.SUCCESS), "data": tree})
}

func CreateMenu(c *gin.Context) {
	var req models.MenuRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": e.INVALID_PARAMS, "msg": err.Error(), "data": nil})
		return
	}

	menu := &models.Menu{
		ParentID: req.ParentID, Title: req.Title, Path: req.Path,
		Component: req.Component, Icon: req.Icon, Permission: req.Permission,
		Type: req.Type, Status: req.Status, Sort: req.Sort,
	}

	if err := service.CreateMenu(menu); err != nil {
		if errors.Is(err, e.ErrMenuTitleExists) {
			c.JSON(500, gin.H{"code": e.ERROR, "msg": err.Error(), "data": nil})
			return
		}
		c.JSON(500, gin.H{"code": e.ERROR, "msg": e.GetMsg(e.ERROR), "data": nil})
		return
	}
	c.JSON(200, gin.H{"code": e.SUCCESS, "msg": e.GetMsg(e.SUCCESS), "data": menu})
}

func UpdateMenu(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(400, gin.H{"code": e.INVALID_PARAMS, "msg": "无效的ID", "data": nil})
		return
	}

	var req models.MenuRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": e.INVALID_PARAMS, "msg": err.Error(), "data": nil})
		return
	}

	menu := &models.Menu{
		ParentID: req.ParentID, Title: req.Title, Path: req.Path,
		Component: req.Component, Icon: req.Icon, Permission: req.Permission,
		Type: req.Type, Status: req.Status, Sort: req.Sort,
	}

	if err := service.UpdateMenu(id, menu); err != nil {
		switch {
		case errors.Is(err, e.ErrMenuNotFound), errors.Is(err, e.ErrMenuTitleExists):
			c.JSON(500, gin.H{"code": e.ERROR, "msg": err.Error(), "data": nil})
		default:
			c.JSON(500, gin.H{"code": e.ERROR, "msg": e.GetMsg(e.ERROR), "data": nil})
		}
		return
	}
	c.JSON(200, gin.H{"code": e.SUCCESS, "msg": e.GetMsg(e.SUCCESS), "data": nil})
}

func DeleteMenu(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(400, gin.H{"code": e.INVALID_PARAMS, "msg": "无效的ID", "data": nil})
		return
	}

	if err := service.DeleteMenu(id); err != nil {
		switch {
		case errors.Is(err, e.ErrMenuNotFound), errors.Is(err, e.ErrMenuHasChildren):
			c.JSON(500, gin.H{"code": e.ERROR, "msg": err.Error(), "data": nil})
		default:
			c.JSON(500, gin.H{"code": e.ERROR, "msg": e.GetMsg(e.ERROR), "data": nil})
		}
		return
	}
	c.JSON(200, gin.H{"code": e.SUCCESS, "msg": e.GetMsg(e.SUCCESS), "data": nil})
}

func UpdateMenuStatus(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(400, gin.H{"code": e.INVALID_PARAMS, "msg": "无效的ID", "data": nil})
		return
	}

	var req models.MenuStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": e.INVALID_PARAMS, "msg": err.Error(), "data": nil})
		return
	}

	if err := service.UpdateMenuStatus(id, req.Status); err != nil {
		if errors.Is(err, e.ErrMenuNotFound) {
			c.JSON(500, gin.H{"code": e.ERROR, "msg": err.Error(), "data": nil})
			return
		}
		c.JSON(500, gin.H{"code": e.ERROR, "msg": e.GetMsg(e.ERROR), "data": nil})
		return
	}
	c.JSON(200, gin.H{"code": e.SUCCESS, "msg": e.GetMsg(e.SUCCESS), "data": nil})
}
