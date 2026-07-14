package grpc

import (
	"testing"

	"github.com/stretchr/testify/require"

	models "github.com/vrnvgasu/gophKeeper/internal/model"
	pb "github.com/vrnvgasu/gophKeeper/internal/proto"
)

func TestToFromProto(t *testing.T) {
	t.Parallel()

	in := &models.Secret{ID: 1, Type: models.Card, Name: "n", Meta: "m", Data: []byte("d"), Version: 4}

	p := toProto(in)
	require.Equal(t, pb.SecretType_SECRET_TYPE_CARD, p.GetType())
	require.Equal(t, "n", p.GetName())

	back := fromProto(p)
	require.Equal(t, models.Card, back.Type)
	require.Equal(t, []byte("d"), back.Data)
	require.Equal(t, int64(4), back.Version)
}

func TestNew_InsecureAndClose(t *testing.T) {
	t.Parallel()

	c, err := New("localhost:65000", "", "token")
	require.NoError(t, err)
	require.NoError(t, c.Close())
}

func TestNew_BadTLSCert(t *testing.T) {
	t.Parallel()

	_, err := New("localhost:1", "/no/such/cert.pem", "")
	require.Error(t, err, "expected error for missing TLS cert")
}
