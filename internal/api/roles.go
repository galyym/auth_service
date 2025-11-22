package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (a *Api) Roles(c *gin.Context) {
	roles, err := a.db.GetRoles()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": false, "message": "Failed to retrieve roles"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": true, "message": "Success", "roles": roles})
}
