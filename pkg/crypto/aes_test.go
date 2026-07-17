package crypto

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCipher_RoundTrip(t *testing.T) {
	t.Parallel()

	c, err := NewCipher("super-secret-key")
	require.NoError(t, err)

	cases := [][]byte{
		[]byte("hello world"),
		{},
		[]byte("логин/пароль с юникодом 🔐"),
		bytes.Repeat([]byte{0x00, 0xFF}, 1024),
	}

	for _, plaintext := range cases {
		enc, err := c.Encrypt(plaintext)
		require.NoError(t, err)
		if len(plaintext) > 0 {
			require.NotEqual(t, plaintext, enc, "ciphertext equals plaintext")
		}

		dec, err := c.Decrypt(enc)
		require.NoError(t, err)
		if len(plaintext) == 0 {
			require.Empty(t, dec)
		} else {
			require.Equal(t, plaintext, dec, "roundtrip mismatch")
		}
	}
}

func TestNewCipher_EmptyKey(t *testing.T) {
	t.Parallel()

	_, err := NewCipher("")
	require.Error(t, err, "expected error for empty key")
}

func TestCipher_NonceIsRandom(t *testing.T) {
	t.Parallel()

	c, err := NewCipher("k")
	require.NoError(t, err)

	a, err := c.Encrypt([]byte("same"))
	require.NoError(t, err)
	b, err := c.Encrypt([]byte("same"))
	require.NoError(t, err)
	require.NotEqual(t, a, b, "two encryptions produced identical output; nonce not random")
}

func TestCipher_DecryptErrors(t *testing.T) {
	t.Parallel()

	c, err := NewCipher("k")
	require.NoError(t, err)

	_, err = c.Decrypt([]byte("short"))
	require.Error(t, err, "expected error for short ciphertext")

	enc, err := c.Encrypt([]byte("payload"))
	require.NoError(t, err)
	enc[len(enc)-1] ^= 0xFF // портим последний байт
	_, err = c.Decrypt(enc)
	require.Error(t, err, "expected error for tampered ciphertext")

	other, err := NewCipher("different")
	require.NoError(t, err)
	valid, err := c.Encrypt([]byte("payload"))
	require.NoError(t, err)
	_, err = other.Decrypt(valid)
	require.Error(t, err, "expected error decrypting with wrong key")
}
