package handler

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"notes-app/internal/domain"
	"notes-app/internal/repository"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5"
	"github.com/labstack/echo/v4"
	"golang.org/x/crypto/bcrypt"
)

type UserRepository interface {
	CreateUser(ctx context.Context, email, passwordHash string) (domain.User, error)
	GetUserByEmail(ctx context.Context, email string) (domain.User, error)
}

type AuthRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type AuthHandler struct {
	Storage   UserRepository
	JWTSecret string
}

func (h *AuthHandler) RegisterRoutes(e *echo.Echo) {
	e.POST("/register", h.Register)
	e.POST("/login", h.Login)
}

func (h *AuthHandler) Register(c echo.Context) error {
	var req AuthRequest
	if err := c.Bind(&req); err != nil || req.Email == "" || len(req.Password) < 6 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "укажите email и пароль не менее 6 символов"})
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return c.JSON(echo.ErrInternalServerError.Code, map[string]string{"error": "ошибка при генерации пароля"})
	}
	user, err := h.Storage.CreateUser(c.Request().Context(), req.Email, string(hash))
	if err != nil {
		if errors.Is(err, repository.ErrUserAlreadyExists) {
			return c.JSON(http.StatusConflict, map[string]string{"error": "пользователь с таким email уже существует"})
		}
		slog.Error("failed to register user", slog.Any("error", err))
		return echo.ErrInternalServerError
	}
	return c.JSON(http.StatusCreated, user)
}

func (h *AuthHandler) Login(c echo.Context) error {
	var req AuthRequest
	if err := c.Bind(&req); err != nil {
		return echo.ErrBadRequest
	}
	user, err := h.Storage.GetUserByEmail(c.Request().Context(), req.Email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return c.JSON(http.StatusUnauthorized, map[string]string{"error": "неверный email или пароль"})
		}
		slog.Error("failed to get user by email", slog.Int("user_id", user.Id), slog.Any("error", err))
		return echo.ErrInternalServerError
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "неверный email или пароль"})
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.Id,
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
	})
	tokenString, err := token.SignedString([]byte(h.JWTSecret))
	if err != nil {
		slog.Error("failed to auth user", slog.Int("user_id", user.Id), slog.Any("error", err))
		return echo.ErrInternalServerError
	}
	return c.JSON(http.StatusOK, map[string]string{"token": tokenString})
}
