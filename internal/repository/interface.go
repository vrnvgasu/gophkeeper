// Package repository определяет интерфейсы хранилища пользователей и секретов.
package repository

import (
	"context"

	models "github.com/vrnvgasu/gophKeeper/internal/model"
)

// UserStorage — хранилище учетных записей пользователей.
//
//go:generate mockgen -destination=./mocks/user.go -package=mocks . UserStorage
type UserStorage interface {
	CreateUser(ctx context.Context, login, passwordHash string) (*models.User, error)
	GetUserByLogin(ctx context.Context, login string) (*models.User, error)
}

// SecretStorage — хранилище приватных данных пользователей.
//
//go:generate mockgen -destination=./mocks/secret.go -package=mocks . SecretStorage
type SecretStorage interface {
	CreateSecret(ctx context.Context, s *models.Secret) (*models.Secret, error)
	UpdateSecret(ctx context.Context, s *models.Secret) (*models.Secret, error)
	GetSecret(ctx context.Context, userID, id int64) (*models.Secret, error)
	ListSecrets(ctx context.Context, userID, sinceVersion int64) (models.SecretList, error)
}
