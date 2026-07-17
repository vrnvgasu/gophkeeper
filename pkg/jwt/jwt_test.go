package jwt

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestManager_IssueAndParse(t *testing.T) {
	t.Parallel()

	m := NewManager("secret", time.Hour)

	token, err := m.Issue(42)
	require.NoError(t, err)

	userID, err := m.Parse(token)
	require.NoError(t, err)
	require.Equal(t, int64(42), userID)
}

func TestManager_Parse_WrongSecret(t *testing.T) {
	t.Parallel()

	token, err := NewManager("secret-a", time.Hour).Issue(1)
	require.NoError(t, err)

	_, err = NewManager("secret-b", time.Hour).Parse(token)
	require.Error(t, err, "expected error parsing with wrong secret")
}

func TestManager_Parse_Expired(t *testing.T) {
	t.Parallel()

	token, err := NewManager("secret", -time.Hour).Issue(1)
	require.NoError(t, err)

	_, err = NewManager("secret", time.Hour).Parse(token)
	require.Error(t, err, "expected error for expired token")
}

func TestManager_Parse_Garbage(t *testing.T) {
	t.Parallel()

	_, err := NewManager("secret", time.Hour).Parse("garbage")
	require.Error(t, err, "expected error for garbage token")
}
