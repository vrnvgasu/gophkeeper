// Package local хранит конфигурацию клиента в домашнем каталоге пользователя (~/.gophkeeper).
package local

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/caarlos0/env/v6"

	"github.com/vrnvgasu/gophKeeper/internal/config"
	models "github.com/vrnvgasu/gophKeeper/internal/model"
)

const (
	dirName        = ".gophkeeper"
	configFileName = "config.json"
	cacheFileName  = "cache.json"
)

// Store читает и пишет состояние клиента на диск.
type Store struct {
	dir string
}

// NewStore создает Store, размещающий данные в ~/.gophkeeper.
func NewStore() (*Store, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("local.NewStore UserHomeDir: %w", err)
	}

	return &Store{dir: filepath.Join(home, dirName)}, nil
}

// LoadConfig читает конфигурацию клиента, возвращая значения по умолчанию, если файл еще не создан.
func (s *Store) LoadConfig() (*config.ClientCnf, error) {
	cnf := config.NewClientCnf()

	data, err := os.ReadFile(filepath.Join(s.dir, configFileName))
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf("local.LoadConfig read: %w", err)
		}
	} else if err = json.Unmarshal(data, cnf); err != nil {
		return nil, fmt.Errorf("local.LoadConfig unmarshal: %w", err)
	}

	if err = env.Parse(cnf); err != nil {
		return nil, fmt.Errorf("local.LoadConfig env: %w", err)
	}

	return cnf, nil
}

// SaveConfig атомарно сохраняет конфигурацию клиента.
func (s *Store) SaveConfig(cnf *config.ClientCnf) error {
	return s.writeJSON(configFileName, cnf)
}

// LoadCache читает локальный кеш секретов (пустой, если файла нет).
func (s *Store) LoadCache() (models.SecretList, error) {
	var list models.SecretList

	data, err := os.ReadFile(filepath.Join(s.dir, cacheFileName))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return list, nil
		}

		return nil, fmt.Errorf("local.LoadCache read: %w", err)
	}

	if err = json.Unmarshal(data, &list); err != nil {
		return nil, fmt.Errorf("local.LoadCache unmarshal: %w", err)
	}

	return list, nil
}

// SaveCache сохраняет локальный кеш секретов с правами 0600.
func (s *Store) SaveCache(list models.SecretList) error {
	return s.writeJSON(cacheFileName, list)
}

func (s *Store) writeJSON(name string, v interface{}) error {
	if err := os.MkdirAll(s.dir, 0o700); err != nil {
		return fmt.Errorf("local.writeJSON mkdir: %w", err)
	}

	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Errorf("local.writeJSON marshal: %w", err)
	}

	path := filepath.Join(s.dir, name)
	tmp := path + ".tmp"
	if err = os.WriteFile(tmp, data, 0o600); err != nil {
		return fmt.Errorf("local.writeJSON write: %w", err)
	}
	if err = os.Rename(tmp, path); err != nil {
		return fmt.Errorf("local.writeJSON rename: %w", err)
	}

	return nil
}
