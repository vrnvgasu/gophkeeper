// Package vault реализует бизнес-логику хранения и синхронизации приватных данных.
package vault

import (
	"context"
	"errors"
	"fmt"
	"iter"
	"time"

	models "github.com/vrnvgasu/gophKeeper/internal/model"
	"github.com/vrnvgasu/gophKeeper/internal/repository"
)

var ErrNotFound = errors.New("vault: secret not found")
var ErrNameTaken = errors.New("vault: secret name already taken")

// Cipher шифрует и расшифровывает полезную нагрузку секретов.
type Cipher interface {
	Encrypt(plaintext []byte) ([]byte, error)
	Decrypt(ciphertext []byte) ([]byte, error)
}

type Service struct {
	storage repository.SecretStorage
	cipher  Cipher
}

func NewService(storage repository.SecretStorage, cipher Cipher) *Service {
	return &Service{storage: storage, cipher: cipher}
}

// Create шифрует и сохраняет новый секрет, возвращая его ID и версию.
func (s *Service) Create(ctx context.Context, userID int64, in *models.Secret) (*models.Secret, error) {
	if !in.Type.Valid() {
		return nil, fmt.Errorf("vault.Create: unsupported type %q", in.Type)
	}

	enc, err := s.cipher.Encrypt(in.Data)
	if err != nil {
		return nil, fmt.Errorf("vault.Create Encrypt: %w", err)
	}

	rec := *in
	rec.UserID = userID
	rec.Data = enc
	rec.UpdatedAt = time.Now().Unix()

	out, err := s.storage.CreateSecret(ctx, &rec)
	if err != nil {
		if errors.Is(err, repository.ErrAlreadyExists) {
			return nil, ErrNameTaken
		}

		return nil, fmt.Errorf("vault.Create CreateSecret: %w", err)
	}

	return &models.Secret{ID: out.ID, Version: out.Version}, nil
}

// Update шифрует и обновляет существующий секрет, возвращая новую версию.
func (s *Service) Update(ctx context.Context, userID int64, in *models.Secret) (*models.Secret, error) {
	if !in.Type.Valid() {
		return nil, fmt.Errorf("vault.Update: unsupported type %q", in.Type)
	}

	enc, err := s.cipher.Encrypt(in.Data)
	if err != nil {
		return nil, fmt.Errorf("vault.Update Encrypt: %w", err)
	}

	rec := *in
	rec.UserID = userID
	rec.Data = enc
	rec.Deleted = false
	rec.UpdatedAt = time.Now().Unix()

	out, err := s.storage.UpdateSecret(ctx, &rec)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}

		return nil, fmt.Errorf("vault.Update UpdateSecret: %w", err)
	}

	return &models.Secret{ID: out.ID, Version: out.Version}, nil
}

// Delete помечает секрет удаленным, чтобы удаление синхронизировалось.
func (s *Service) Delete(ctx context.Context, userID, id int64) error {
	current, err := s.storage.GetSecret(ctx, userID, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrNotFound
		}

		return fmt.Errorf("vault.Delete GetSecret: %w", err)
	}

	current.Deleted = true
	current.UpdatedAt = time.Now().Unix()

	if _, err = s.storage.UpdateSecret(ctx, current); err != nil {
		return fmt.Errorf("vault.Delete UpdateSecret: %w", err)
	}

	return nil
}

// List возвращает ленивый итератор по секретам пользователя с версией больше
// sinceVersion; расшифровка выполняется по мере обхода. Удаленные секреты
// включаются для корректной синхронизации. Содержимое бинарных секретов
// не включается — его отдает Get (потоковая выгрузка).
func (s *Service) List(ctx context.Context, userID, sinceVersion int64) (iter.Seq2[*models.Secret, error], error) {
	list, err := s.storage.ListSecrets(ctx, userID, sinceVersion)
	if err != nil {
		return nil, fmt.Errorf("vault.List ListSecrets: %w", err)
	}

	return func(yield func(*models.Secret, error) bool) {
		for i := range list {
			sec := &list[i]
			if sec.Deleted || sec.Type == models.Binary {
				sec.Data = nil
			} else if err := s.decrypt(sec); err != nil {
				yield(nil, err)

				return
			}

			if !yield(sec, nil) {
				return
			}
		}
	}, nil
}

// Get возвращает расшифрованный секрет пользователя.
func (s *Service) Get(ctx context.Context, userID, id int64) (*models.Secret, error) {
	sec, err := s.storage.GetSecret(ctx, userID, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrNotFound
		}

		return nil, fmt.Errorf("vault.Get GetSecret: %w", err)
	}

	if sec.Deleted {
		return nil, ErrNotFound
	}

	if err = s.decrypt(sec); err != nil {
		return nil, err
	}

	return sec, nil
}

func (s *Service) decrypt(sec *models.Secret) error {
	if len(sec.Data) == 0 {
		return nil
	}

	plain, err := s.cipher.Decrypt(sec.Data)
	if err != nil {
		return fmt.Errorf("vault.decrypt: %w", err)
	}
	sec.Data = plain

	return nil
}
