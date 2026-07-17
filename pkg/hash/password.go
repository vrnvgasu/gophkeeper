// Package hash реализует безопасное хеширование и проверку паролей.
package hash

import (
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

// Password возвращает bcrypt-хеш пароля.
func Password(password string) (string, error) {
	h, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("hash.Password: %w", err)
	}

	return string(h), nil
}

// Check сравнивает пароль с ранее вычисленным хешем.
func Check(hash, password string) error {
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)); err != nil {
		return fmt.Errorf("hash.Check: %w", err)
	}

	return nil
}
