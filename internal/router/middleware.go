package router

import (
	"fmt"
	"github.com/galyym/auth/internal/db"
	"github.com/galyym/auth/internal/model"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt"
)

type Middleware struct {
	db *db.DB
}

func NewMiddleware(db *db.DB) *Middleware {
	return &Middleware{db: db}
}

func (m *Middleware) AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString := c.GetHeader("Authorization")
		if tokenString == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"status": false, "message": "Missing token"})
			c.Abort()
			return
		}
		_, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
			return []byte(os.Getenv("TOKEN_SECRET")), nil
		})
		fmt.Println("Token:", tokenString, err)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"status": false, "message": "Inviled token"})
			c.Abort()
			return
		}
		c.Next()
	}
}

func (m *Middleware) RoleMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString := c.GetHeader("Authorization")
		if tokenString == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"status": false, "message": "Missing token"})
			c.Abort()
			return
		}
		token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
			return []byte(os.Getenv("TOKEN_SECRET")), nil
		})
		fmt.Println("Token:", token)
		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"status": false, "message": "Invalid token"})
			c.Abort()
			return
		}

		if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
			roles, err := m.db.GetUserRole(claims["user_id"].(string))
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"status": false, "message": "Failed to retrieve user roles"})
				c.Abort()
				return
			}
			if model.HasRole(roles, claims["role"].(string)) {
				c.JSON(http.StatusForbidden, gin.H{"status": false, "message": "Forbidden"})
				c.Abort()
				return
			}
			c.Next()
		} else {
			c.JSON(http.StatusUnauthorized, gin.H{"status": false, "message": "Invalid token claims"})
			c.Abort()
			return
		}
	}
}
