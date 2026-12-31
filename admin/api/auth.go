package api

import (
	"errors"
	"net/http"

	"sui-admin/pkg/e"
	"sui-admin/service"
	util "sui-admin/utils"

	"github.com/gin-gonic/gin"
)

type LoginRequest struct {
	Username    string `json:"username" binding:"required,min=3,max=50"`
	Password    string `json:"password" binding:"required,min=5,max=100"`
	CaptchaId   string `json:"captchaId" binding:"required,max=128"`
	CaptchaCode string `json:"captchaCode" binding:"required,max=10"`
}

// func GetAuth(c *gin.Context) {
// 	username := ""
// 	password := ""
// 	//取data 的值
// 	form := &auth{}
// 	if c.Bind(form) == nil {
// 		username = form.Username
// 		password = form.Password
// 	}
// 	//end 取值
// 	valid := validation.Validation{}
// 	a := auth{Username: username, Password: password}
// 	ok, _ := valid.Valid(&a)

// 	data := make(map[string]interface{})
// 	code := e.INVALID_PARAMS

// 	if ok {
// 		userid,name,avatar, err := service.CheckAuth(username, password)
// 		if err != nil {
// 			code = e.ERROR_AUTH
// 			// 统一提示，不区分"用户不存在"和"密码错误"（防枚举攻击）
//        		c.JSON(http.StatusUnauthorized, gin.H{
//        		    "code": e.ERROR_AUTH,
//        		    "msg":  "用户名或密码错误",
//        		    "data": nil,
//        		})
//        		return
// 		}

// 		// if isExist {
// 		// 	token, err := util.GenerateToken(username, password)
// 		// 	if err != nil {
// 		// 		code = e.ERROR_AUTH_TOKEN
// 		// 	} else {
// 		// 		data["token"] = token
// 		// 		data["id"] = userid
// 		// 		data["name"] = name
// 		// 		data["avatar"] = avatar
// 		// 		code = e.SUCCESS
// 		// 	}

// 		// } else {
// 		// 	code = e.ERROR_AUTH
// 		// }
// 	} else {
// 		for _, err := range valid.Errors {
// 			log.Println(err.Key, err.Message)
// 		}
// 	}

// 	c.JSON(http.StatusOK, gin.H{
// 		"code": code,
// 		"msg":  e.GetMsg(code),
// 		"data": data,
// 	})
// }

func GetAuth(c *gin.Context) {
	var req LoginRequest

	// binding:"required" 自动校验，失败直接返回 400
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": e.INVALID_PARAMS,
			"msg":  "用户名、密码或验证码格式不正确",
			"data": nil,
		})
		return
	}
	if !service.VerifyCaptcha(req.CaptchaId, req.CaptchaCode) {
		c.JSON(http.StatusBadRequest, gin.H{
			"code": e.ERROR_CAPTCHA_INVALID,
			"msg":  e.GetMsg(e.ERROR_CAPTCHA_INVALID),
			"data": nil,
		})
		return
	}
	userid, name, avatar, nickname, mustChangePassword, sessionVersion, err := service.CheckAuth(req.Username, req.Password)
	if err != nil {
		// 统一提示，不区分"用户不存在"和"密码错误"（防枚举攻击）
		// c.JSON(http.StatusUnauthorized, gin.H{
		// 	"code": e.ERROR_AUTH,
		// 	"msg":  "用户名或密码错误",
		// 	"data": nil,
		// })
		// return
		msg := err.Error() // 默认用 err 自身的描述
		if errors.Is(err, e.ErrUserNotFound) {
			// 保持模糊，防枚举攻击
			c.JSON(http.StatusUnauthorized, gin.H{"code": e.ERROR_AUTH, "msg": msg, "data": nil})
		} else if errors.Is(err, e.ErrUserDisabled) {
			c.JSON(http.StatusForbidden, gin.H{"code": e.ERROR_AUTH_DISABLED, "msg": msg, "data": nil})
		} else {
			c.JSON(http.StatusUnauthorized, gin.H{"code": e.ERROR_AUTH, "msg": "用户名或密码错误", "data": nil})
		}
		return
	}
	roles, _ := service.GetUserRoles(userid)
	//roleCodes := make([]string, 0, len(roles))
	// for _, role := range roles {
	// 	roleCodes = append(roleCodes, role.Code)
	// }
	// ✅ 只用 userid 生成 token，不含密码
	token, err := util.GenerateToken(name, userid, roles.Code, nickname, mustChangePassword, sessionVersion)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": e.ERROR_AUTH_TOKEN,
			"msg":  e.GetMsg(e.ERROR_AUTH_TOKEN),
			"data": nil,
		})
		return
	}

	// 查菜单 + 权限
	menus, permissions, err := service.GetUserMenusAndPermissions(userid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "msg": "获取权限失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code": e.SUCCESS,
		"msg":  e.GetMsg(e.SUCCESS),
		"data": gin.H{
			"token":                token,
			"id":                   userid,
			"name":                 name,
			"avatar":               avatar,
			"nickname":             nickname,
			"menus":                menus,
			"permissions":          permissions,
			"rolecode":             roles.Code,
			"must_change_password": mustChangePassword,
		},
	})
}

func GetCaptcha(c *gin.Context) {
	c.Header("Cache-Control", "no-store")
	c.Header("Pragma", "no-cache")
	id, b64Img, err := service.GenerateCaptcha()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"code": e.ERROR,
			"msg":  "验证码生成失败",
			"data": nil,
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"code": e.SUCCESS,
		"msg":  e.GetMsg(e.SUCCESS),
		"data": gin.H{
			"captchaId":  id,
			"captchaImg": b64Img,
		},
	})
}
