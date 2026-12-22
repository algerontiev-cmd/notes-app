package handler

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"notes-app/internal/domain"
	"strconv"

	"github.com/jackc/pgx/v5"
	"github.com/labstack/echo/v4"
)

type CreateNoteRequest struct {
	Title string `json:"title"`
	Text  string `json:"text"`
}

type NoteRepository interface {
	Add(ctx context.Context, userID int, title, text string) (domain.Note, error)
	GetById(ctx context.Context, id, userID int) (domain.Note, error)
	GetAll(ctx context.Context, userID int) ([]domain.Note, error)
	Delete(ctx context.Context, id, userID int) error
	Update(ctx context.Context, id, userID int, title, text string) (domain.Note, error)
}

func getUserID(c echo.Context) (int, error) {
	userID, ok := c.Get("user_id").(int)
	if !ok {
		return 0, echo.ErrUnauthorized
	}
	return userID, nil
}

type NoteHandler struct {
	Storage NoteRepository
}

func (h *NoteHandler) RegisterRoutes(e *echo.Echo, jwtSecret string) {
	notesGroup := e.Group("/notes", JWTAuthMiddleware(jwtSecret))
	notesGroup.POST("", h.CreateNote)
	notesGroup.GET("", h.GetNotes)
	notesGroup.GET("/:id", h.GetById)
	notesGroup.DELETE("/:id", h.DeleteById)
	notesGroup.PUT("/:id", h.Update)
}

func (h *NoteHandler) CreateNote(c echo.Context) error {
	userID, err := getUserID(c)
	if err != nil {
		return err
	}
	var req CreateNoteRequest
	if err := c.Bind(&req); err != nil {

		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "неверный формат JSON",
		})
	}
	if req.Title == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "заголовок заметки не может быть пустым",
		})
	}
	createdNote, err := h.Storage.Add(c.Request().Context(), userID, req.Title, req.Text)
	if err != nil {
		slog.Error("failed to create note", slog.Int("user_id", userID), slog.Any("error", err))
		return echo.ErrInternalServerError
	}
	return c.JSON(http.StatusCreated, createdNote)
}

func (h *NoteHandler) GetNotes(c echo.Context) error {
	userID, err := getUserID(c)
	if err != nil {
		return err
	}
	notes, err := h.Storage.GetAll(c.Request().Context(), userID)
	if err != nil {
		slog.Error("failed to get all notes", slog.Int("user_id", userID), slog.Any("error", err))
		return echo.ErrInternalServerError
	}

	return c.JSON(http.StatusOK, notes)
}

func (h *NoteHandler) GetById(c echo.Context) error {
	userID, err := getUserID(c)
	if err != nil {
		return err
	}
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return echo.ErrBadRequest
	}

	note, err := h.Storage.GetById(c.Request().Context(), id, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return echo.ErrNotFound
		}
		slog.Error("failed to get note by id", slog.Int("user_id", userID), slog.Int("note_id", id), slog.Any("error", err))
		return echo.ErrInternalServerError
	}
	return c.JSON(http.StatusOK, note)
}

func (h *NoteHandler) DeleteById(c echo.Context) error {
	userID, err := getUserID(c)
	if err != nil {
		return err
	}
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return echo.ErrBadRequest
	}
	if err := h.Storage.Delete(c.Request().Context(), id, userID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return echo.ErrNotFound
		}
		slog.Error("failed to delete note", slog.Int("user_id", userID), slog.Any("error", err))
		return echo.ErrInternalServerError
	}
	return c.NoContent(http.StatusNoContent)
}
func (h *NoteHandler) Update(c echo.Context) error {
	userID, err := getUserID(c)
	if err != nil {
		return err
	}
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "не верный формат id",
		})
	}
	var req CreateNoteRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "неверный формат JSON",
		})
	}

	if req.Title == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "заголовок заметки не может быть пустым",
		})
	}
	updNote, err := h.Storage.Update(c.Request().Context(), id, userID, req.Title, req.Text)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return echo.ErrNotFound
		}
		slog.Error("failed to update note", slog.Int("user_id", userID), slog.Any("error", err))
		return echo.ErrInternalServerError
	}

	return c.JSON(http.StatusOK, updNote)
}
