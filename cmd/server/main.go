// Command server запускает gRPC-сервер.
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/vrnvgasu/gophKeeper/internal/logger"
	grpcserver "github.com/vrnvgasu/gophKeeper/internal/server/grpc"
	"github.com/vrnvgasu/gophKeeper/internal/service/auth"
	"github.com/vrnvgasu/gophKeeper/internal/service/vault"
	"github.com/vrnvgasu/gophKeeper/pkg/crypto"
	"github.com/vrnvgasu/gophKeeper/pkg/jwt"
)

var (
	buildVersion = "N/A"
	buildDate    = "N/A"
	buildCommit  = "N/A"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cnf := parseFlags()

	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGQUIT)
	defer cancel()

	if err := logger.Initialize(cnf.LogLevel); err != nil {
		return fmt.Errorf("could not initialize logger: %w", err)
	}

	logger.Log.Infof("Build version: %s", buildVersion)
	logger.Log.Infof("Build date: %s", buildDate)
	logger.Log.Infof("Build commit: %s", buildCommit)

	store, closeStorage, err := initStorage(ctx, cnf)
	if err != nil {
		return fmt.Errorf("could not initialize storage: %w", err)
	}
	defer closeStorage()

	cipher, err := crypto.NewCipher(cnf.EncryptionKey)
	if err != nil {
		return fmt.Errorf("could not initialize cipher: %w", err)
	}

	tokens := jwt.NewManager(cnf.JWTSecret, cnf.TokenTTL)
	authSvc := auth.NewService(store, tokens)
	vaultSvc := vault.NewService(store, cipher)

	srv, err := grpcserver.NewServer(authSvc, vaultSvc, tokens, cnf)
	if err != nil {
		return fmt.Errorf("could not create gRPC server: %w", err)
	}

	serverErr := make(chan error, 1)
	go func() {
		logger.Log.Infof("starting gRPC server on: %s", cnf.GRPCAddress)
		if err := srv.Run(); err != nil {
			serverErr <- err
		}
	}()

	select {
	case <-ctx.Done():
		logger.Log.Info("shutting down server")
	case err := <-serverErr:
		return fmt.Errorf("server error: %w", err)
	}

	srv.Stop()

	return nil
}
