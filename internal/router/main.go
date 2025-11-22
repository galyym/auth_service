package router

import (
	"github.com/galyym/auth/internal/api"
	"github.com/gin-gonic/gin"
)

type Router struct {
	api        *api.Api
	middleware *Middleware
}

func NewRouter(api *api.Api, middleware *Middleware) *gin.Engine {
	router := gin.New()
	router.Use(gin.Logger())
	router.Use(gin.Recovery())
	r := &Router{
		api:        api,
		middleware: middleware,
	}

	router.POST("/login", api.Login)
	router.POST("/register", api.Register)
	router.GET("/users", r.middleware.AuthMiddleware(), r.middleware.RoleMiddleware(), api.GetUsers)

	router.GET("/roles", r.middleware.AdminMiddleware(), api.Roles)

	return router
}
