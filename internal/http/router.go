package httpserver

import (
	"time"

	"go_auth_pg/internal/app"
	"go_auth_pg/internal/auth"
	httpmw "go_auth_pg/internal/http/middleware"
	"go_auth_pg/internal/user"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func NewRouter(a *app.App) *gin.Engine {
	r := gin.New()

	r.Use(httpmw.Metrics(), gin.Recovery())

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
		})
	})

	r.GET("/metrics", gin.WrapH(promhttp.Handler()))

	api := r.Group("/api/v1")

	loginLimiter := httpmw.RateLimit(httpmw.RateLimiterConfig{
		Redis:     a.Redis,
		Requests:  5,
		Window:    1 * time.Minute,
		KeyPrefix: "rl",
	})

	auth.RegisterRoutes(api, a, loginLimiter)

	userRepo := user.NewRepo(a.Postgres)

	authMiddleware := httpmw.AuthRequired(a.Config.JWTSecret, userRepo)
	requireAdmin := httpmw.RequireAdmin()

	user.RegisterRoutes(api, a, authMiddleware, requireAdmin)

	return r
}
