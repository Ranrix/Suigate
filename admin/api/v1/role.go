package v1

import (
	"sui-admin/models"
	"sui-admin/service"

	"github.com/gin-gonic/gin"
	"github.com/unknwon/com"
)

func GetRoleList(c *gin.Context) {
	list, total, err := service.GetRoleList()
	if err != nil {
		c.JSON(500, gin.H{
			"code": 500,
			"msg":  "获取角色列表失败",
			"data": nil,
		})
		return
	}
	c.JSON(200, gin.H{
		"code": 200,
		"msg":  "获取角色列表成功",
		"data": gin.H{
			"list":  list,
			"total": total,
		},
	})
}

func GetRoleByID(c *gin.Context) {
	id := c.Param("id")
	roleID := com.StrTo(id).MustInt()
	role, err := service.GetRoleByID(roleID)
	if err != nil {
		c.JSON(404, gin.H{
			"code": 404,
			"msg":  "角色不存在",
			"data": nil,
		})
		return
	}
	c.JSON(200, gin.H{
		"code": 200,
		"msg":  "获取角色成功",
		"data": role,
	})
}

func AddRole(c *gin.Context) {
	var role models.Role
	if err := c.ShouldBindJSON(&role); err != nil {
		c.JSON(400, gin.H{
			"code": 400,
			"msg":  "参数错误: " + err.Error(),
			"data": nil,
		})
		return
	}
	err := service.AddRole(&role)
	if err != nil {
		c.JSON(500, gin.H{
			"code": 500,
			"msg":  "添加角色失败",
			"data": nil,
		})
		return
	}
	c.JSON(200, gin.H{
		"code": 200,
		"msg":  "添加角色成功",
		"data": nil,
	})
}

func UpdateRole(c *gin.Context) {
	id := c.Param("id")
	roleID := com.StrTo(id).MustInt()
	role, err := service.GetRoleByID(roleID)
	if err != nil {
		c.JSON(404, gin.H{
			"code": 404,
			"msg":  "角色不存在",
			"data": nil,
		})
		return
	}
	if err := c.ShouldBindJSON(role); err != nil {
		c.JSON(400, gin.H{
			"code": 400,
			"msg":  "参数错误: " + err.Error(),
			"data": nil,
		})
		return
	}
	err = service.UpdateRole(role)
	if err != nil {
		c.JSON(500, gin.H{
			"code": 500,
			"msg":  "更新角色失败",
			"data": nil,
		})
		return
	}
	c.JSON(200, gin.H{
		"code": 200,
		"msg":  "更新角色成功",
		"data": nil,
	})
}

func DeleteRole(c *gin.Context) {
	id := c.Param("id")
	roleID := com.StrTo(id).MustInt()
	err := service.DeleteRole(roleID)
	if err != nil {
		c.JSON(500, gin.H{
			"code": 500,
			"msg":  "删除角色失败",
			"data": nil,
		})
		return
	}
	c.JSON(200, gin.H{
		"code": 200,
		"msg":  "删除角色成功",
		"data": nil,
	})
}

func SaveRoleMenus(c *gin.Context) {
	var req models.SaveRoleMenusRequest
	id := c.Param("id")
	roleID := com.StrTo(id).MustInt()
	_, err := service.GetRoleByID(roleID)
	if err != nil {
		c.JSON(404, gin.H{
			"code": 404,
			"msg":  "角色不存在",
			"data": nil,
		})
		return
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{
			"code": 400,
			"msg":  "参数错误: " + err.Error(),
			"data": nil,
		})
		return
	}

	err = service.BatchInsertRoleMenu(roleID, req.MenuIds)
	if err != nil {
		c.JSON(500, gin.H{
			"code": 500,
			"msg":  "保存菜单权限失败",
			"data": nil,
		})
		return
	}
	c.JSON(200, gin.H{
		"code": 200,
		"msg":  "添加菜单权限成功",
		"data": nil,
	})
}

func GetRoleMenuIds(c *gin.Context) {
	id := c.Param("id")
	roleID := com.StrTo(id).MustInt()
	menuIds, err := service.GetMenuIdsByRoleId(roleID)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "msg": "查询失败", "data": nil})
		return
	}
	c.JSON(200, gin.H{"code": 200, "msg": "success", "data": menuIds})
}
