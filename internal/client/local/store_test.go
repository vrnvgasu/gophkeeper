package local

import (
	"testing"

	"github.com/stretchr/testify/require"

	models "github.com/vrnvgasu/gophKeeper/internal/model"
)

func newTestStore(t *testing.T) *Store {
	return &Store{dir: t.TempDir()}
}

func TestConfigRoundTrip(t *testing.T) {
	t.Parallel()

	s := newTestStore(t)

	// файла еще нет — возвращаются значения по умолчанию
	cnf, err := s.LoadConfig()
	require.NoError(t, err)
	require.NotEmpty(t, cnf.ServerAddress, "expected default server address")

	cnf.Token = "tok"
	cnf.SyncVersion = 12
	require.NoError(t, s.SaveConfig(cnf))

	got, err := s.LoadConfig()
	require.NoError(t, err)
	require.Equal(t, "tok", got.Token)
	require.Equal(t, int64(12), got.SyncVersion)
}

func TestCacheRoundTrip(t *testing.T) {
	t.Parallel()

	s := newTestStore(t)

	empty, err := s.LoadCache()
	require.NoError(t, err)
	require.Empty(t, empty)

	list := models.SecretList{{ID: 1, Name: "a", Type: models.Text}}
	require.NoError(t, s.SaveCache(list))

	got, err := s.LoadCache()
	require.NoError(t, err)
	require.Len(t, got, 1)
	require.Equal(t, "a", got[0].Name)
}
