package api

import (
	"net/http"

	"github.com/galyym/auth/internal/jwt"
	"github.com/galyym/auth/internal/model"
	"github.com/galyym/auth/internal/request"
	"github.com/gin-gonic/gin"
)

func (a *Api) Login(c *gin.Context) {
	var loginRequest request.LoginRequest

	if err := c.ShouldBindJSON(&loginRequest); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": false, "message": err.Error()})
		return
	}

	user, err := a.db.Login(&loginRequest)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": false, "message": "User not found", "error": err.Error()})
		return
	}

	roles, err := a.db.GetUserRole(user.ID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": false, "message": "Failed to retrieve user roles", "error": err.Error()})
		return
	}
	if model.HasRole(roles, loginRequest.Role) {
		token, err := jwt.GenerateJwt(user.Email, user.ID, loginRequest.Role)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"status": false, "message": "Failed to generate token", "error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": true, "message": "Success", "user": user, "token": token})
	} else {
		c.JSON(http.StatusForbidden, gin.H{"status": false, "message": "You do not have permission to access this resource"})
		return
	}
}
