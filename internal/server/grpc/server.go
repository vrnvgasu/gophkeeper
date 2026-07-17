// Package grpc реализует gRPC-транспорт сервера.
package grpc

import (
	"fmt"
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"

	"github.com/vrnvgasu/gophKeeper/internal/config"
	pb "github.com/vrnvgasu/gophKeeper/internal/proto"
	"github.com/vrnvgasu/gophKeeper/pkg/jwt"
)

type Server struct {
	srv  *grpc.Server
	addr string
}

func NewServer(
	authSvc AuthService,
	vaultSvc VaultService,
	tokens *jwt.Manager,
	cnf *config.ServerCnf,
) (*Server, error) {
	opts := []grpc.ServerOption{
		grpc.ChainUnaryInterceptor(AuthInterceptor(tokens)),
		grpc.ChainStreamInterceptor(AuthStreamInterceptor(tokens)),
	}

	if cnf.TLSCert != "" && cnf.TLSKey != "" {
		creds, err := credentials.NewServerTLSFromFile(cnf.TLSCert, cnf.TLSKey)
		if err != nil {
			return nil, fmt.Errorf("grpc.NewServer TLS: %w", err)
		}
		opts = append(opts, grpc.Creds(creds))
	}

	srv := grpc.NewServer(opts...)
	pb.RegisterAuthServiceServer(srv, NewAuthServer(authSvc))
	pb.RegisterVaultServiceServer(srv, NewVaultServer(vaultSvc))

	return &Server{srv: srv, addr: cnf.GRPCAddress}, nil
}

// Run начинает принимать соединения.
func (s *Server) Run() error {
	listen, err := net.Listen("tcp", s.addr)
	if err != nil {
		return fmt.Errorf("grpc.Server Run Listen: %w", err)
	}

	if err = s.srv.Serve(listen); err != nil {
		return fmt.Errorf("grpc.Server Run Serve: %w", err)
	}

	return nil
}

// Stop корректно останавливает сервер.
func (s *Server) Stop() {
	s.srv.GracefulStop()
}
