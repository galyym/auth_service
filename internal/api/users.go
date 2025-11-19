package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (a *Api) Users(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": true, "message": "Success"})
}
