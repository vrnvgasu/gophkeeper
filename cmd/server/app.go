package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/vrnvgasu/gophKeeper/internal/config"
	"github.com/vrnvgasu/gophKeeper/internal/repository"
	"github.com/vrnvgasu/gophKeeper/internal/repository/postgres"
)

// Storage объединяет хранилища пользователей и секретов, требуемые серверу.
type Storage interface {
	repository.UserStorage
	repository.SecretStorage
}

func initStorage(ctx context.Context, cnf *config.ServerCnf) (Storage, func() error, error) {
	if cnf.DatabaseDSN == "" {
		return nil, nil, errors.New("PostgreSQL DSN is required: set flag -d or env DATABASE_DSN")
	}

	pg := postgres.NewStorage()
	if err := pg.Start(ctx, cnf.DatabaseDSN); err != nil {
		return nil, nil, fmt.Errorf("init storage postgres start: %w", err)
	}

	return pg, pg.Stop, nil
}
