package user

import (
	"go_auth_pg/internal/app"
	"go_auth_pg/internal/audit"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(api *gin.RouterGroup, a *app.App, authMiddleware gin.HandlerFunc, requireAdmin gin.HandlerFunc) {
	repo := NewRepo(a.Postgres)
	service := NewService(repo)
	auditRepo := audit.NewRepo(a.Postgres)
	handler := NewHandler(service, auditRepo)

	users := api.Group("/users")
	users.Use(authMiddleware)
	users.GET("/me", handler.Me)
	users.PATCH("/me", handler.UpdateMe)

	admin := api.Group("/admin")
	admin.Use(authMiddleware, requireAdmin)
	admin.GET("/users", handler.ListUsers)
	admin.PATCH("/users/:id", handler.UpdateUser)
	admin.DELETE("/users/:id", handler.DeleteUser)
}
