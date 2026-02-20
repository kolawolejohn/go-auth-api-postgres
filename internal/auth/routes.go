package auth

import (
	"go_auth_pg/internal/app"
	"go_auth_pg/internal/user"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(api *gin.RouterGroup, a *app.App, loginMiddleware gin.HandlerFunc) {
	userRepo := user.NewRepo(a.Postgres)
	service := NewService(userRepo, a.Config.JWTSecret)
	handler := NewHandler(service)

	routes := api.Group("/auth")
	routes.POST("/register", handler.Register)
	routes.POST("/login", loginMiddleware, handler.Login)
}
