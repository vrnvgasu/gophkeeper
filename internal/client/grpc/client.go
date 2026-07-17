// Package grpc реализует клиент gRPC.
package grpc

import (
	"context"
	"errors"
	"fmt"
	"io"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"

	models "github.com/vrnvgasu/gophKeeper/internal/model"
	pb "github.com/vrnvgasu/gophKeeper/internal/proto"
)

// uploadChunkSize — размер чанка при потоковой загрузке бинарных данных.
const uploadChunkSize = 64 * 1024

// Client — обертка над gRPC-соединением с сервером.
type Client struct {
	conn  *grpc.ClientConn
	auth  pb.AuthServiceClient
	vault pb.VaultServiceClient
	token string
}

var typeToProto = map[models.SecretType]pb.SecretType{
	models.Credentials: pb.SecretType_SECRET_TYPE_CREDENTIALS,
	models.Text:        pb.SecretType_SECRET_TYPE_TEXT,
	models.Binary:      pb.SecretType_SECRET_TYPE_BINARY,
	models.Card:        pb.SecretType_SECRET_TYPE_CARD,
}

var typeFromProto = map[pb.SecretType]models.SecretType{
	pb.SecretType_SECRET_TYPE_CREDENTIALS: models.Credentials,
	pb.SecretType_SECRET_TYPE_TEXT:        models.Text,
	pb.SecretType_SECRET_TYPE_BINARY:      models.Binary,
	pb.SecretType_SECRET_TYPE_CARD:        models.Card,
}

// New создает клиент.
func New(address, tlsCert, token string) (*Client, error) {
	var creds credentials.TransportCredentials
	if tlsCert != "" {
		var err error
		creds, err = credentials.NewClientTLSFromFile(tlsCert, "")
		if err != nil {
			return nil, fmt.Errorf("grpc.New TLS: %w", err)
		}
	} else {
		creds = insecure.NewCredentials()
	}

	conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(creds))
	if err != nil {
		return nil, fmt.Errorf("grpc.New NewClient: %w", err)
	}

	return &Client{
		conn:  conn,
		auth:  pb.NewAuthServiceClient(conn),
		vault: pb.NewVaultServiceClient(conn),
		token: token,
	}, nil
}

// Close закрывает соединение с сервером.
func (c *Client) Close() error {
	return c.conn.Close()
}

// Register регистрирует пользователя и возвращает токен доступа.
func (c *Client) Register(ctx context.Context, login, password string) (string, error) {
	resp, err := c.auth.Register(ctx, &pb.AuthRequest{Login: login, Password: password})
	if err != nil {
		return "", fmt.Errorf("grpc.Register: %w", err)
	}

	return resp.GetToken(), nil
}

// Login аутентифицирует пользователя и возвращает токен доступа.
func (c *Client) Login(ctx context.Context, login, password string) (string, error) {
	resp, err := c.auth.Login(ctx, &pb.AuthRequest{Login: login, Password: password})
	if err != nil {
		return "", fmt.Errorf("grpc.Login: %w", err)
	}

	return resp.GetToken(), nil
}

// Create сохраняет новый секрет и возвращает его ID и версию.
func (c *Client) Create(ctx context.Context, s *models.Secret) (int64, int64, error) {
	resp, err := c.vault.CreateSecret(c.withToken(ctx), &pb.CreateSecretRequest{Secret: toProto(s)})
	if err != nil {
		return 0, 0, fmt.Errorf("grpc.Create: %w", err)
	}

	return resp.GetId(), resp.GetVersion(), nil
}

// Update обновляет секрет и возвращает новую версию.
func (c *Client) Update(ctx context.Context, s *models.Secret) (int64, error) {
	resp, err := c.vault.UpdateSecret(c.withToken(ctx), &pb.UpdateSecretRequest{Secret: toProto(s)})
	if err != nil {
		return 0, fmt.Errorf("grpc.Update: %w", err)
	}

	return resp.GetVersion(), nil
}

// Delete помечает секрет удаленным на сервере.
func (c *Client) Delete(ctx context.Context, id int64) error {
	if _, err := c.vault.DeleteSecret(c.withToken(ctx), &pb.DeleteSecretRequest{Id: id}); err != nil {
		return fmt.Errorf("grpc.Delete: %w", err)
	}

	return nil
}

// List возвращает секреты пользователя с версией больше sinceVersion.
// Секреты приходят серверным стримом; содержимое бинарных секретов сервер
// не включает — его следует получать через Download.
func (c *Client) List(ctx context.Context, sinceVersion int64) (models.SecretList, error) {
	stream, err := c.vault.ListSecrets(c.withToken(ctx), &pb.ListSecretsRequest{SinceVersion: sinceVersion})
	if err != nil {
		return nil, fmt.Errorf("grpc.List: %w", err)
	}

	var list models.SecretList
	for {
		p, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("grpc.List Recv: %w", err)
		}
		list = append(list, *fromProto(p))
	}

	return list, nil
}

// Upload потоково загружает бинарный секрет на сервер чанками из r.
func (c *Client) Upload(ctx context.Context, s *models.Secret, r io.Reader) (int64, int64, error) {
	stream, err := c.vault.UploadSecret(c.withToken(ctx))
	if err != nil {
		return 0, 0, fmt.Errorf("grpc.Upload: %w", err)
	}

	info := &pb.UploadSecretRequest{Payload: &pb.UploadSecretRequest_Info{
		Info: &pb.UploadSecretInfo{
			Id:   s.ID,
			Type: typeToProto[s.Type],
			Name: s.Name,
			Meta: s.Meta,
		},
	}}
	if err = stream.Send(info); err != nil {
		return 0, 0, fmt.Errorf("grpc.Upload Send info: %w", err)
	}

	buf := make([]byte, uploadChunkSize)
	for {
		n, err := r.Read(buf)
		if n > 0 {
			chunk := &pb.UploadSecretRequest{Payload: &pb.UploadSecretRequest_Chunk{Chunk: buf[:n]}}
			if sendErr := stream.Send(chunk); sendErr != nil {
				return 0, 0, fmt.Errorf("grpc.Upload Send chunk: %w", sendErr)
			}
		}
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return 0, 0, fmt.Errorf("grpc.Upload Read: %w", err)
		}
	}

	resp, err := stream.CloseAndRecv()
	if err != nil {
		return 0, 0, fmt.Errorf("grpc.Upload CloseAndRecv: %w", err)
	}

	return resp.GetId(), resp.GetVersion(), nil
}

// Download потоково скачивает расшифрованное содержимое секрета в w.
func (c *Client) Download(ctx context.Context, id int64, w io.Writer) error {
	stream, err := c.vault.DownloadSecret(c.withToken(ctx), &pb.DownloadSecretRequest{Id: id})
	if err != nil {
		return fmt.Errorf("grpc.Download: %w", err)
	}

	for {
		msg, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("grpc.Download Recv: %w", err)
		}
		if _, err = w.Write(msg.GetChunk()); err != nil {
			return fmt.Errorf("grpc.Download Write: %w", err)
		}
	}
}

func (c *Client) withToken(ctx context.Context) context.Context {
	return metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+c.token)
}

func toProto(s *models.Secret) *pb.Secret {
	return &pb.Secret{
		Id:      s.ID,
		Type:    typeToProto[s.Type],
		Name:    s.Name,
		Meta:    s.Meta,
		Data:    s.Data,
		Version: s.Version,
	}
}

func fromProto(p *pb.Secret) *models.Secret {
	return &models.Secret{
		ID:        p.GetId(),
		Type:      typeFromProto[p.GetType()],
		Name:      p.GetName(),
		Meta:      p.GetMeta(),
		Data:      p.GetData(),
		Version:   p.GetVersion(),
		Deleted:   p.GetDeleted(),
		UpdatedAt: p.GetUpdatedAt(),
	}
}
