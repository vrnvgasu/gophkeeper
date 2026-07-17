// Command server запускает gRPC-сервер.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"golang.org/x/sync/errgroup"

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

	if cnf.JWTSecret == "" {
		return errors.New("JWT secret is required: set flag --jwt-secret or env JWT_SECRET")
	}
	if cnf.EncryptionKey == "" {
		return errors.New("encryption key is required: set flag --encryption-key or env ENCRYPTION_KEY")
	}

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

	g, gCtx := errgroup.WithContext(ctx)

	g.Go(func() error {
		logger.Log.Infof("starting gRPC server on: %s", cnf.GRPCAddress)
		if err := srv.Run(); err != nil {
			return fmt.Errorf("server error: %w", err)
		}

		return nil
	})

	g.Go(func() error {
		<-gCtx.Done()
		logger.Log.Info("shutting down server")
		srv.Stop()

		return nil
	})

	return g.Wait()
}
