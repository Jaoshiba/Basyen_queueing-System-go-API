// Package store saves court state in PostgreSQL.
package store

import (
	"context"
	"database/sql"
	"errors"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

const courtID = 1

type Postgres struct{ db *sql.DB }

// Open waits for the database to accept connections.
func Open(url string) (*Postgres, error) {
	db, err := sql.Open("pgx", url)
	if err != nil {
		return nil, err
	}
	// Serverless databases drop idle connections.
	db.SetConnMaxIdleTime(time.Minute)
	for range 30 {
		if err = db.Ping(); err == nil {
			return &Postgres{db}, nil
		}
		time.Sleep(time.Second)
	}
	return nil, err
}

func (p *Postgres) Load() ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var data []byte
	err := p.db.QueryRowContext(ctx, `SELECT engine_state FROM courts WHERE id = $1`, courtID).Scan(&data)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return data, err
}

func (p *Postgres) Save(data []byte) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err := p.db.ExecContext(ctx, `
		INSERT INTO courts (id, engine_state, version) VALUES ($1, $2, 1)
		ON CONFLICT (id) DO UPDATE SET engine_state = $2, version = courts.version + 1`,
		courtID, string(data))
	return err
}

// DB exposes the connection pool to other packages.
func (p *Postgres) DB() *sql.DB { return p.db }
