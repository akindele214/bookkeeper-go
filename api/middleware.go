package api

import (
	"fmt"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	// "go_book_api/auth"
)

// Secret key for signing JWT
var jwtSecret = []byte(os.Getenv("SECRET_KEY"))

func JWTAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString := c.GetHeader("Authorization")
		if tokenString == "" {
			ResponseJSON(c, http.StatusUnauthorized, "Authorization token required", nil)
			c.Abort()
			return
		}

		// Parse token
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return jwtSecret, nil
		})

		if err != nil || !token.Valid {
			ResponseJSON(c, http.StatusUnauthorized, "Invalid token", nil)
			c.Abort()
			return
		}

		// Extract claims
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			ResponseJSON(c, http.StatusUnauthorized, "Invalid claims", nil)
			c.Abort()
			return
		}

		// Get user ID from claims (assuming you put it in at login)
		userIDFloat, ok := claims["user_id"].(float64)
		if !ok {
			ResponseJSON(c, http.StatusUnauthorized, "Invalid token payload", nil)
			c.Abort()
			return
		}
		userID := uint(userIDFloat)

		// Fetch user from DB (optional: if claims have enough info you can skip DB lookup)
		var user User
		if err := DB.First(&user, userID).Error; err != nil {
			ResponseJSON(c, http.StatusUnauthorized, "User not found", nil)
			c.Abort()
			return
		}

		// Attach user to context (like Django's request.user)
		c.Set("user", &user)
		// Continue
		c.Next()
	}
}
