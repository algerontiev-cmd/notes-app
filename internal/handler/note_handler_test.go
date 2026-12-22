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

type mockNoteRepository struct {
	addFunc func(ctx context.Context, userID int, title, text string) (domain.Note, error)
}

func (m *mockNoteRepository) Add(ctx context.Context, userID int, title, text string) (domain.Note, error) {
	if m.addFunc != nil {
		return m.addFunc(ctx, userID, title, text)
	}
	return domain.Note{}, nil
}

func (m *mockNoteRepository) GetById(ctx context.Context, id, userID int) (domain.Note, error) {
	return domain.Note{}, nil
}

func (m *mockNoteRepository) GetAll(ctx context.Context, userID int) ([]domain.Note, error) {
	return nil, nil
}

func (m *mockNoteRepository) Delete(ctx context.Context, id, userID int) error {
	return nil
}

func (m *mockNoteRepository) Update(ctx context.Context, id, userID int, title, text string) (domain.Note, error) {
	return domain.Note{}, nil
}

func TestCreateNote_Success(t *testing.T) {
	e := echo.New()
	mockRepo := &mockNoteRepository{
		addFunc: func(ctx context.Context, userID int, title, text string) (domain.Note, error) {
			return domain.Note{
				Id:     1,
				UserId: userID,
				Title:  "Test",
				Text:   "Hello",
			}, nil
		},
	}
	h := &NoteHandler{Storage: mockRepo}
	body := bytes.NewBufferString(`{"title":"Test","text":"Hello"}`)
	req := httptest.NewRequest(http.MethodPost, "/notes", body)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.Set("user_id", 1)
	err := h.CreateNote(c)
	if err != nil {
		t.Fatalf("не ожидали ошибку, но получили: %v", err)
	}
	if rec.Code != http.StatusCreated {
		t.Errorf("ожидали статус %d, а получили %d", http.StatusCreated, rec.Code)
	}
}

func TestCreateNote_EmptyTitle(t *testing.T) {
	e := echo.New()
	mockRepo := &mockNoteRepository{
		addFunc: func(ctx context.Context, userID int, title, text string) (domain.Note, error) {
			t.Fatal("база данных не должна вызываться при пустом заголовке")
			return domain.Note{}, nil
		},
	}
	h := &NoteHandler{Storage: mockRepo}
	body := bytes.NewBufferString(`{"title":"","text":"Hello"}`)
	req := httptest.NewRequest(http.MethodPost, "/notes", body)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.Set("user_id", 1)

	err := h.CreateNote(c)
	if err != nil {
		t.Fatalf("не ожидали ошибку, но получили: %v", err)
	}
	if rec.Code != http.StatusBadRequest {
		t.Errorf("ожидали статус %d, а получили %d", http.StatusBadRequest, rec.Code)
	}
}
