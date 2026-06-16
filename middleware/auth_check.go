package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"oj.com/helper"
)

// check Authorization header if it conatins admin info
func AuthCheck() gin.HandlerFunc {
	return func(c *gin.Context) {
		auth := c.GetHeader("Authorization")
		userClaim, err := helper.AnalyseToken(auth)
		if err != nil {
			c.Abort()
			c.JSON(http.StatusOK, gin.H{"code": http.StatusUnauthorized, "msg": "cannot authenticate without token"})
			return
		}
		if userClaim == nil || userClaim.Isadmin != 1 {
			c.Abort()
			c.JSON(http.StatusOK, gin.H{"code": http.StatusUnauthorized, "msg": "cannot authenticate without admin"})
			return
		}
		c.Next()
	}
}
