// Package config определяет конфигурацию сервера и клиента GophKeeper
// с приоритетом источников: значения по умолчанию, файл, флаги, переменные окружения.
package config

import "time"

// ServerCnf — конфигурация сервера.
type ServerCnf struct {
	GRPCAddress   string        `env:"GRPC_ADDRESS"`
	LogLevel      string        `env:"LOG_LEVEL"`
	DatabaseDSN   string        `env:"DATABASE_DSN"`
	JWTSecret     string        `env:"JWT_SECRET"`
	TokenTTL      time.Duration `env:"TOKEN_TTL"`
	EncryptionKey string        `env:"ENCRYPTION_KEY"`
	// При пустых значениях сервер работает без TLS.
	TLSCert string `env:"TLS_CERT"`
	TLSKey  string `env:"TLS_KEY"`
}

func NewServerCnf() *ServerCnf {
	return &ServerCnf{
		GRPCAddress:   "localhost:3200",
		LogLevel:      "info",
		JWTSecret:     "change-me-jwt-secret",
		TokenTTL:      24 * time.Hour,
		EncryptionKey: "change-me-encryption-key",
	}
}
