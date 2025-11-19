package api

import (
	"errors"
	"github.com/galyym/auth/internal/model"
	"net/http"

	"github.com/galyym/auth/internal/request"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

func (a *Api) Register(c *gin.Context) {
	var req request.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		var valid validator.ValidationErrors
		if errors.As(err, &valid) {
			out := make([]string, len(valid))
			for i, word := range valid {
				out[i] = request.ValidationErrorText(word)
			}
			c.JSON(http.StatusBadRequest, gin.H{"message": out})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	user := model.User{
		ID:       uuid.New().String(),
		Username: req.Username,
		Password: string(hash),
		Email:    req.Email,
		Phone:    req.Phone,
	}

	usr, err := a.db.GetUserByEmail(req.Email)
	if err == nil && usr != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "User with this email already exists", "status": false})
		return
	}

	if err := a.db.Register(&user); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": true, "message": "User registered successfully", "user": user})
}
