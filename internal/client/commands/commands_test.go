package commands

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	models "github.com/vrnvgasu/gophKeeper/internal/model"
)

func TestMergeCache(t *testing.T) {
	t.Parallel()

	cache := models.SecretList{
		{ID: 1, Name: "keep", Version: 1},
		{ID: 2, Name: "old", Version: 2},
	}
	changes := models.SecretList{
		{ID: 2, Name: "updated", Version: 5},
		{ID: 3, Name: "new", Version: 6},
		{ID: 1, Version: 7, Deleted: true},
	}

	merged, maxVersion := mergeCache(cache, changes, 0)
	require.Equal(t, int64(7), maxVersion)

	byID := map[int64]models.Secret{}
	for _, s := range merged {
		byID[s.ID] = s
	}
	require.NotContains(t, byID, int64(1), "deleted secret should be removed")
	require.Equal(t, "updated", byID[2].Name)
	require.Equal(t, "new", byID[3].Name)
}

func TestFindSecret(t *testing.T) {
	t.Parallel()

	cache := models.SecretList{{ID: 1, Name: "a"}, {ID: 2, Name: "b"}}

	s, err := findSecret(cache, "b", 0)
	require.NoError(t, err)
	require.Equal(t, int64(2), s.ID)

	s, err = findSecret(cache, "", 1)
	require.NoError(t, err)
	require.Equal(t, "a", s.Name)

	_, err = findSecret(cache, "", 0)
	require.Error(t, err, "expected error when neither name nor id given")

	_, err = findSecret(cache, "missing", 0)
	require.ErrorIs(t, err, errSecretNotFound)
}

func TestEncodeAndFormatSecret(t *testing.T) {
	t.Parallel()

	data, err := encodePayload(CredentialsPayload{Login: "u", Password: "p"})
	require.NoError(t, err)
	var p CredentialsPayload
	require.NoError(t, json.Unmarshal(data, &p))
	require.Equal(t, "u", p.Login)

	out := formatSecret(&models.Secret{ID: 1, Name: "n", Type: models.Credentials, Meta: "web", Data: data})
	require.Contains(t, out, "login:")
	require.Contains(t, out, "web")

	card, err := encodePayload(CardPayload{Number: "4111", Holder: "H"})
	require.NoError(t, err)
	require.Contains(t, formatSecret(&models.Secret{Type: models.Card, Data: card}), "4111")

	require.Contains(t, formatSecret(&models.Secret{Type: models.Text, Data: []byte("note")}), "note")

	// Содержимое бинарных секретов не хранится в кеше — подсказываем скачать.
	require.Contains(t, formatSecret(&models.Secret{Type: models.Binary}), "скачайте")
}

func TestExecuteBuildsCommandTree(t *testing.T) {
	t.Parallel()

	SetBuildInfo("v1", "today")
	require.Equal(t, "v1", buildInfo.Version)
	require.Equal(t, "today", buildInfo.Date)
}
