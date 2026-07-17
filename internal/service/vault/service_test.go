package vault

import (
	"bytes"
	"context"
	"iter"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	models "github.com/vrnvgasu/gophKeeper/internal/model"
	"github.com/vrnvgasu/gophKeeper/internal/repository"
	"github.com/vrnvgasu/gophKeeper/internal/repository/mocks"
	"github.com/vrnvgasu/gophKeeper/pkg/crypto"
)

func newVault(t *testing.T) (*Service, *mocks.MockSecretStorage, *crypto.Cipher) {
	t.Helper()

	cipher, err := crypto.NewCipher("test-key")
	require.NoError(t, err)
	storage := mocks.NewMockSecretStorage(gomock.NewController(t))

	return NewService(storage, cipher), storage, cipher
}

func TestCreateRoundTrip(t *testing.T) {
	t.Parallel()

	svc, storage, cipher := newVault(t)
	ctx := context.Background()

	var stored models.Secret
	storage.EXPECT().CreateSecret(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, s *models.Secret) (*models.Secret, error) {
			stored = *s
			stored.ID = 1
			stored.Version = 1

			return &stored, nil
		})

	_, err := svc.Create(ctx, 1, &models.Secret{Type: models.Text, Name: "note", Data: []byte("hi")})
	require.NoError(t, err)

	plain, err := cipher.Decrypt(stored.Data)
	require.NoError(t, err)
	require.Equal(t, []byte("hi"), plain)
}

func TestCreate_EncryptsAtRest(t *testing.T) {
	t.Parallel()

	svc, storage, _ := newVault(t)
	ctx := context.Background()

	var atRest []byte
	storage.EXPECT().CreateSecret(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, s *models.Secret) (*models.Secret, error) {
			atRest = s.Data
			c := *s
			c.ID = 1
			c.Version = 1

			return &c, nil
		})

	_, err := svc.Create(ctx, 1, &models.Secret{Type: models.Text, Name: "n", Data: []byte("plaintext")})
	require.NoError(t, err)

	require.False(t, bytes.Contains(atRest, []byte("plaintext")), "data reached storage in plaintext")
}

func TestCreate_InvalidType(t *testing.T) {
	t.Parallel()

	svc, _, _ := newVault(t)
	_, err := svc.Create(context.Background(), 1, &models.Secret{Type: "bogus", Name: "x"})
	require.Error(t, err, "expected error for invalid type")
}

func TestCreate_NameTaken(t *testing.T) {
	t.Parallel()

	svc, storage, _ := newVault(t)
	storage.EXPECT().CreateSecret(gomock.Any(), gomock.Any()).Return(nil, repository.ErrAlreadyExists)

	_, err := svc.Create(context.Background(), 1, &models.Secret{Type: models.Text, Name: "n"})
	require.ErrorIs(t, err, ErrNameTaken)
}

func TestUpdate(t *testing.T) {
	t.Parallel()

	svc, storage, _ := newVault(t)
	ctx := context.Background()

	storage.EXPECT().UpdateSecret(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, s *models.Secret) (*models.Secret, error) {
			assert.False(t, bytes.Contains(s.Data, []byte("v2")), "update reached storage in plaintext")
			c := *s
			c.Version = 2

			return &c, nil
		})

	upd, err := svc.Update(ctx, 1, &models.Secret{ID: 1, Type: models.Text, Name: "n", Data: []byte("v2")})
	require.NoError(t, err)
	require.Equal(t, int64(2), upd.Version)
}

func TestUpdate_NotFound(t *testing.T) {
	t.Parallel()

	svc, storage, _ := newVault(t)
	storage.EXPECT().UpdateSecret(gomock.Any(), gomock.Any()).Return(nil, repository.ErrNotFound)

	_, err := svc.Update(context.Background(), 1, &models.Secret{ID: 999, Type: models.Text, Name: "n"})
	require.ErrorIs(t, err, ErrNotFound)
}

func TestDelete_MarksTombstone(t *testing.T) {
	t.Parallel()

	svc, storage, _ := newVault(t)
	ctx := context.Background()

	storage.EXPECT().GetSecret(gomock.Any(), int64(1), int64(5)).Return(
		&models.Secret{ID: 5, UserID: 1, Type: models.Text, Name: "n", Data: []byte("enc")}, nil)
	storage.EXPECT().UpdateSecret(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, s *models.Secret) (*models.Secret, error) {
			assert.True(t, s.Deleted, "secret must be marked deleted")

			return s, nil
		})

	require.NoError(t, svc.Delete(ctx, 1, 5))
}

func TestDelete_NotFound(t *testing.T) {
	t.Parallel()

	svc, storage, _ := newVault(t)
	storage.EXPECT().GetSecret(gomock.Any(), int64(1), int64(12345)).Return(nil, repository.ErrNotFound)

	require.ErrorIs(t, svc.Delete(context.Background(), 1, 12345), ErrNotFound)
}

func collectList(t *testing.T, seq iter.Seq2[*models.Secret, error]) models.SecretList {
	t.Helper()

	var list models.SecretList
	for sec, err := range seq {
		require.NoError(t, err)
		list = append(list, *sec)
	}

	return list
}

func TestList_DecryptsAndSanitizesTombstones(t *testing.T) {
	t.Parallel()

	svc, storage, cipher := newVault(t)
	ctx := context.Background()

	encB, err := cipher.Encrypt([]byte("B"))
	require.NoError(t, err)
	storage.EXPECT().ListSecrets(gomock.Any(), int64(1), int64(1)).Return(models.SecretList{
		{ID: 2, Name: "b", Type: models.Text, Data: encB, Version: 2},
		{ID: 3, Name: "dead", Type: models.Text, Data: []byte("garbage"), Deleted: true, Version: 3},
		{ID: 4, Name: "blob", Type: models.Binary, Data: []byte("enc-binary"), Version: 4},
	}, nil)

	seq, err := svc.List(ctx, 1, 1)
	require.NoError(t, err)

	list := collectList(t, seq)
	require.Len(t, list, 3)
	require.Equal(t, []byte("B"), list[0].Data)
	require.Nil(t, list[1].Data, "tombstone must carry no data")
	require.Nil(t, list[2].Data, "binary secret content must not be listed")
}
