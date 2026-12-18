package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"notes-app/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrUserAlreadyExists = errors.New("user with this email already exists")

type PostgresNoteStorage struct {
	pool *pgxpool.Pool
}

func (s *PostgresNoteStorage) Close() {
	s.pool.Close()
}

func (s *PostgresNoteStorage) Add(ctx context.Context, userID int, title, text string) (domain.Note, error) {
	query := `INSERT INTO notes (user_id, title,text) VALUES($1,$2,$3) RETURNING id`
	var id int
	err := s.pool.QueryRow(ctx, query, userID, title, text).Scan(&id)
	if err != nil {
		return domain.Note{}, err
	}
	return domain.Note{Id: id, UserId: userID, Title: title, Text: text}, nil
}

func (s *PostgresNoteStorage) GetById(ctx context.Context, id int, userID int) (domain.Note, error) {
	query := `SELECT id, user_id, title, text FROM notes WHERE id = $1 AND user_id = $2`
	var note domain.Note
	err := s.pool.QueryRow(ctx, query, id, userID).Scan(&note.Id, &note.UserId, &note.Title, &note.Text)
	if err != nil {
		return domain.Note{}, err
	}
	return note, nil
}
func (s *PostgresNoteStorage) GetAll(ctx context.Context, userID int) ([]domain.Note, error) {
	notes := make([]domain.Note, 0)
	query := `SELECT id, user_id, title, text FROM notes WHERE user_id = $1 ORDER BY id`
	rows, err := s.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var note domain.Note
		if err := rows.Scan(&note.Id, &note.UserId, &note.Title, &note.Text); err != nil {
			return nil, err
		}
		notes = append(notes, note)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return notes, nil
}

func (s *PostgresNoteStorage) Delete(ctx context.Context, id int, userID int) error {
	commandTag, err := s.pool.Exec(ctx, "DELETE FROM notes WHERE id = $1 AND user_id = $2", id, userID)
	if err != nil {
		return err
	}
	if commandTag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (s *PostgresNoteStorage) Update(ctx context.Context, id int, userID int, title, text string) (domain.Note, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	query := `UPDATE notes SET title = $1, text = $2 WHERE id = $3 AND user_id = $4`
	commandTag, err := s.pool.Exec(ctx, query, title, text, id, userID)
	if err != nil {
		return domain.Note{}, fmt.Errorf("update note (id=%d): %w", id, err)
	}
	if commandTag.RowsAffected() == 0 {
		return domain.Note{}, pgx.ErrNoRows
	}
	return domain.Note{Id: id, UserId: userID, Title: title, Text: text}, nil
}
func (s *PostgresNoteStorage) CreateUser(ctx context.Context, email, passwordHash string) (domain.User, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	query := `INSERT INTO users (email, password_hash) VALUES ($1, $2) RETURNING id`
	var pgErr *pgconn.PgError
	var id int
	err := s.pool.QueryRow(ctx, query, email, passwordHash).Scan(&id)
	if err != nil {
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return domain.User{}, ErrUserAlreadyExists
		}
		return domain.User{}, fmt.Errorf("create user: %w", err)
	}
	return domain.User{
		Id:           id,
		Email:        email,
		PasswordHash: passwordHash,
	}, nil
}
func (s *PostgresNoteStorage) GetUserByEmail(ctx context.Context, email string) (domain.User, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	query := `SELECT id, email, password_hash FROM users WHERE email = $1`
	var user domain.User
	if err := s.pool.QueryRow(ctx, query, email).Scan(&user.Id, &user.Email, &user.PasswordHash); err != nil {
		return domain.User{}, fmt.Errorf("get user by email: %w", err)
	}
	return user, nil
}

func NewPostgresNoteStorage(ctx context.Context, connString string) (*PostgresNoteStorage, error) {
	pool, err := pgxpool.New(ctx, connString)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	query := `
		CREATE TABLE IF NOT EXISTS users (
		id SERIAL PRIMARY KEY,
		email TEXT UNIQUE NOT NULL,
		password_hash TEXT NOT NULL
		);

		CREATE TABLE IF NOT EXISTS notes (
		id SERIAL PRIMARY KEY,
		user_id INTEGER NOT NULL DEFAULT 0,
		title TEXT NOT NULL,
		text TEXT NOT NULL DEFAULT '' );
		ALTER TABLE notes ADD COLUMN IF NOT EXISTS user_id INTEGER NOT NULL DEFAULT 0;
	`
	if _, err := pool.Exec(ctx, query); err != nil {
		return nil, err
	}
	return &PostgresNoteStorage{pool: pool}, nil
}
