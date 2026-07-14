package grpc

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	models "github.com/vrnvgasu/gophKeeper/internal/model"
	pb "github.com/vrnvgasu/gophKeeper/internal/proto"
	"github.com/vrnvgasu/gophKeeper/internal/server/grpc/mocks"
	"github.com/vrnvgasu/gophKeeper/internal/service/auth"
	"github.com/vrnvgasu/gophKeeper/internal/service/vault"
)

func ctxWithUser(id int64) context.Context {
	return context.WithValue(context.Background(), userIDKey{}, id)
}

func newAuthSrv(t *testing.T) (*AuthServer, *mocks.MockAuthService) {
	t.Helper()
	svc := mocks.NewMockAuthService(gomock.NewController(t))

	return NewAuthServer(svc), svc
}

func newVaultSrv(t *testing.T) (*VaultServer, *mocks.MockVaultService) {
	t.Helper()
	svc := mocks.NewMockVaultService(gomock.NewController(t))

	return NewVaultServer(svc), svc
}

func TestAuthServer_Register(t *testing.T) {
	t.Parallel()

	t.Run("ok", func(t *testing.T) {
		t.Parallel()
		srv, svc := newAuthSrv(t)

		svc.EXPECT().Register(gomock.Any(), "u", "p").Return("tok", nil)
		resp, err := srv.Register(context.Background(), &pb.AuthRequest{Login: "u", Password: "p"})
		require.NoError(t, err)
		require.Equal(t, "tok", resp.GetToken())
	})

	t.Run("empty fields", func(t *testing.T) {
		t.Parallel()
		srv, _ := newAuthSrv(t)

		_, err := srv.Register(context.Background(), &pb.AuthRequest{})
		require.Equal(t, codes.InvalidArgument, status.Code(err))
	})

	cases := []struct {
		name   string
		svcErr error
		want   codes.Code
	}{
		{"login taken", auth.ErrLoginTaken, codes.AlreadyExists},
		{"internal", errors.New("boom"), codes.Internal},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			srv, svc := newAuthSrv(t)

			svc.EXPECT().Register(gomock.Any(), "u", "p").Return("", tc.svcErr)
			_, err := srv.Register(context.Background(), &pb.AuthRequest{Login: "u", Password: "p"})
			require.Equal(t, tc.want, status.Code(err))
		})
	}
}

func TestAuthServer_Login(t *testing.T) {
	t.Parallel()

	t.Run("ok", func(t *testing.T) {
		t.Parallel()
		srv, svc := newAuthSrv(t)

		svc.EXPECT().Login(gomock.Any(), "u", "p").Return("tok", nil)
		resp, err := srv.Login(context.Background(), &pb.AuthRequest{Login: "u", Password: "p"})
		require.NoError(t, err)
		require.Equal(t, "tok", resp.GetToken())
	})

	t.Run("empty fields", func(t *testing.T) {
		t.Parallel()
		srv, _ := newAuthSrv(t)

		_, err := srv.Login(context.Background(), &pb.AuthRequest{})
		require.Equal(t, codes.InvalidArgument, status.Code(err))
	})

	cases := []struct {
		name   string
		svcErr error
		want   codes.Code
	}{
		{"invalid credentials", auth.ErrInvalidCredentials, codes.Unauthenticated},
		{"internal", errors.New("boom"), codes.Internal},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			srv, svc := newAuthSrv(t)

			svc.EXPECT().Login(gomock.Any(), "u", "p").Return("", tc.svcErr)
			_, err := srv.Login(context.Background(), &pb.AuthRequest{Login: "u", Password: "p"})
			require.Equal(t, tc.want, status.Code(err))
		})
	}
}

func TestVaultServer_RequiresAuth(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		call func(*VaultServer, context.Context) error
	}{
		{"CreateSecret", func(s *VaultServer, ctx context.Context) error {
			_, err := s.CreateSecret(ctx, &pb.CreateSecretRequest{})
			return err
		}},
		{"UpdateSecret", func(s *VaultServer, ctx context.Context) error {
			_, err := s.UpdateSecret(ctx, &pb.UpdateSecretRequest{})
			return err
		}},
		{"DeleteSecret", func(s *VaultServer, ctx context.Context) error {
			_, err := s.DeleteSecret(ctx, &pb.DeleteSecretRequest{})
			return err
		}},
		{"ListSecrets", func(s *VaultServer, ctx context.Context) error {
			_, err := s.ListSecrets(ctx, &pb.ListSecretsRequest{})
			return err
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			srv, _ := newVaultSrv(t)

			err := tc.call(srv, context.Background())
			require.Equal(t, codes.Unauthenticated, status.Code(err))
		})
	}
}

func TestVaultServer_CreateSecret(t *testing.T) {
	t.Parallel()

	t.Run("ok", func(t *testing.T) {
		t.Parallel()
		srv, svc := newVaultSrv(t)

		svc.EXPECT().Create(gomock.Any(), int64(1), gomock.Any()).Return(&models.Secret{ID: 10, Version: 2}, nil)
		resp, err := srv.CreateSecret(ctxWithUser(1), &pb.CreateSecretRequest{Secret: &pb.Secret{Name: "n"}})
		require.NoError(t, err)
		require.Equal(t, int64(10), resp.GetId())
		require.Equal(t, int64(2), resp.GetVersion())
	})

	cases := []struct {
		name   string
		svcErr error
		want   codes.Code
	}{
		{"name taken", vault.ErrNameTaken, codes.AlreadyExists},
		{"internal", errors.New("boom"), codes.Internal},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			srv, svc := newVaultSrv(t)

			svc.EXPECT().Create(gomock.Any(), int64(1), gomock.Any()).Return(nil, tc.svcErr)
			_, err := srv.CreateSecret(ctxWithUser(1), &pb.CreateSecretRequest{Secret: &pb.Secret{Name: "n"}})
			require.Equal(t, tc.want, status.Code(err))
		})
	}
}

func TestVaultServer_UpdateSecret(t *testing.T) {
	t.Parallel()

	t.Run("ok", func(t *testing.T) {
		t.Parallel()
		srv, svc := newVaultSrv(t)

		svc.EXPECT().Update(gomock.Any(), int64(1), gomock.Any()).Return(&models.Secret{ID: 3, Version: 5}, nil)
		resp, err := srv.UpdateSecret(ctxWithUser(1), &pb.UpdateSecretRequest{Secret: &pb.Secret{Id: 3}})
		require.NoError(t, err)
		require.Equal(t, int64(5), resp.GetVersion())
	})

	cases := []struct {
		name   string
		svcErr error
		want   codes.Code
	}{
		{"not found", vault.ErrNotFound, codes.NotFound},
		{"internal", errors.New("boom"), codes.Internal},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			srv, svc := newVaultSrv(t)

			svc.EXPECT().Update(gomock.Any(), int64(1), gomock.Any()).Return(nil, tc.svcErr)
			_, err := srv.UpdateSecret(ctxWithUser(1), &pb.UpdateSecretRequest{Secret: &pb.Secret{Id: 3}})
			require.Equal(t, tc.want, status.Code(err))
		})
	}
}

func TestVaultServer_DeleteSecret(t *testing.T) {
	t.Parallel()

	t.Run("ok", func(t *testing.T) {
		t.Parallel()
		srv, svc := newVaultSrv(t)

		svc.EXPECT().Delete(gomock.Any(), int64(1), int64(3)).Return(nil)
		_, err := srv.DeleteSecret(ctxWithUser(1), &pb.DeleteSecretRequest{Id: 3})
		require.NoError(t, err)
	})

	t.Run("not found", func(t *testing.T) {
		t.Parallel()
		srv, svc := newVaultSrv(t)

		svc.EXPECT().Delete(gomock.Any(), int64(1), int64(9)).Return(vault.ErrNotFound)
		_, err := srv.DeleteSecret(ctxWithUser(1), &pb.DeleteSecretRequest{Id: 9})
		require.Equal(t, codes.NotFound, status.Code(err))
	})
}

func TestVaultServer_ListSecrets(t *testing.T) {
	t.Parallel()

	t.Run("ok", func(t *testing.T) {
		t.Parallel()
		srv, svc := newVaultSrv(t)

		svc.EXPECT().List(gomock.Any(), int64(1), int64(0)).Return(models.SecretList{{ID: 1}, {ID: 2}}, nil)
		resp, err := srv.ListSecrets(ctxWithUser(1), &pb.ListSecretsRequest{})
		require.NoError(t, err)
		require.Len(t, resp.GetSecrets(), 2)
	})

	t.Run("internal", func(t *testing.T) {
		t.Parallel()
		srv, svc := newVaultSrv(t)

		svc.EXPECT().List(gomock.Any(), int64(1), int64(0)).Return(nil, errors.New("boom"))
		_, err := srv.ListSecrets(ctxWithUser(1), &pb.ListSecretsRequest{})
		require.Equal(t, codes.Internal, status.Code(err))
	})
}
