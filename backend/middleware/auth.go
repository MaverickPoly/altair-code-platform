package middleware

import (
	"github.com/MaverickPoly/altair-code/utils"
	"github.com/gin-gonic/gin"
	"net/http"
)

func JWTAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Unprotected routes
		whitelist := map[string]bool{
			"/api/auth/login":    true,
			"/api/auth/register": true,
		}
		if whitelist[c.Request.URL.Path] {
			c.Next()
			return
		}

		tokenString, err := c.Cookie("accessToken")
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}

		_, claims, err := utils.ValidateJWT(tokenString)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			return
		}

		userID := uint(claims["user_id"].(float64))
		c.Set("user_id", userID)
		c.Next()
	}
}
