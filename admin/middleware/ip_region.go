package middleware

import (
	"net/http"
	"strings"

	"sui-admin/pkg/logger"

	"github.com/gin-gonic/gin"
	"github.com/lionsoul2014/ip2region/binding/golang/xdb"
	"go.uber.org/zap"
)

var searcher *xdb.Searcher

func InitIPSearcher(dbPath string) error {
	cBuff, err := xdb.LoadContentFromFile(dbPath)
	if err != nil {
		return err
	}
	// 从文件头读取 version
	header, err := xdb.LoadHeaderFromBuff(cBuff)
	if err != nil {
		return err
	}
	version, err := xdb.VersionFromHeader(header)
	if err != nil {
		return err
	}
	searcher, err = xdb.NewWithBuffer(version, cBuff)
	return err
}

func isPrivateIP(ip string) bool {
	privateRanges := []string{
		"127.", "::1", "10.", "192.168.",
		"172.16.", "172.17.", "172.18.", "172.19.",
		"172.20.", "172.21.", "172.22.", "172.23.",
		"172.24.", "172.25.", "172.26.", "172.27.",
		"172.28.", "172.29.", "172.30.", "172.31.",
	}
	for _, prefix := range privateRanges {
		if strings.HasPrefix(ip, prefix) {
			return true
		}
	}
	return false
}

func IPRegionLimit() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()

		if isPrivateIP(ip) {
			c.Next()
			return
		}

		region, err := searcher.Search(ip)
		if err != nil {
			logger.Warn("IP查询失败", zap.String("ip", ip), zap.Error(err))
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"code": 403, "msg": "访问受限"})
			return
		}

		parts := strings.Split(region, "|")
		if len(parts) < 2 || parts[0] != "中国" {
			logger.Warn("非中国IP拒绝", zap.String("ip", ip), zap.String("region", region))
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"code": 403, "msg": "访问受限"})
			return
		}

		excludedRegions := map[string]bool{
			"香港特别行政区": true,
			"澳门特别行政区": true,
			"台湾省":     true,
		}
		if excludedRegions[parts[1]] {
			logger.Warn("港澳台IP拒绝", zap.String("ip", ip), zap.String("region", region))
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"code": 403, "msg": "访问受限"})
			return
		}

		c.Next()
	}
}
