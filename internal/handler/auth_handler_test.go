package handler

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"notes-app/internal/domain"
	"testing"

	"github.com/labstack/echo/v4"
)

type mockUserRepository struct {
	createUserFunc     func(ctx context.Context, email, passwordHash string) (domain.User, error)
	getUserByEmailFunc func(ctx context.Context, email string) (domain.User, error)
}

func (m *mockUserRepository) CreateUser(ctx context.Context, email, passwordHash string) (domain.User, error) {
	if m.createUserFunc != nil {
		return m.createUserFunc(ctx, email, passwordHash)
	}
	return domain.User{}, nil
}

func (m *mockUserRepository) GetUserByEmail(ctx context.Context, email string) (domain.User, error) {
	if m.getUserByEmailFunc != nil {
		return m.getUserByEmailFunc(ctx, email)
	}
	return domain.User{}, nil
}

func TestRegisterSuccess(t *testing.T) {
	e := echo.New()
	mockRepo := &mockUserRepository{
		createUserFunc: func(ctx context.Context, email string, passwordHash string) (domain.User, error) {
			return domain.User{
				Id:    1,
				Email: "test@email.test",
			}, nil
		},
	}
	h := AuthHandler{
		Storage:   mockRepo,
		JWTSecret: "test-secret",
	}
	body := bytes.NewBufferString(`{"email":"test@mail.ru","password":"password123"}`)
	req := httptest.NewRequest(http.MethodPost, "/register", body)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	if err := h.Register(c); err != nil {
		t.Fatalf("не ожидали ошибку, но получили: %v", err)
	}
	if rec.Code != http.StatusCreated {
		t.Errorf("ожидали статус %d, а получили %d", http.StatusCreated, rec.Code)
	}
}

func TestJWTmiddlware_NoHeader(t *testing.T) {
	e := echo.New()
	e.GET("/protected", func(c echo.Context) error {
		return c.String(http.StatusOK, "secret_data")
	}, JWTAuthMiddleware("test-secret"))
	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("ожидали статус %d, а получили %d", http.StatusUnauthorized, rec.Code)
	}
}
