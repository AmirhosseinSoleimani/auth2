package router

import (
	"user-svc/internal/config"
	"user-svc/internal/handler"
	"user-svc/internal/http/middleware"
	"user-svc/internal/repository"

	"github.com/gin-gonic/gin"
)

func SetupRouter(
	r *gin.Engine,
	userH *handler.UserHandler,
	authH *handler.AuthHandler,
	cfg config.Config,
	revokedRepo repository.RevokedTokenRepository,
) {
	r.GET("/healthz", func(c *gin.Context) { c.String(200, "ok") })
	r.GET("/readyz", func(c *gin.Context) { c.String(200, "ready") })
	api := r.Group("/api")
	v1 := api.Group("/v1")

	v1.POST("/auth/register", authH.Register)
	v1.POST("/auth/login", authH.Login)
	v1.POST("/auth/refresh", authH.Refresh)

	authGroup := v1.Group("")
	authGroup.Use(middleware.Authz(cfg, revokedRepo))
	{
		authGroup.POST("/auth/logout", authH.Logout)
		authGroup.GET("/profile", userH.Profile)
		authGroup.PUT("/updateProfile", userH.UpdateProfile)
		authGroup.DELETE("/deleteProfile", userH.DeleteProfile)
	}

	adminUsers := v1.Group("")
	adminUsers.Use(middleware.Authz(cfg, revokedRepo), middleware.AdminOnly())
	{
		adminUsers.POST("/auth/admin/users", authH.AdminCreateUser)
		adminUsers.POST("/users", userH.Create)
		adminUsers.GET("/users/:id", userH.Get)
		adminUsers.GET("/users", userH.List)
		adminUsers.PUT("/users/:id", userH.Update)
		adminUsers.DELETE("/users/:id", userH.Delete)
	}
}
