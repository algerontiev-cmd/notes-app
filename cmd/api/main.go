package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"notes-app/internal/config"
	"notes-app/internal/handler"
	"notes-app/internal/repository"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)
	e := echo.New()
	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load config", slog.Any("error", err))
	}
	e.Use(middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogStatus:  true,
		LogURI:     true,
		LogMethod:  true,
		LogLatency: true,
		LogValuesFunc: func(c echo.Context, v middleware.RequestLoggerValues) error {
			slog.Info("http request",
				slog.String("method", v.Method),
				slog.String("uri", v.URI),
				slog.Int("status", v.Status),
				slog.Duration("latency", v.Latency),
			)
			return nil
		},
	}))

	e.Use(middleware.Recover())
	connString := cfg.DatabaseUrl

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	storage, err := repository.NewPostgresNoteStorage(ctx, connString)
	if err != nil {
		slog.Error("База не доступна", slog.Any("error", err))
		os.Exit(1)
	}
	defer storage.Close()
	noteHandler := &handler.NoteHandler{Storage: storage}

	authHandler := &handler.AuthHandler{
		Storage:   storage,
		JWTSecret: cfg.JWTSecret,
	}
	authHandler.RegisterRoutes(e)

	noteHandler.RegisterRoutes(e, cfg.JWTSecret)

	go func() {
		if err := e.Start(cfg.ServerPort); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("shut down the server:", slog.Any("error", err))
			os.Exit(1)
		}
	}()
	<-ctx.Done()
	slog.Info("получен сигнал о остановке, плавно выключаем сервер")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := e.Shutdown(shutdownCtx); err != nil {
		slog.Error("failed to shutdown server:", slog.Any("error", err))
		os.Exit(1)
	}
	slog.Info("Cервер успешно остановлен")
}
