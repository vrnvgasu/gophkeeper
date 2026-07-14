package grpc

import (
	"context"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"github.com/vrnvgasu/gophKeeper/pkg/jwt"
)

const authHeader = "authorization"

type userIDKey struct{}

var publicMethods = map[string]bool{
	"/gophkeeper.AuthService/Register": true,
	"/gophkeeper.AuthService/Login":    true,
}

// AuthInterceptor проверяет JWT в метаданных и кладет идентификатор пользователя в контекст.
// Публичные методы (регистрация, вход) пропускаются без проверки.
func AuthInterceptor(tokens *jwt.Manager) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		if publicMethods[info.FullMethod] {
			return handler(ctx, req)
		}

		token, err := tokenFromContext(ctx)
		if err != nil {
			return nil, err
		}

		userID, err := tokens.Parse(token)
		if err != nil {
			return nil, status.Error(codes.Unauthenticated, "invalid token")
		}

		return handler(context.WithValue(ctx, userIDKey{}, userID), req)
	}
}

func UserIDFromContext(ctx context.Context) (int64, bool) {
	id, ok := ctx.Value(userIDKey{}).(int64)

	return id, ok
}

func tokenFromContext(ctx context.Context) (string, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return "", status.Error(codes.Unauthenticated, "missing metadata")
	}

	values := md.Get(authHeader)
	if len(values) == 0 {
		return "", status.Error(codes.Unauthenticated, "missing token")
	}

	return strings.TrimPrefix(values[0], "Bearer "), nil
}
