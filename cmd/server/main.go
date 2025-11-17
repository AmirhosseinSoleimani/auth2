package main

import (
	"context"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"
	"user-svc/internal/config"
	"user-svc/internal/db"
	"user-svc/internal/domain"
	"user-svc/internal/handler"
	"user-svc/internal/http/middleware"
	"user-svc/internal/repository"
	"user-svc/internal/router"
	"user-svc/internal/service"
	"user-svc/internal/telemetry"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	tel, cleanup, err := telemetry.Init()
	if err != nil {
		log.Fatalf("telemetry: %v", err)
	}
	defer cleanup()

	gl := db.NewSlogGormLogger(tel.Logger)
	gdb, err := db.OpenGormPostgres(cfg.DB.DSN, gl)
	if err != nil {
		tel.Logger.Error("db_open_error", "err", err)
		return
	}
	if err := gdb.AutoMigrate(
		&domain.User{},
		&domain.ApiErrorLog{},
		&domain.RevokedToken{},
		&domain.RefreshToken{},
	); err != nil {
		tel.Logger.Error("db_automigrate_error", "err", err)
		log.Fatalf("db_automigrate_error: %v", err)
	}
	userRepo := repository.NewUserRepository(gdb)
	revokedRepo := repository.NewRevokedTokenRepository(gdb)
	refreshRepo := repository.NewRefreshTokenRepository(gdb)
	apiErrorRepo := repository.NewApiErrorLogRepository(gdb)

	userservice := service.NewUserService(userRepo)
	autServicee := service.NewAuthService(userRepo, revokedRepo, refreshRepo, cfg)

	userHandler := handler.NewUserHandler(userservice)
	authHandler := handler.NewAuthHandler(autServicee)

	r := gin.New()
	r.Use(
		middleware.RequestID(),
		middleware.Recover(tel.Logger, apiErrorRepo),
		middleware.Logger(tel.Logger),
	)

	router.SetupRouter(r, userHandler, authHandler, cfg, revokedRepo)
	srv := &http.Server{
		Addr:              cfg.HTTP.Addr,
		Handler:           r,
		ReadTimeout:       cfg.HTTP.WriteTimeout(),
		WriteTimeout:      cfg.HTTP.WriteTimeout(),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       cfg.HTTP.IdleTimeout(),
	}
	go func() {
		tel.Logger.Info("user_server_started", "addr", cfg.HTTP.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			tel.Logger.Error("user_server_start_error", "err", err)
		}
	}()
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		tel.Logger.Error("user_server_shutdown_error", "err", err)
	}
	tel.Logger.Info("user_server_stopped")
}
