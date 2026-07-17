// Package models содержит доменные типы GophKeeper: пользователей и приватные данные.
package models

// SecretType — тип приватных данных пользователя.
type SecretType string

const (
	Credentials SecretType = "credentials"
	Text        SecretType = "text"
	Binary      SecretType = "binary"
	Card        SecretType = "card"
)

// Valid сообщает, поддерживается ли данный тип секрета.
func (t SecretType) Valid() bool {
	switch t {
	case Credentials, Text, Binary, Card:
		return true
	default:
		return false
	}
}

// User — учетная запись владельца данных.
type User struct {
	ID           int64
	Login        string
	PasswordHash string
}

// Secret — единица приватных данных пользователя.
type Secret struct {
	ID        int64
	UserID    int64
	Type      SecretType
	Name      string
	Meta      string
	Data      []byte
	Version   int64
	Deleted   bool
	UpdatedAt int64
}

type SecretList []Secret
