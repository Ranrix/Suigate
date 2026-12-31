package util

import (
	"github.com/gin-gonic/gin"
)

func GetUserID(c *gin.Context) int {
	claims, exists := c.Get("claims")
	if !exists {
		return 0
	}
	customClaims := claims.(*Claims)
	return customClaims.Id
}

func GetUserName(c *gin.Context) string {
	claims, exists := c.Get("claims")
	if !exists {
		return ""
	}
	customClaims := claims.(*Claims)
	return customClaims.Username
}

func GetUserRols(c *gin.Context) string {
	claims, exists := c.Get("claims")
	if !exists {
		return ""
	}
	customClaims := claims.(*Claims)
	return customClaims.RoleCodes
}

func GetUserNickName(c *gin.Context) string {
	claims, exists := c.Get("claims")
	if !exists {
		return ""
	}
	customClaims := claims.(*Claims)
	return customClaims.Nickname
}
