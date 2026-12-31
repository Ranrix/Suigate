package v1

import (
	"sui-admin/models"
	"sui-admin/service"
	util "sui-admin/utils"

	"github.com/gin-gonic/gin"
	"github.com/unknwon/com"
)

// type UserInfoRequest struct {
// 	Username string `json:"username" binding:"required,min=3,max=50"`
// 	Password string `json:"password" binding:"required,min=5,max=100"`
// 	Nickname string `json:"nickname" binding:"required,min=3,max=50"`
// 	Avatar   string `json:"avatar" binding:"required,url"`
// 	Mobile   string `json:"mobile" binding:"required,len=11"`
// 	Email    string `json:"email" binding:"required,email"`
// 	Status   int    `json:"status" binding:"required,oneof=0 1"`
// }

func GetUserList(c *gin.Context) {
	list, total, err := service.GetUserList()
	if err != nil {
		c.JSON(500, gin.H{
			"code": 500,
			"msg":  "获取用户列表失败",
			"data": nil,
		})
		return
	}
	c.JSON(200, gin.H{
		"code": 200,
		"msg":  "获取用户列表成功",
		"data": gin.H{
			"list":  list,
			"total": total,
		},
	})
}

func GetNewUserList(c *gin.Context) {
	list, total, err := service.GetNewUserList()
	if err != nil {
		c.JSON(500, gin.H{
			"code": 500,
			"msg":  "获取用户列表失败",
			"data": nil,
		})
		return
	}
	c.JSON(200, gin.H{
		"code": 200,
		"msg":  "获取用户列表成功",
		"data": gin.H{
			"list":  list,
			"total": total,
		},
	})
}

func AddUser(c *gin.Context) {
	var user models.AddUserRequest
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(400, gin.H{
			"code": 400,
			"msg":  "参数错误: " + err.Error(),
			"data": nil,
		})
		return
	}
	err := service.AddUser(user)
	if err != nil {
		c.JSON(500, gin.H{
			"code": 500,
			"msg":  "添加用户失败",
			"data": nil,
		})
		return
	}
	c.JSON(200, gin.H{
		"code": 200,
		"msg":  "添加用户成功",
		"data": nil,
	})
}

func UpdateUser(c *gin.Context) {
	id := c.Param("id")
	//var user models.User
	userID := com.StrTo(id).MustInt()
	var req models.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{
			"code": 400,
			"msg":  "参数错误: " + err.Error(),
		})
		return
	}
	req.ID = userID
	// user, err := service.GetUserByID(userID)
	// if err != nil {
	// 	c.JSON(404, gin.H{
	// 		"code": 404,
	// 		"msg":  "用户不存在",
	// 		"data": nil,
	// 	})
	// 	return
	// }
	// if err := c.ShouldBindJSON(user); err != nil {
	// 	c.JSON(400, gin.H{
	// 		"code": 400,
	// 		"msg":  "参数错误: " + err.Error(),
	// 		"data": nil,
	// 	})
	// 	return
	// }
	err := service.UpdateUser(req)
	if err != nil {
		c.JSON(500, gin.H{
			"code": 500,
			"msg":  "更新用户失败",
			"data": nil,
		})
		return
	}
	c.JSON(200, gin.H{
		"code": 200,
		"msg":  "更新用户成功",
		"data": nil,
	})
}

func DeleteUser(c *gin.Context) {
	id := c.Param("id")
	userID := com.StrTo(id).MustInt()
	err := service.DeleteUser(userID)
	if err != nil {
		c.JSON(500, gin.H{
			"code": 500,
			"msg":  "删除用户失败",
			"data": nil,
		})
		return
	}
	c.JSON(200, gin.H{
		"code": 200,
		"msg":  "删除用户成功",
		"data": nil,
	})
}

func ResetPassword(c *gin.Context) {
	id := com.StrTo(c.Param("id")).MustInt()
	temporaryPassword, err := service.ResetUserPassword(id)
	if err != nil {
		c.JSON(500, gin.H{
			"code": 500,
			"msg":  "重置密码失败",
		})
		return
	}
	c.Header("Cache-Control", "no-store")
	c.Header("Pragma", "no-cache")
	c.JSON(200, gin.H{
		"code": 200,
		"msg":  "密码已重置，请安全传递临时密码",
		"data": gin.H{
			"temporary_password": temporaryPassword,
		},
	})
}

// 获取用户字典（id-name）
func GetUserDict(c *gin.Context) {
	dict, err := service.GetUserDict()
	if err != nil {
		c.JSON(500, gin.H{
			"code": 500,
			"msg":  "获取用户字典失败",
			"data": nil,
		})
		return
	}
	c.JSON(200, gin.H{
		"code": 200,
		"msg":  "获取用户字典成功",
		"data": dict,
	})
}

// 修改密码
func ChangePassword(c *gin.Context) {
	var req struct {
		OldPassword string `json:"old_password" binding:"required"`
		NewPassword string `json:"new_password" binding:"required,min=6"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"code": 400, "msg": "参数错误"})
		return
	}

	userID := util.GetUserID(c)
	if err := service.ChangePassword(userID, req.OldPassword, req.NewPassword); err != nil {
		c.JSON(200, gin.H{"code": 400, "msg": err.Error()})
		return
	}

	c.JSON(200, gin.H{"code": 200, "msg": "密码修改成功"})
}

func CheckUsername(c *gin.Context) {
	username := c.Query("username")
	if username == "" {
		c.JSON(200, gin.H{"code": 200, "data": gin.H{"available": false}})
		return
	}
	available, err := service.CheckUsernameAvailable(username)
	if err != nil {
		c.JSON(500, gin.H{"code": 500, "msg": "检查失败"})
		return
	}
	c.JSON(200, gin.H{"code": 200, "data": gin.H{"available": available}})
}

// 编辑头像
func UpdateAvatarHandler(c *gin.Context) {
	var req models.UpdateAvatarRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(200, gin.H{"code": 400, "msg": "参数错误"})
		return
	}

	// 只允许修改自己的头像（如果业务上不允许管理员代改）
	if util.GetUserID(c) != req.ID {
		c.JSON(200, gin.H{"code": 403, "msg": "无权修改他人头像"})
		return
	}

	if err := service.UpdateAvatar(req); err != nil {
		//zap.L().Error("更新头像失败", zap.Error(err))
		c.JSON(200, gin.H{"code": 500, "msg": "更新头像失败"})
		return
	}

	c.JSON(200, gin.H{"code": 200, "msg": "更新成功"})
}
