package grpc

import (
	"context"
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/vrnvgasu/gophKeeper/internal/proto"
	"github.com/vrnvgasu/gophKeeper/internal/service/auth"
)

// AuthService — интерфейс сервиса регистрации и аутентификации.
//
//go:generate mockgen -destination=./mocks/auth.go -package=mocks . AuthService
type AuthService interface {
	Register(ctx context.Context, login, password string) (string, error)
	Login(ctx context.Context, login, password string) (string, error)
}

// AuthServer реализует gRPC-сервис AuthService.
type AuthServer struct {
	pb.UnimplementedAuthServiceServer

	service AuthService
}

// NewAuthServer создает AuthServer с бизнес-сервисом аутентификации.
func NewAuthServer(service AuthService) *AuthServer {
	return &AuthServer{service: service}
}

// Register регистрирует нового пользователя и возвращает токен доступа.
func (s *AuthServer) Register(ctx context.Context, in *pb.AuthRequest) (*pb.AuthResponse, error) {
	if in.GetLogin() == "" || in.GetPassword() == "" {
		return nil, status.Error(codes.InvalidArgument, "login and password are required")
	}

	token, err := s.service.Register(ctx, in.GetLogin(), in.GetPassword())
	if err != nil {
		if errors.Is(err, auth.ErrLoginTaken) {
			return nil, status.Error(codes.AlreadyExists, "login already taken")
		}

		return nil, status.Error(codes.Internal, "could not register user")
	}

	return &pb.AuthResponse{Token: token}, nil
}

// Login аутентифицирует пользователя и возвращает токен доступа.
func (s *AuthServer) Login(ctx context.Context, in *pb.AuthRequest) (*pb.AuthResponse, error) {
	if in.GetLogin() == "" || in.GetPassword() == "" {
		return nil, status.Error(codes.InvalidArgument, "login and password are required")
	}

	token, err := s.service.Login(ctx, in.GetLogin(), in.GetPassword())
	if err != nil {
		if errors.Is(err, auth.ErrInvalidCredentials) {
			return nil, status.Error(codes.Unauthenticated, "invalid login or password")
		}

		return nil, status.Error(codes.Internal, "could not log in")
	}

	return &pb.AuthResponse{Token: token}, nil
}
