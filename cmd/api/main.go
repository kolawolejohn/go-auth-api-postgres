package main

import (
	"context"
	"go_auth_pg/internal/app"
	httpserver "go_auth_pg/internal/http"
	"net/http"
	"time"

	"go.uber.org/zap"
)

func main() {
	logger, err := zap.NewProduction()
	if err != nil {
		panic(err)
	}

	defer logger.Sync()

	ctx := context.Background()

	a, err := app.New(ctx)
	if err != nil {
		logger.Fatal("startup failed", zap.Error(err))
	}

	a.Logger = logger

	defer func() {
		if err := a.Close(ctx); err != nil {
			logger.Error("shutdown warning", zap.Error(err))
		}
	}()

	router := httpserver.NewRouter(a)

	srv := &http.Server{
		Addr:              ":" + a.Config.ServerPort,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	logger.Info("server starting", zap.String("addr", srv.Addr))

	if err := srv.ListenAndServe(); err != nil {
		if err == http.ErrServerClosed {
			logger.Info("server closed")
			return
		}
		logger.Fatal("server error", zap.Error(err))
	}
}

