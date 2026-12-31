package middleware

import (
	"net/http"
	"strings"
	"sui-admin/pkg/e"
	"sui-admin/pkg/password"
	"sui-admin/service"
	util "sui-admin/utils"
	"time"

	"github.com/gin-gonic/gin"
)

func JWT() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		token = strings.TrimPrefix(token, "Bearer ")

		if token == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code": e.INVALID_PARAMS,
				"msg":  e.GetMsg(e.INVALID_PARAMS),
			})
			c.Abort()
			return
		}

		claims, err := util.ParseToken(token)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code": e.ERROR_AUTH_CHECK_TOKEN_FAIL,
				"msg":  e.GetMsg(e.ERROR_AUTH_CHECK_TOKEN_FAIL),
			})
			c.Abort()
			return
		}

		if time.Now().Unix() > claims.ExpiresAt {
			c.JSON(http.StatusUnauthorized, gin.H{
				"code": e.ERROR_AUTH_CHECK_TOKEN_TIMEOUT,
				"msg":  e.GetMsg(e.ERROR_AUTH_CHECK_TOKEN_TIMEOUT),
			})
			c.Abort()
			return
		}
		user, err := service.GetUserByID(claims.Id)
		if err != nil || claims.SessionVersion == "" || password.SessionVersion(user.Password) != claims.SessionVersion {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"code": e.ERROR_AUTH_CHECK_TOKEN_FAIL,
				"msg":  e.GetMsg(e.ERROR_AUTH_CHECK_TOKEN_FAIL),
			})
			return
		}
		if claims.MustChangePassword && c.Request.URL.Path != "/api/auth/change-password" {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"code": e.ERROR_PASSWORD_CHANGE_REQUIRED,
				"msg":  e.GetMsg(e.ERROR_PASSWORD_CHANGE_REQUIRED),
			})
			return
		}

		//  Set
		c.Set("claims", claims)

		c.Next()
	}
}

// RequirePermission enforces a menu permission on the API itself. The frontend
// permission directives remain a usability feature, not an authorization boundary.
func RequirePermission(permission string) gin.HandlerFunc {
	return RequireAnyPermission(permission)
}

func RequireAnyPermission(permissions ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		claims, ok := c.Get("claims")
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"code": e.ERROR_AUTH_CHECK_TOKEN_FAIL, "msg": "未登录"})
			return
		}
		userClaims, ok := claims.(*util.Claims)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"code": e.ERROR_AUTH_CHECK_TOKEN_FAIL, "msg": "登录状态无效"})
			return
		}
		allowed, err := service.UserHasAnyPermission(userClaims.Id, permissions)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"code": http.StatusInternalServerError, "msg": "权限校验失败"})
			return
		}
		if !allowed {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"code": http.StatusForbidden, "msg": "没有操作权限"})
			return
		}
		c.Next()
	}
}
