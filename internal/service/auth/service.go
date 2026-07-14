// Package auth реализует бизнес-логику регистрации и аутентификации пользователей.
package auth

import (
	"context"
	"errors"
	"fmt"

	"github.com/vrnvgasu/gophKeeper/internal/repository"
	"github.com/vrnvgasu/gophKeeper/pkg/hash"
	"github.com/vrnvgasu/gophKeeper/pkg/jwt"
)

var (
	ErrLoginTaken         = errors.New("auth: login already taken")
	ErrInvalidCredentials = errors.New("auth: invalid credentials")
)

type Service struct {
	storage repository.UserStorage
	tokens  *jwt.Manager
}

func NewService(storage repository.UserStorage, tokens *jwt.Manager) *Service {
	return &Service{storage: storage, tokens: tokens}
}

// Register создает нового пользователя и возвращает токен доступа.
func (s *Service) Register(ctx context.Context, login, password string) (string, error) {
	passwordHash, err := hash.Password(password)
	if err != nil {
		return "", fmt.Errorf("auth.Register hash: %w", err)
	}

	user, err := s.storage.CreateUser(ctx, login, passwordHash)
	if err != nil {
		if errors.Is(err, repository.ErrAlreadyExists) {
			return "", ErrLoginTaken
		}

		return "", fmt.Errorf("auth.Register CreateUser: %w", err)
	}

	token, err := s.tokens.Issue(user.ID)
	if err != nil {
		return "", fmt.Errorf("auth.Register Issue: %w", err)
	}

	return token, nil
}

// Login проверяет пару логин/пароль и возвращает токен доступа.
func (s *Service) Login(ctx context.Context, login, password string) (string, error) {
	user, err := s.storage.GetUserByLogin(ctx, login)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return "", ErrInvalidCredentials
		}

		return "", fmt.Errorf("auth.Login GetUserByLogin: %w", err)
	}

	if err = hash.Check(user.PasswordHash, password); err != nil {
		return "", ErrInvalidCredentials
	}

	token, err := s.tokens.Issue(user.ID)
	if err != nil {
		return "", fmt.Errorf("auth.Login Issue: %w", err)
	}

	return token, nil
}
