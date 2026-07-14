package hash

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPasswordAndCheck(t *testing.T) {
	t.Parallel()

	h, err := Password("s3cret")
	require.NoError(t, err)
	require.NotEqual(t, "s3cret", h, "hash equals plaintext")

	require.NoError(t, Check(h, "s3cret"))
	require.Error(t, Check(h, "wrong"), "Check should fail for wrong password")
}

func TestCheck_InvalidHash(t *testing.T) {
	t.Parallel()

	require.Error(t, Check("not-a-bcrypt-hash", "x"), "expected error for malformed hash")
}
