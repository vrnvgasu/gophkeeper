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

// CreateSecret сохраняет новый секрет и возвращает его с ID и версией.
func (s *Storage) CreateSecret(ctx context.Context, in *models.Secret) (*models.Secret, error) {
	q := `insert into secrets (user_id, type, name, meta, data, updated_at)
		values ($1, $2, $3, $4, $5, $6)
		returning id, version`

	out := *in
	err := s.db.
		QueryRowContext(ctx, q, in.UserID, in.Type, in.Name, in.Meta, in.Data, in.UpdatedAt).
		Scan(&out.ID, &out.Version)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation {
			return nil, repository.ErrAlreadyExists
		}

		return nil, fmt.Errorf("postgres.CreateSecret: %w", err)
	}

	return &out, nil
}

// UpdateSecret обновляет секрет пользователя и повышает его версию.
func (s *Storage) UpdateSecret(ctx context.Context, in *models.Secret) (*models.Secret, error) {
	q := `update secrets
		set type = $1, name = $2, meta = $3, data = $4, deleted = $5, updated_at = $6,
			version = nextval('secrets_version_seq')
		where id = $7 and user_id = $8
		returning version`

	out := *in
	err := s.db.
		QueryRowContext(ctx, q, in.Type, in.Name, in.Meta, in.Data, in.Deleted, in.UpdatedAt, in.ID, in.UserID).
		Scan(&out.Version)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, repository.ErrNotFound
		}

		return nil, fmt.Errorf("postgres.UpdateSecret: %w", err)
	}

	return &out, nil
}

// GetSecret возвращает секрет пользователя по ID.
func (s *Storage) GetSecret(ctx context.Context, userID, id int64) (*models.Secret, error) {
	q := `select id, user_id, type, name, meta, data, version, deleted, updated_at
		from secrets where id = $1 and user_id = $2`

	sec := &models.Secret{}
	err := s.db.QueryRowContext(ctx, q, id, userID).Scan(
		&sec.ID, &sec.UserID, &sec.Type, &sec.Name, &sec.Meta,
		&sec.Data, &sec.Version, &sec.Deleted, &sec.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, repository.ErrNotFound
		}

		return nil, fmt.Errorf("postgres.GetSecret: %w", err)
	}

	return sec, nil
}

// ListSecrets возвращает секреты пользователя с версией больше sinceVersion.
func (s *Storage) ListSecrets(ctx context.Context, userID, sinceVersion int64) (models.SecretList, error) {
	q := `select id, user_id, type, name, meta, data, version, deleted, updated_at
		from secrets where user_id = $1 and version > $2 order by version`

	rows, err := s.db.QueryContext(ctx, q, userID, sinceVersion)
	if err != nil {
		return nil, fmt.Errorf("postgres.ListSecrets query: %w", err)
	}
	defer rows.Close()

	var list models.SecretList
	for rows.Next() {
		var sec models.Secret
		if err = rows.Scan(
			&sec.ID, &sec.UserID, &sec.Type, &sec.Name, &sec.Meta,
			&sec.Data, &sec.Version, &sec.Deleted, &sec.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("postgres.ListSecrets scan: %w", err)
		}
		list = append(list, sec)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("postgres.ListSecrets rows: %w", err)
	}

	return list, nil
}
