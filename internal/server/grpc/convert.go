package grpc

import (
	models "github.com/vrnvgasu/gophKeeper/internal/model"
	pb "github.com/vrnvgasu/gophKeeper/internal/proto"
)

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

func ToModel(p *pb.Secret) *models.Secret {
	if p == nil {
		return &models.Secret{}
	}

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

func ToProto(m *models.Secret) *pb.Secret {
	if m == nil {
		return nil
	}

	return &pb.Secret{
		Id:        m.ID,
		Type:      typeToProto[m.Type],
		Name:      m.Name,
		Meta:      m.Meta,
		Data:      m.Data,
		Version:   m.Version,
		Deleted:   m.Deleted,
		UpdatedAt: m.UpdatedAt,
	}
}

func ToProtoList(list models.SecretList) []*pb.Secret {
	out := make([]*pb.Secret, 0, len(list))
	for i := range list {
		out = append(out, ToProto(&list[i]))
	}

	return out
}
