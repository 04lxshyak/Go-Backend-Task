package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/example/user-dob-api/config"
	db "github.com/example/user-dob-api/db/sqlc"
	"github.com/example/user-dob-api/internal/handler"
	"github.com/example/user-dob-api/internal/logger"
	"github.com/example/user-dob-api/internal/middleware"
	"github.com/example/user-dob-api/internal/repository"
	"github.com/example/user-dob-api/internal/routes"
	"github.com/example/user-dob-api/internal/service"
	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

func main() {
	cfg := config.Load()

	log, err := logger.New(cfg.IsDevelopment())
	if err != nil {
		panic(err)
	}
	defer func() {
		_ = log.Sync()
	}()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal("failed to create database pool", zap.Error(err))
	}
	defer pool.Close()

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		log.Fatal("failed to connect to database", zap.Error(err))
	}

	queries := db.New(pool)
	userRepo := repository.NewUserRepository(queries)
	userService := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userService, log)

	app := fiber.New(fiber.Config{
		AppName:      "user-dob-api",
		ErrorHandler: errorHandler(log),
	})
	app.Use(middleware.RequestID())
	app.Use(middleware.RequestLogger(log))
	routes.Register(app, userHandler)

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := app.ShutdownWithContext(shutdownCtx); err != nil {
			log.Error("failed to shut down server", zap.Error(err))
		}
	}()

	addr := fmt.Sprintf(":%s", cfg.HTTPPort)
	log.Info("server listening", zap.String("addr", addr))
	if err := app.Listen(addr); err != nil {
		log.Fatal("server stopped", zap.Error(err))
	}
}

func errorHandler(log *zap.Logger) fiber.ErrorHandler {
	return func(c *fiber.Ctx, err error) error {
		code := fiber.StatusInternalServerError
		message := "internal server error"

		if fiberErr, ok := err.(*fiber.Error); ok {
			code = fiberErr.Code
			message = fiberErr.Message
		} else {
			log.Error("unhandled application error", zap.Error(err))
		}

		return c.Status(code).JSON(fiber.Map{"error": message})
	}
}
