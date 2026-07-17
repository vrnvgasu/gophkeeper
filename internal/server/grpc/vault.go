package grpc

import (
	"context"
	"errors"
	"io"
	"iter"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	models "github.com/vrnvgasu/gophKeeper/internal/model"
	pb "github.com/vrnvgasu/gophKeeper/internal/proto"
	"github.com/vrnvgasu/gophKeeper/internal/service/vault"
)

const chunkSize = 64 * 1024

// VaultService — интерфейс сервиса приватных данных.
//
//go:generate mockgen -destination=./mocks/vault.go -package=mocks . VaultService
type VaultService interface {
	Create(ctx context.Context, userID int64, in *models.Secret) (*models.Secret, error)
	Update(ctx context.Context, userID int64, in *models.Secret) (*models.Secret, error)
	Delete(ctx context.Context, userID, id int64) error
	List(ctx context.Context, userID, sinceVersion int64) (iter.Seq2[*models.Secret, error], error)
	Get(ctx context.Context, userID, id int64) (*models.Secret, error)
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

// ListSecrets потоком отдает секреты пользователя для синхронизации.
func (s *VaultServer) ListSecrets(in *pb.ListSecretsRequest, stream pb.VaultService_ListSecretsServer) error {
	ctx := stream.Context()

	userID, ok := UserIDFromContext(ctx)
	if !ok {
		return status.Error(codes.Unauthenticated, "no user in context")
	}

	seq, err := s.service.List(ctx, userID, in.GetSinceVersion())
	if err != nil {
		return status.Error(codes.Internal, "could not list secrets")
	}

	for sec, err := range seq {
		if err != nil {
			return status.Error(codes.Internal, "could not list secrets")
		}
		if err = stream.Send(ToProto(sec)); err != nil {
			return err
		}
	}

	return nil
}

// UploadSecret принимает бинарный секрет клиентским стримом: первым сообщением приходит info, затем содержимое чанками.
func (s *VaultServer) UploadSecret(stream pb.VaultService_UploadSecretServer) error {
	ctx := stream.Context()

	userID, ok := UserIDFromContext(ctx)
	if !ok {
		return status.Error(codes.Unauthenticated, "no user in context")
	}

	first, err := stream.Recv()
	if err != nil {
		return status.Error(codes.InvalidArgument, "could not receive upload info")
	}
	info := first.GetInfo()
	if info == nil {
		return status.Error(codes.InvalidArgument, "first message must contain upload info")
	}

	var data []byte
	for {
		msg, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return status.Error(codes.Internal, "could not receive chunk")
		}
		data = append(data, msg.GetChunk()...)
	}

	sec := &models.Secret{
		ID:   info.GetId(),
		Type: typeFromProto[info.GetType()],
		Name: info.GetName(),
		Meta: info.GetMeta(),
		Data: data,
	}

	var ref *models.Secret
	if sec.ID == 0 {
		ref, err = s.service.Create(ctx, userID, sec)
	} else {
		ref, err = s.service.Update(ctx, userID, sec)
	}
	if err != nil {
		switch {
		case errors.Is(err, vault.ErrNameTaken):
			return status.Error(codes.AlreadyExists, "secret name already taken")
		case errors.Is(err, vault.ErrNotFound):
			return status.Error(codes.NotFound, "secret not found")
		}

		return status.Error(codes.Internal, "could not save secret")
	}

	return stream.SendAndClose(&pb.SecretRef{Id: ref.ID, Version: ref.Version})
}

// DownloadSecret потоком отдает расшифрованное содержимое секрета чанками.
func (s *VaultServer) DownloadSecret(in *pb.DownloadSecretRequest, stream pb.VaultService_DownloadSecretServer) error {
	userID, ok := UserIDFromContext(stream.Context())
	if !ok {
		return status.Error(codes.Unauthenticated, "no user in context")
	}

	sec, err := s.service.Get(stream.Context(), userID, in.GetId())
	if err != nil {
		if errors.Is(err, vault.ErrNotFound) {
			return status.Error(codes.NotFound, "secret not found")
		}

		return status.Error(codes.Internal, "could not download secret")
	}

	for data := sec.Data; len(data) > 0; {
		n := min(len(data), chunkSize)
		if err = stream.Send(&pb.DataChunk{Chunk: data[:n]}); err != nil {
			return err
		}
		data = data[n:]
	}

	return nil
}
