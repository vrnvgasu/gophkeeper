package logger

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestInitialize(t *testing.T) {
	require.NoError(t, Initialize("info"))
	require.NotNil(t, Log, "Log is nil after Initialize")
	Log.Infow("test message", "key", "value")

	require.Error(t, Initialize("not-a-level"), "expected error for invalid level")
}
