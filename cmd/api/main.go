package main

import (
	"context"
	"errors"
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
	"github.com/labstack/gommon/log"
)

func main() {
	e := echo.New()
	cfg, err := config.Load()
	if err != nil {
		e.Logger.Fatal(err)
	}
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Logger.SetLevel(log.INFO)
	connString := cfg.DatabaseUrl

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	storage, err := repository.NewPostgresNoteStorage(ctx, connString)
	if err != nil {
		e.Logger.Fatal(err)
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
			e.Logger.Fatal("shut down the server:", err)
		}
	}()
	<-ctx.Done()
	e.Logger.Info("получен сигнал о остановке, плавно выключаем сервер")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := e.Shutdown(shutdownCtx); err != nil {
		e.Logger.Fatal(err)
	}
	e.Logger.Info("Cервер успешно остановлен")
}
