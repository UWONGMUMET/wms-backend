package handler

import (
	"net/http"
	"wms-backend/internal/entity"
	"wms-backend/internal/middleware"

	"github.com/gin-gonic/gin"
)

type Router struct {
	engine *gin.Engine
	userHandler *UserHandler
	authMiddleware *middleware.AuthMiddleware
}

func NewRouter(engine *gin.Engine, userHandler *UserHandler, authMiddleware *middleware.AuthMiddleware) *Router {
	return &Router{
		engine: engine,
		userHandler: userHandler,
		authMiddleware: authMiddleware,
	}
}

func (r *Router) Setup() {
	r.engine.Use(middleware.Logger())
	r.engine.Use(middleware.Recovery())
	r.engine.Use(middleware.CORS())

	r.engine.GET("/health", func(c *gin.Context) {
        c.JSON(http.StatusOK, gin.H{
            "status":  "ok",
            "service": "wms-backend",
        })
    })

	v1 := r.engine.Group("/api/v1")

	auth := v1.Group("/auth")
	{
		auth.POST("/register", r.userHandler.Register)
		auth.POST("/login", r.userHandler.Login)
		auth.POST("/refresh-token", r.userHandler.RefreshToken)
	}

	protected := v1.Group("")
	protected.Use(r.authMiddleware.Authenticate())
	{
		users := protected.Group("/users")
		{
			users.GET("/me", r.userHandler.GetProfile)
		}

		admin := protected.Group("/admin")
		admin.Use(r.authMiddleware.RequireRoles(entity.RoleAdmin))
		{
			admin.GET("/users", r.userHandler.ListUsers)
		}

		manager := protected.Group("/manager")
		manager.Use(r.authMiddleware.RequireRoles(entity.RoleManager))
		{
			_ = manager
		}
	}
}

