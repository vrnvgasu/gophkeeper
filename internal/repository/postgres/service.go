// Package postgres реализует хранилище пользователей и секретов.
package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

// Storage — хранилище на основе PostgreSQL.
type Storage struct {
	db *sql.DB
}

func NewStorage() *Storage {
	return &Storage{}
}

// Start открывает соединение.
func (s *Storage) Start(ctx context.Context, dsn string) error {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return fmt.Errorf("postgres.Start Open: %w", err)
	}
	s.db = db

	for attempt := 0; ; attempt++ {
		if err = s.db.PingContext(ctx); err == nil {
			break
		}
		if attempt >= 5 {
			return fmt.Errorf("postgres.Start Ping: %w", err)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second):
		}
	}

	if err = s.Migrate(ctx); err != nil {
		return fmt.Errorf("postgres.Start Migrate: %w", err)
	}

	return nil
}

// Stop закрывает соединение с БД.
func (s *Storage) Stop() error {
	return s.db.Close()
}
