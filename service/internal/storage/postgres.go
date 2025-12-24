package storage

import (
	"context"
	"database/sql"
	"time"

	_ "github.com/lib/pq"
	"service/internal/notes"
)

type PG struct{ db *sql.DB }

func NewPostgres(ctx context.Context, dsn string) (notes.Storage, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)

	ctxPing, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if err := db.PingContext(ctxPing); err != nil {
		return nil, err
	}

	_, _ = db.Exec(`CREATE TABLE IF NOT EXISTS notes (id TEXT PRIMARY KEY, description TEXT);`)

	return &PG{db: db}, nil
}

func (p *PG) Create(ctx context.Context, n *notes.Note) error {
	_, err := p.db.ExecContext(ctx, "INSERT INTO notes(id,description) VALUES($1,$2)", n.ID, n.Description)
	return err
}

func (p *PG) Get(ctx context.Context, id string) (*notes.Note, error) {
	row := p.db.QueryRowContext(ctx, "SELECT id,description FROM notes WHERE id=$1", id)
	var n notes.Note
	if err := row.Scan(&n.ID, &n.Description); err != nil {
		return nil, err
	}
	return &n, nil
}

func (p *PG) List(ctx context.Context) ([]*notes.Note, error) {
	rows, err := p.db.QueryContext(ctx, "SELECT id,description FROM notes")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*notes.Note
	for rows.Next() {
		var n notes.Note
		if err := rows.Scan(&n.ID, &n.Description); err != nil {
			continue
		}
		out = append(out, &n)
	}
	return out, nil
}

func (p *PG) Update(ctx context.Context, n *notes.Note) error {
	_, err := p.db.ExecContext(ctx, "UPDATE notes SET description=$1 WHERE id=$2", n.Description, n.ID)
	return err
}

func (p *PG) Delete(ctx context.Context, id string) error {
	_, err := p.db.ExecContext(ctx, "DELETE FROM notes WHERE id=$1", id)
	return err
}
