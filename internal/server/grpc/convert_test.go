package grpc

import (
	"testing"

	"github.com/stretchr/testify/require"

	models "github.com/vrnvgasu/gophKeeper/internal/model"
	pb "github.com/vrnvgasu/gophKeeper/internal/proto"
)

func TestConvertRoundTrip(t *testing.T) {
	t.Parallel()

	in := &models.Secret{
		ID: 5, Type: models.Card, Name: "visa", Meta: "bank",
		Data: []byte{1, 2, 3}, Version: 9, Deleted: true, UpdatedAt: 100,
	}

	got := ToModel(ToProto(in))

	require.Equal(t, in, got, "roundtrip mismatch")
}

func TestToModel_Nil(t *testing.T) {
	t.Parallel()

	require.NotNil(t, ToModel(nil), "ToModel(nil) should return empty struct, not nil")
}

func TestToProtoList(t *testing.T) {
	t.Parallel()

	list := models.SecretList{{ID: 1, Type: models.Text}, {ID: 2, Type: models.Binary}}
	out := ToProtoList(list)
	require.Len(t, out, 2)
	require.Equal(t, int64(1), out[0].GetId())
	require.Equal(t, pb.SecretType_SECRET_TYPE_BINARY, out[1].GetType())
}
