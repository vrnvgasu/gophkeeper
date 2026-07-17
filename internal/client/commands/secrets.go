package commands

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"

	"github.com/spf13/cobra"

	"github.com/vrnvgasu/gophKeeper/internal/config"
	models "github.com/vrnvgasu/gophKeeper/internal/model"
)

var errSecretNotFound = errors.New("secret not found in local cache; run `sync`")

func newListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "Показать список секретов из локального кеша",
		RunE: func(_ *cobra.Command, _ []string) error {
			store, _, err := openStore()
			if err != nil {
				return err
			}

			cache, err := store.LoadCache()
			if err != nil {
				return err
			}

			if len(cache) == 0 {
				fmt.Println("секретов нет (выполните `sync`)")

				return nil
			}

			slices.SortFunc(cache, func(a, b models.Secret) int {
				return cmp.Compare(a.ID, b.ID)
			})

			for _, s := range cache {
				meta := ""
				if s.Meta != "" {
					meta = "  meta: " + s.Meta
				}
				fmt.Printf("#%d  %s  [%s]%s\n", s.ID, s.Name, s.Type, meta)
			}

			return nil
		},
	}
}

func newGetCmd() *cobra.Command {
	var (
		name, output string
		id           int64
	)

	cmd := &cobra.Command{
		Use:   "get",
		Short: "Показать содержимое секрета (бинарные данные скачиваются с сервера)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			store, cnf, err := openStore()
			if err != nil {
				return err
			}

			cache, err := store.LoadCache()
			if err != nil {
				return err
			}

			secret, err := findSecret(cache, name, id)
			if err != nil {
				return err
			}

			// Содержимое бинарных секретов не хранится в кеше —
			// скачиваем его с сервера потоком.
			if secret.Type == models.Binary {
				return downloadBinary(cmd, cnf, secret, output)
			}

			fmt.Println(formatSecret(secret))

			return nil
		},
	}

	cmd.Flags().StringVarP(&name, "name", "n", "", "имя секрета")
	cmd.Flags().Int64Var(&id, "id", 0, "идентификатор секрета")
	cmd.Flags().StringVarP(&output, "output", "o", "", "файл для сохранения бинарных данных (по умолчанию stdout)")

	return cmd
}

func downloadBinary(cmd *cobra.Command, cnf *config.ClientCnf, secret *models.Secret, output string) error {
	client, err := requireAuth(cnf)
	if err != nil {
		return err
	}
	defer client.Close()

	ctx, cancel := cmdContext(cmd)
	defer cancel()

	var w io.Writer = os.Stdout
	if output != "" {
		f, err := os.Create(output)
		if err != nil {
			return fmt.Errorf("create file: %w", err)
		}
		defer f.Close()
		w = f
	}

	if err = client.Download(ctx, secret.ID, w); err != nil {
		return err
	}

	if output != "" {
		fmt.Printf("бинарные данные секрета #%d сохранены в %s\n", secret.ID, output)
	}

	return nil
}

func newDeleteCmd() *cobra.Command {
	var (
		name string
		id   int64
	)

	cmd := &cobra.Command{
		Use:   "delete",
		Short: "Удалить секрет на сервере",
		RunE: func(cmd *cobra.Command, _ []string) error {
			store, cnf, err := openStore()
			if err != nil {
				return err
			}

			cache, err := store.LoadCache()
			if err != nil {
				return err
			}

			secret, err := findSecret(cache, name, id)
			if err != nil {
				return err
			}

			client, err := requireAuth(cnf)
			if err != nil {
				return err
			}
			defer client.Close()

			ctx, cancel := cmdContext(cmd)
			defer cancel()

			if err = client.Delete(ctx, secret.ID); err != nil {
				return err
			}

			fmt.Printf("секрет #%d удален (выполните `sync`)\n", secret.ID)

			return nil
		},
	}

	cmd.Flags().StringVarP(&name, "name", "n", "", "имя секрета")
	cmd.Flags().Int64Var(&id, "id", 0, "идентификатор секрета")

	return cmd
}

func findSecret(cache models.SecretList, name string, id int64) (*models.Secret, error) {
	if name == "" && id == 0 {
		return nil, errors.New("укажите --name или --id")
	}

	for i := range cache {
		if (id != 0 && cache[i].ID == id) || (name != "" && cache[i].Name == name) {
			return &cache[i], nil
		}
	}

	return nil, errSecretNotFound
}
