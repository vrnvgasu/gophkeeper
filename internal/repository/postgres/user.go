package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"

	models "github.com/vrnvgasu/gophKeeper/internal/model"
	"github.com/vrnvgasu/gophKeeper/internal/repository"
)

// CreateUser сохраняет нового пользователя.
func (s *Storage) CreateUser(ctx context.Context, login, passwordHash string) (*models.User, error) {
	q := `insert into users (login, password_hash) values ($1, $2) returning id`

	u := &models.User{Login: login, PasswordHash: passwordHash}
	err := s.db.QueryRowContext(ctx, q, login, passwordHash).Scan(&u.ID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation {
			return nil, repository.ErrAlreadyExists
		}

		return nil, fmt.Errorf("postgres.CreateUser: %w", err)
	}

	return u, nil
}

// GetUserByLogin возвращает пользователя по логину.
func (s *Storage) GetUserByLogin(ctx context.Context, login string) (*models.User, error) {
	q := `select id, login, password_hash from users where login = $1`

	u := &models.User{}
	err := s.db.QueryRowContext(ctx, q, login).Scan(&u.ID, &u.Login, &u.PasswordHash)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, repository.ErrNotFound
		}

		return nil, fmt.Errorf("postgres.GetUserByLogin: %w", err)
	}

	return u, nil
}
