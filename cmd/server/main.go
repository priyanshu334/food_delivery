package main

import (
	"context"

	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/priyanshu334/zomatoclone/internal/auth"
	"github.com/priyanshu334/zomatoclone/internal/config"
	"github.com/priyanshu334/zomatoclone/internal/db"

	"github.com/priyanshu334/zomatoclone/internal/logger"
)

func main() {
	logger.Init()
	defer logger.Log.Sync()
	cfg := config.LoadConfig()

	db.Connect(cfg)
	db.DB.AutoMigrate(&auth.User{})
	app := fiber.New()

	repo := auth.NewRepository(db.DB)
	service := auth.NewService(repo, cfg.JWTSecret)
	handler := auth.NewHandler(service)
	auth.RegisterRoutes(app, handler)

	app.Get("/health", func(c fiber.Ctx) error {
		return c.JSON(fiber.Map{
			"status": "ok",
		},
		)
	})

	go func() {
		if err := app.Listen(":" + cfg.AppPort); err != nil {
			logger.Log.Error("server failed to start")
		}

	}()
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Log.Info("shutting down server")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := app.ShutdownWithContext(ctx); err != nil {
		logger.Log.Fatal("server forced to shutdown")
	}
	logger.Log.Info("server exiting")

}
