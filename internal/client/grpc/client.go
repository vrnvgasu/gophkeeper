// Package grpc реализует клиент gRPC.
package grpc

import (
	"context"
	"fmt"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"

	models "github.com/vrnvgasu/gophKeeper/internal/model"
	pb "github.com/vrnvgasu/gophKeeper/internal/proto"
)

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
func (c *Client) List(ctx context.Context, sinceVersion int64) (models.SecretList, error) {
	resp, err := c.vault.ListSecrets(c.withToken(ctx), &pb.ListSecretsRequest{SinceVersion: sinceVersion})
	if err != nil {
		return nil, fmt.Errorf("grpc.List: %w", err)
	}

	list := make(models.SecretList, 0, len(resp.GetSecrets()))
	for _, p := range resp.GetSecrets() {
		list = append(list, *fromProto(p))
	}

	return list, nil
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
