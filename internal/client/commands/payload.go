package commands

import (
	"encoding/json"
	"fmt"

	models "github.com/vrnvgasu/gophKeeper/internal/model"
)

// CredentialsPayload — полезная нагрузка секрета типа логин/пароль.
type CredentialsPayload struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

// CardPayload — полезная нагрузка секрета типа банковская карта.
type CardPayload struct {
	Number string `json:"number"`
	Holder string `json:"holder"`
	Expiry string `json:"expiry"`
	CVV    string `json:"cvv"`
}

func encodePayload(v interface{}) ([]byte, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("commands.encodePayload: %w", err)
	}

	return data, nil
}

func formatSecret(s *models.Secret) string {
	head := fmt.Sprintf("#%d  %s  [%s]", s.ID, s.Name, s.Type)
	if s.Meta != "" {
		head += "  meta: " + s.Meta
	}

	switch s.Type {
	case models.Credentials:
		var p CredentialsPayload
		if err := json.Unmarshal(s.Data, &p); err == nil {
			return fmt.Sprintf("%s\n  login:    %s\n  password: %s", head, p.Login, p.Password)
		}
	case models.Card:
		var p CardPayload
		if err := json.Unmarshal(s.Data, &p); err == nil {
			return fmt.Sprintf("%s\n  number: %s\n  holder: %s\n  expiry: %s\n  cvv:    %s",
				head, p.Number, p.Holder, p.Expiry, p.CVV)
		}
	case models.Text:
		return fmt.Sprintf("%s\n  %s", head, string(s.Data))
	case models.Binary:
		return head + "\n  <бинарные данные хранятся на сервере; скачайте: get -o <file>>"
	}

	return head
}
