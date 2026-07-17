package config

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNewServerCnf_Defaults(t *testing.T) {
	t.Parallel()

	c := NewServerCnf()
	require.NotEmpty(t, c.GRPCAddress)
	require.NotZero(t, c.TokenTTL)
	// У секретов нет значений по умолчанию — их обязан задать оператор.
	require.Empty(t, c.JWTSecret)
	require.Empty(t, c.EncryptionKey)
}

func TestNewClientCnf_Defaults(t *testing.T) {
	t.Parallel()

	require.NotEmpty(t, NewClientCnf().ServerAddress, "client default server address empty")
}
