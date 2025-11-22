package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (a *Api) GetUsers(c *gin.Context) {
	users, err := a.db.GetUsers()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": false, "message": "Failed to retrieve users", "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": true, "message": "Success", "users": users})
}
