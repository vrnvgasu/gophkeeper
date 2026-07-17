// Package commands реализует CLI-интерфейс клиента на основе cobra.
package commands

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/spf13/cobra"

	clientgrpc "github.com/vrnvgasu/gophKeeper/internal/client/grpc"
	"github.com/vrnvgasu/gophKeeper/internal/client/local"
	"github.com/vrnvgasu/gophKeeper/internal/config"
)

var errNotAuthenticated = errors.New("not authenticated: run `login` or `register` first")

var buildInfo = struct {
	Version string
	Date    string
}{
	Version: "N/A",
	Date:    "N/A",
}

// SetBuildInfo задает версию и дату сборки клиента.
func SetBuildInfo(version, date string) {
	buildInfo.Version = version
	buildInfo.Date = date
}

// Execute строит корневую команду и запускает CLI.
func Execute() error {
	return NewRootCmd().Execute()
}

// NewRootCmd собирает дерево команд CLI.
func NewRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:           "gophkeeper",
		Short:         "GophKeeper — менеджер паролей и приватных данных",
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	root.AddCommand(
		newRegisterCmd(),
		newLoginCmd(),
		newAddCmd(),
		newUpdateCmd(),
		newListCmd(),
		newGetCmd(),
		newDeleteCmd(),
		newSyncCmd(),
		newVersionCmd(),
	)

	return root
}

func openStore() (*local.Store, *config.ClientCnf, error) {
	store, err := local.NewStore()
	if err != nil {
		return nil, nil, err
	}

	cnf, err := store.LoadConfig()
	if err != nil {
		return nil, nil, err
	}

	return store, cnf, nil
}

func dial(cnf *config.ClientCnf) (*clientgrpc.Client, error) {
	return clientgrpc.New(cnf.ServerAddress, cnf.TLSCert, cnf.Token)
}

func requireAuth(cnf *config.ClientCnf) (*clientgrpc.Client, error) {
	if cnf.Token == "" {
		return nil, errNotAuthenticated
	}

	return dial(cnf)
}

const cmdTimeout = 15 * time.Second

func cmdContext(cmd *cobra.Command) (context.Context, context.CancelFunc) {
	ctx := cmd.Context()
	if ctx == nil {
		ctx = context.Background()
	}

	return context.WithTimeout(ctx, cmdTimeout)
}

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Показать версию и дату сборки клиента",
		RunE: func(cmd *cobra.Command, _ []string) error {
			fmt.Printf("GophKeeper client\nversion: %s\nbuild date: %s\n", buildInfo.Version, buildInfo.Date)

			return nil
		},
	}
}
