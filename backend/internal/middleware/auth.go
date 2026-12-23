package middleware

import (
	"net/http"
	"strings"
	"video_feed_system/pkg/jwt"

	"github.com/gin-gonic/gin"
)

const AccountIDKey = "account_id"

// 参数是秘钥，返回值是路由函数
func Auth(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. 从请求头取 Authorization: Bearer <token>
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			//不仅要返回错误响应，还要阻止后续的 Handler 继续执行。
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "缺少认证信息"})
			return
		}
		//将authHeader字符串按照空格分成两部分，理想情况下，第一段是"bearer"第二段是token
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" || parts[1] == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "认证格式错误，应为 Bearer <token>"})
			return
		}

		//主要步骤
		// 2. 解析并校验 Token
		claims, err := jwt.ParseToken(parts[1], secret)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "token 无效或已过期"})
			return
		}

		// 3. 把解析出来的用户 ID 放进 c 的临时 map里，供后面的 Handler 取用
		c.Set(AccountIDKey, claims.AccountID)
		c.Next()
	}
}
