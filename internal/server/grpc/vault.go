package grpc

import (
	"context"
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	models "github.com/vrnvgasu/gophKeeper/internal/model"
	pb "github.com/vrnvgasu/gophKeeper/internal/proto"
	"github.com/vrnvgasu/gophKeeper/internal/service/vault"
)

// VaultService — интерфейс сервиса приватных данных.
//
//go:generate mockgen -destination=./mocks/vault.go -package=mocks . VaultService
type VaultService interface {
	Create(ctx context.Context, userID int64, in *models.Secret) (*models.Secret, error)
	Update(ctx context.Context, userID int64, in *models.Secret) (*models.Secret, error)
	Delete(ctx context.Context, userID, id int64) error
	List(ctx context.Context, userID, sinceVersion int64) (models.SecretList, error)
}

type VaultServer struct {
	pb.UnimplementedVaultServiceServer

	service VaultService
}

func NewVaultServer(service VaultService) *VaultServer {
	return &VaultServer{service: service}
}

// CreateSecret создает секрет и возвращает его идентификатор и версию.
func (s *VaultServer) CreateSecret(ctx context.Context, in *pb.CreateSecretRequest) (*pb.SecretRef, error) {
	userID, ok := UserIDFromContext(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "no user in context")
	}

	ref, err := s.service.Create(ctx, userID, ToModel(in.GetSecret()))
	if err != nil {
		if errors.Is(err, vault.ErrNameTaken) {
			return nil, status.Error(codes.AlreadyExists, "secret name already taken")
		}

		return nil, status.Error(codes.Internal, "could not create secret")
	}

	return &pb.SecretRef{Id: ref.ID, Version: ref.Version}, nil
}

// UpdateSecret обновляет секрет и возвращает новую версию.
func (s *VaultServer) UpdateSecret(ctx context.Context, in *pb.UpdateSecretRequest) (*pb.SecretRef, error) {
	userID, ok := UserIDFromContext(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "no user in context")
	}

	ref, err := s.service.Update(ctx, userID, ToModel(in.GetSecret()))
	if err != nil {
		if errors.Is(err, vault.ErrNotFound) {
			return nil, status.Error(codes.NotFound, "secret not found")
		}

		return nil, status.Error(codes.Internal, "could not update secret")
	}

	return &pb.SecretRef{Id: ref.ID, Version: ref.Version}, nil
}

// DeleteSecret помечает секрет удаленным.
func (s *VaultServer) DeleteSecret(ctx context.Context, in *pb.DeleteSecretRequest) (*pb.Empty, error) {
	userID, ok := UserIDFromContext(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "no user in context")
	}

	if err := s.service.Delete(ctx, userID, in.GetId()); err != nil {
		if errors.Is(err, vault.ErrNotFound) {
			return nil, status.Error(codes.NotFound, "secret not found")
		}

		return nil, status.Error(codes.Internal, "could not delete secret")
	}

	return &pb.Empty{}, nil
}

// ListSecrets возвращает секреты пользователя для синхронизации.
func (s *VaultServer) ListSecrets(ctx context.Context, in *pb.ListSecretsRequest) (*pb.ListSecretsResponse, error) {
	userID, ok := UserIDFromContext(ctx)
	if !ok {
		return nil, status.Error(codes.Unauthenticated, "no user in context")
	}

	list, err := s.service.List(ctx, userID, in.GetSinceVersion())
	if err != nil {
		return nil, status.Error(codes.Internal, "could not list secrets")
	}

	return &pb.ListSecretsResponse{Secrets: ToProtoList(list)}, nil
}
