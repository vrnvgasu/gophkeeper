package grpc

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"github.com/vrnvgasu/gophKeeper/pkg/jwt"
)

func TestAuthInterceptor_PublicMethodSkipsAuth(t *testing.T) {
	t.Parallel()

	interceptor := AuthInterceptor(jwt.NewManager("s", time.Hour))

	called := false
	_, err := interceptor(context.Background(), nil,
		&grpc.UnaryServerInfo{FullMethod: "/gophkeeper.AuthService/Login"},
		func(context.Context, any) (any, error) { called = true; return nil, nil })
	require.NoError(t, err)
	require.True(t, called, "public method should pass")
}

func TestAuthInterceptor_ValidToken(t *testing.T) {
	t.Parallel()

	tokens := jwt.NewManager("s", time.Hour)
	token, err := tokens.Issue(77)
	require.NoError(t, err)
	interceptor := AuthInterceptor(tokens)

	ctx := metadata.NewIncomingContext(context.Background(),
		metadata.Pairs("authorization", "Bearer "+token))

	var gotUser int64
	_, err = interceptor(ctx, nil,
		&grpc.UnaryServerInfo{FullMethod: "/gophkeeper.VaultService/ListSecrets"},
		func(c context.Context, _ any) (any, error) {
			gotUser, _ = UserIDFromContext(c)
			return nil, nil
		})
	require.NoError(t, err, "valid token rejected")
	require.Equal(t, int64(77), gotUser)
}

func TestAuthInterceptor_Rejections(t *testing.T) {
	t.Parallel()

	interceptor := AuthInterceptor(jwt.NewManager("s", time.Hour))
	info := &grpc.UnaryServerInfo{FullMethod: "/gophkeeper.VaultService/ListSecrets"}
	next := func(context.Context, any) (any, error) { return nil, nil }

	cases := []struct {
		name string
		ctx  context.Context
	}{
		{"no metadata", context.Background()},
		{"no token", metadata.NewIncomingContext(context.Background(), metadata.MD{})},
		{"bad token", metadata.NewIncomingContext(context.Background(), metadata.Pairs("authorization", "Bearer garbage"))},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := interceptor(tc.ctx, nil, info, next)
			require.Equal(t, codes.Unauthenticated, status.Code(err))
		})
	}
}

func TestUserIDFromContext_Missing(t *testing.T) {
	t.Parallel()

	_, ok := UserIDFromContext(context.Background())
	require.False(t, ok, "expected no user in empty context")
}
