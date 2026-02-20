package httpserver

import (
	"go_auth_pg/internal/app"
	"go_auth_pg/internal/auth"
	httpmw "go_auth_pg/internal/http/middleware"
	"go_auth_pg/internal/user"

	"github.com/gin-gonic/gin"
)

func NewRouter(a *app.App) *gin.Engine {
	r := gin.New()

	r.Use(gin.Recovery())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
		})
	})

	api := r.Group("/api/v1")

	auth.RegisterRoutes(api, a)

	userRepo := user.NewRepo(a.Postgres)

	authMiddleware := httpmw.AuthRequired(a.Config.JWTSecret, userRepo)
	requireAdmin := httpmw.RequireAdmin()

	user.RegisterRoutes(api, a, authMiddleware, requireAdmin)

	return r
}
