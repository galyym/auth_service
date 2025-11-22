package router

import (
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/galyym/auth/internal/db"
	"github.com/galyym/auth/internal/model"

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
			c.JSON(http.StatusUnauthorized, gin.H{"status": false, "message": "Missing token auth"})
			c.Abort()
			return
		}
		tokenString = strings.TrimPrefix(tokenString, "Bearer ")
		tokenString = strings.TrimPrefix(tokenString, "bearer ")
		token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
			return []byte(os.Getenv("TOKEN_SECRET")), nil
		})
		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"status": false, "message": "Invalid token auth", "error": err.Error()})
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
			c.JSON(http.StatusUnauthorized, gin.H{"status": false, "message": "Missing token role"})
			c.Abort()
			return
		}
		tokenString = strings.TrimPrefix(tokenString, "Bearer ")
		tokenString = strings.TrimPrefix(tokenString, "bearer ")
		token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
			return []byte(os.Getenv("TOKEN_SECRET")), nil
		})
		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"status": false, "message": "Invalid token role", "error": err.Error()})
			c.Abort()
			return
		}

		if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
			roles, err := m.db.GetUserRole(claims["user_id"].(string))
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"status": false, "message": "Failed to retrieve user roles", "error": err.Error()})
				c.Abort()
				return
			}
			if !model.HasRole(roles, claims["role"].(string)) {
				c.JSON(http.StatusForbidden, gin.H{"status": false, "message": "Forbidden", "error": err.Error()})
				c.Abort()
				return
			}
			c.Next()
		} else {
			c.JSON(http.StatusUnauthorized, gin.H{"status": false, "message": "Invalid token claims role"})
			c.Abort()
			return
		}
	}
}

func (m *Middleware) AdminMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString := c.GetHeader("Authorization")
		if tokenString == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"status": false, "message": "Missing token admin"})
			c.Abort()
			return
		}
		tokenString = strings.TrimPrefix(tokenString, "Bearer ")
		tokenString = strings.TrimPrefix(tokenString, "bearer ")
		token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
			return []byte(os.Getenv("TOKEN_SECRET")), nil
		})
		if err != nil || !token.Valid {
			c.JSON(http.StatusUnauthorized, gin.H{"status": false, "message": "Invalid token admin", "error": err.Error()})
			c.Abort()
			return
		}

		if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
			roles, err := m.db.GetUserRole(claims["user_id"].(string))
			fmt.Println("Roles:", roles)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"status": false, "message": "Failed to retrieve user roles admin", "error": err.Error()})
				c.Abort()
				return
			}
			if !model.HasRole(roles, "admin") {
				c.JSON(http.StatusForbidden, gin.H{"status": false, "message": "Forbidden"})
				c.Abort()
				return
			}
			c.Next()
		} else {
			c.JSON(http.StatusUnauthorized, gin.H{"status": false, "message": "Invalid token claims admin"})
			c.Abort()
			return
		}
	}
}
