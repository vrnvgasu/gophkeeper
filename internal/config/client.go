package config

// ClientCnf — конфигурация CLI-клиента.
type ClientCnf struct {
	ServerAddress string `env:"GOPHKEEPER_SERVER" json:"server_address"`
	TLSCert       string `env:"GOPHKEEPER_TLS_CERT" json:"tls_cert"`
	Token         string `json:"token"`
	SyncVersion   int64  `json:"sync_version"`
}

func NewClientCnf() *ClientCnf {
	return &ClientCnf{
		ServerAddress: "localhost:3200",
	}
}
