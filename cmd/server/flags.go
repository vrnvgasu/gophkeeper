package main

import (
	"log"
	"time"

	"github.com/caarlos0/env/v6"
	"github.com/spf13/pflag"

	"github.com/vrnvgasu/gophKeeper/internal/config"
)

func parseFlags() *config.ServerCnf {
	cnf := config.NewServerCnf()

	pflag.StringVarP(&cnf.GRPCAddress, "address", "a", cnf.GRPCAddress, "gRPC address:port to listen on")
	pflag.StringVarP(&cnf.LogLevel, "loglevel", "l", cnf.LogLevel, "log level")
	pflag.StringVarP(&cnf.DatabaseDSN, "database_dsn", "d", cnf.DatabaseDSN, "PostgreSQL DSN (required)")
	pflag.StringVar(&cnf.JWTSecret, "jwt-secret", cnf.JWTSecret, "JWT signing secret")
	pflag.DurationVar(&cnf.TokenTTL, "token-ttl", cnf.TokenTTL, "access token time to live")
	pflag.StringVar(&cnf.EncryptionKey, "encryption-key", cnf.EncryptionKey, "secrets encryption key")
	pflag.StringVar(&cnf.TLSCert, "tls-cert", cnf.TLSCert, "path to TLS certificate")
	pflag.StringVar(&cnf.TLSKey, "tls-key", cnf.TLSKey, "path to TLS private key")
	pflag.Parse()

	if err := env.Parse(cnf); err != nil {
		log.Fatal("error parsing server env: ", err)
	}

	if cnf.TokenTTL == 0 {
		cnf.TokenTTL = 24 * time.Hour
	}

	return cnf
}
