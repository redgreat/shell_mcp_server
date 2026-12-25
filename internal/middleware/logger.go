package middleware

import (
	"fmt"
	"log"
	"regexp"
	"time"

	"github.com/gin-gonic/gin"
)

var sensitiveQueryRe = regexp.MustCompile(`(?i)(access_key|key|token|password|secret)=([^&]+)`)

// Logger HTTP 请求日志中间件，自动脱敏 URL 查询参数中的密钥和密码。
func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		rawPath := c.Request.URL.RequestURI()
		c.Next()

		duration := time.Since(start)
		safePath := sensitiveQueryRe.ReplaceAllString(rawPath, "$1=***")
		log.Printf("[HTTP] %s %s status=%d dur=%s ip=%s",
			c.Request.Method,
			safePath,
			c.Writer.Status(),
			fmt.Sprintf("%dms", duration.Milliseconds()),
			c.ClientIP(),
		)
	}
}
