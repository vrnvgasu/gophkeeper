package auth

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	models "github.com/vrnvgasu/gophKeeper/internal/model"
	"github.com/vrnvgasu/gophKeeper/internal/repository"
	"github.com/vrnvgasu/gophKeeper/internal/repository/mocks"
	"github.com/vrnvgasu/gophKeeper/pkg/hash"
	"github.com/vrnvgasu/gophKeeper/pkg/jwt"
)

func newSvc(t *testing.T) (*Service, *mocks.MockUserStorage, *jwt.Manager) {
	ctrl := gomock.NewController(t)
	storage := mocks.NewMockUserStorage(ctrl)
	tokens := jwt.NewManager("secret", time.Hour)

	return NewService(storage, tokens), storage, tokens
}

func TestRegister_OK(t *testing.T) {
	t.Parallel()

	svc, storage, tokens := newSvc(t)

	storage.EXPECT().
		CreateUser(gomock.Any(), "alice", gomock.Any()).
		Return(&models.User{ID: 7, Login: "alice"}, nil)

	token, err := svc.Register(context.Background(), "alice", "pw")
	require.NoError(t, err)

	uid, err := tokens.Parse(token)
	require.NoError(t, err)
	require.Equal(t, int64(7), uid)
}

func TestRegister_LoginTaken(t *testing.T) {
	t.Parallel()

	svc, storage, _ := newSvc(t)

	storage.EXPECT().
		CreateUser(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(nil, repository.ErrAlreadyExists)

	_, err := svc.Register(context.Background(), "alice", "pw")
	require.ErrorIs(t, err, ErrLoginTaken)
}

func TestLogin_OK(t *testing.T) {
	t.Parallel()

	svc, storage, _ := newSvc(t)

	pwHash, err := hash.Password("pw")
	require.NoError(t, err)
	storage.EXPECT().
		GetUserByLogin(gomock.Any(), "alice").
		Return(&models.User{ID: 3, Login: "alice", PasswordHash: pwHash}, nil)

	_, err = svc.Login(context.Background(), "alice", "pw")
	require.NoError(t, err)
}

func TestLogin_WrongPassword(t *testing.T) {
	t.Parallel()

	svc, storage, _ := newSvc(t)

	pwHash, err := hash.Password("correct")
	require.NoError(t, err)
	storage.EXPECT().
		GetUserByLogin(gomock.Any(), "alice").
		Return(&models.User{ID: 3, PasswordHash: pwHash}, nil)

	_, err = svc.Login(context.Background(), "alice", "wrong")
	require.ErrorIs(t, err, ErrInvalidCredentials)
}

func TestLogin_UnknownUser(t *testing.T) {
	t.Parallel()

	svc, storage, _ := newSvc(t)

	storage.EXPECT().
		GetUserByLogin(gomock.Any(), "ghost").
		Return(nil, repository.ErrNotFound)

	_, err := svc.Login(context.Background(), "ghost", "pw")
	require.ErrorIs(t, err, ErrInvalidCredentials)
}
