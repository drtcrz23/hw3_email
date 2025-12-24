package notes

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

type Note struct {
	ID          string
	Description string
}

type Storage interface {
	Get(ctx context.Context, id string) (*Note, error)
}

type PostgresStorage struct {
	db *sql.DB
}

func NewPostgresStorage(ctx context.Context, dsn string) (*PostgresStorage, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open db: %w", err)
	}

	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping db: %w", err)
	}

	return &PostgresStorage{db: db}, nil
}

func (s *PostgresStorage) Get(ctx context.Context, id string) (*Note, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	var note Note
	err := s.db.QueryRowContext(ctx, "SELECT id, description FROM notes WHERE id = $1", id).
		Scan(&note.ID, &note.Description)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("note not found")
		}
		return nil, fmt.Errorf("failed to get note: %w", err)
	}

	return &note, nil
}
