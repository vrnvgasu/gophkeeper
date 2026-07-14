package postgres

import (
	"context"
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/require"

	models "github.com/vrnvgasu/gophKeeper/internal/model"
	"github.com/vrnvgasu/gophKeeper/internal/repository"
)

func newMock(t *testing.T) (*Storage, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	return &Storage{db: db}, mock
}

func uniqueViolation() *pgconn.PgError {
	return &pgconn.PgError{Code: pgerrcode.UniqueViolation}
}

func TestCreateUser(t *testing.T) {
	t.Parallel()

	s, mock := newMock(t)
	ctx := context.Background()

	mock.ExpectQuery("insert into users").
		WithArgs("alice", "hash").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(7)))

	u, err := s.CreateUser(ctx, "alice", "hash")
	require.NoError(t, err)
	require.Equal(t, int64(7), u.ID)

	mock.ExpectQuery("insert into users").
		WithArgs("alice", "hash").
		WillReturnError(uniqueViolation())
	_, err = s.CreateUser(ctx, "alice", "hash")
	require.ErrorIs(t, err, repository.ErrAlreadyExists)
}

func TestGetUserByLogin(t *testing.T) {
	t.Parallel()

	s, mock := newMock(t)
	ctx := context.Background()

	mock.ExpectQuery("select id, login, password_hash from users").
		WithArgs("alice").
		WillReturnRows(sqlmock.NewRows([]string{"id", "login", "password_hash"}).AddRow(int64(1), "alice", "h"))
	u, err := s.GetUserByLogin(ctx, "alice")
	require.NoError(t, err)
	require.Equal(t, "alice", u.Login)

	mock.ExpectQuery("select id, login, password_hash from users").
		WithArgs("ghost").
		WillReturnError(errNoRows())
	_, err = s.GetUserByLogin(ctx, "ghost")
	require.ErrorIs(t, err, repository.ErrNotFound)
}

func TestCreateSecret(t *testing.T) {
	t.Parallel()

	s, mock := newMock(t)
	ctx := context.Background()

	in := &models.Secret{UserID: 1, Type: models.Text, Name: "n", Meta: "m", Data: []byte("d"), UpdatedAt: 5}
	mock.ExpectQuery("insert into secrets").
		WithArgs(int64(1), models.Text, "n", "m", []byte("d"), int64(5)).
		WillReturnRows(sqlmock.NewRows([]string{"id", "version"}).AddRow(int64(3), int64(9)))

	out, err := s.CreateSecret(ctx, in)
	require.NoError(t, err)
	require.Equal(t, int64(3), out.ID)
	require.Equal(t, int64(9), out.Version)

	mock.ExpectQuery("insert into secrets").WillReturnError(uniqueViolation())
	_, err = s.CreateSecret(ctx, in)
	require.ErrorIs(t, err, repository.ErrAlreadyExists)
}

func TestUpdateSecret(t *testing.T) {
	t.Parallel()

	s, mock := newMock(t)
	ctx := context.Background()

	in := &models.Secret{ID: 3, UserID: 1, Type: models.Text, Name: "n", Data: []byte("d")}
	mock.ExpectQuery("update secrets").
		WillReturnRows(sqlmock.NewRows([]string{"version"}).AddRow(int64(11)))
	out, err := s.UpdateSecret(ctx, in)
	require.NoError(t, err)
	require.Equal(t, int64(11), out.Version)

	mock.ExpectQuery("update secrets").WillReturnError(errNoRows())
	_, err = s.UpdateSecret(ctx, in)
	require.ErrorIs(t, err, repository.ErrNotFound)
}

func TestGetSecret(t *testing.T) {
	t.Parallel()

	s, mock := newMock(t)
	ctx := context.Background()

	cols := []string{"id", "user_id", "type", "name", "meta", "data", "version", "deleted", "updated_at"}
	mock.ExpectQuery("select id, user_id, type, name, meta, data, version, deleted, updated_at").
		WithArgs(int64(3), int64(1)).
		WillReturnRows(sqlmock.NewRows(cols).AddRow(int64(3), int64(1), "text", "n", "m", []byte("d"), int64(2), false, int64(0)))
	sec, err := s.GetSecret(ctx, 1, 3)
	require.NoError(t, err)
	require.Equal(t, "n", sec.Name)

	mock.ExpectQuery("select id, user_id").WillReturnError(errNoRows())
	_, err = s.GetSecret(ctx, 1, 99)
	require.ErrorIs(t, err, repository.ErrNotFound)
}

func TestListSecrets(t *testing.T) {
	t.Parallel()

	s, mock := newMock(t)
	ctx := context.Background()

	cols := []string{"id", "user_id", "type", "name", "meta", "data", "version", "deleted", "updated_at"}
	rows := sqlmock.NewRows(cols).
		AddRow(int64(1), int64(1), "text", "a", "", []byte("A"), int64(2), false, int64(0)).
		AddRow(int64(2), int64(1), "card", "b", "", []byte("B"), int64(3), true, int64(0))
	mock.ExpectQuery("select id, user_id, type, name, meta, data, version, deleted, updated_at\\s+from secrets").
		WithArgs(int64(1), int64(0)).
		WillReturnRows(rows)

	list, err := s.ListSecrets(ctx, 1, 0)
	require.NoError(t, err)
	require.Len(t, list, 2)
	require.True(t, list[1].Deleted)
}

// errNoRows возвращает sql.ErrNoRows.
func errNoRows() error {
	return sql.ErrNoRows
}
