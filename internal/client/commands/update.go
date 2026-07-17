package commands

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	models "github.com/vrnvgasu/gophKeeper/internal/model"
)

func newUpdateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "update",
		Short: "Обновить содержимое существующего секрета",
	}

	cmd.AddCommand(
		newUpdateCredentialsCmd(),
		newUpdateTextCmd(),
		newUpdateBinaryCmd(),
		newUpdateCardCmd(),
	)

	return cmd
}

func newUpdateCredentialsCmd() *cobra.Command {
	var (
		name, meta, login, password string
		id                          int64
	)

	cmd := &cobra.Command{
		Use:   "credentials",
		Short: "Обновить пару логин/пароль",
		RunE: func(cmd *cobra.Command, _ []string) error {
			data, err := encodePayload(CredentialsPayload{Login: login, Password: password})
			if err != nil {
				return err
			}

			return updateSecret(cmd, name, id, models.Credentials, meta, data)
		},
	}

	cmd.Flags().StringVarP(&name, "name", "n", "", "имя секрета")
	cmd.Flags().Int64Var(&id, "id", 0, "идентификатор секрета")
	cmd.Flags().StringVarP(&meta, "meta", "m", "", "метаинформация")
	cmd.Flags().StringVarP(&login, "login", "l", "", "логин")
	cmd.Flags().StringVarP(&password, "password", "p", "", "пароль")
	_ = cmd.MarkFlagRequired("login")
	_ = cmd.MarkFlagRequired("password")

	return cmd
}

func newUpdateTextCmd() *cobra.Command {
	var (
		name, meta, text, file string
		id                     int64
	)

	cmd := &cobra.Command{
		Use:   "text",
		Short: "Обновить произвольный текст (из --text или --file)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			data := []byte(text)
			if file != "" {
				var err error
				if data, err = os.ReadFile(file); err != nil {
					return fmt.Errorf("read file: %w", err)
				}
			}

			return updateSecret(cmd, name, id, models.Text, meta, data)
		},
	}

	cmd.Flags().StringVarP(&name, "name", "n", "", "имя секрета")
	cmd.Flags().Int64Var(&id, "id", 0, "идентификатор секрета")
	cmd.Flags().StringVarP(&meta, "meta", "m", "", "метаинформация")
	cmd.Flags().StringVarP(&text, "text", "t", "", "текст")
	cmd.Flags().StringVarP(&file, "file", "f", "", "путь к текстовому файлу")

	return cmd
}

func newUpdateBinaryCmd() *cobra.Command {
	var (
		name, meta, file string
		id               int64
	)

	cmd := &cobra.Command{
		Use:   "binary",
		Short: "Обновить бинарные данные из файла (потоковая загрузка)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return updateBinary(cmd, name, id, meta, file)
		},
	}

	cmd.Flags().StringVarP(&name, "name", "n", "", "имя секрета")
	cmd.Flags().Int64Var(&id, "id", 0, "идентификатор секрета")
	cmd.Flags().StringVarP(&meta, "meta", "m", "", "метаинформация")
	cmd.Flags().StringVarP(&file, "file", "f", "", "путь к файлу")
	_ = cmd.MarkFlagRequired("file")

	return cmd
}

func newUpdateCardCmd() *cobra.Command {
	var (
		name, meta, number, holder, expiry, cvv string
		id                                      int64
	)

	cmd := &cobra.Command{
		Use:   "card",
		Short: "Обновить данные банковской карты",
		RunE: func(cmd *cobra.Command, _ []string) error {
			data, err := encodePayload(CardPayload{
				Number: number, Holder: holder, Expiry: expiry, CVV: cvv,
			})
			if err != nil {
				return err
			}

			return updateSecret(cmd, name, id, models.Card, meta, data)
		},
	}

	cmd.Flags().StringVarP(&name, "name", "n", "", "имя секрета")
	cmd.Flags().Int64Var(&id, "id", 0, "идентификатор секрета")
	cmd.Flags().StringVarP(&meta, "meta", "m", "", "метаинформация")
	cmd.Flags().StringVar(&number, "number", "", "номер карты")
	cmd.Flags().StringVar(&holder, "holder", "", "держатель карты")
	cmd.Flags().StringVar(&expiry, "expiry", "", "срок действия (MM/YY)")
	cmd.Flags().StringVar(&cvv, "cvv", "", "CVV-код")
	_ = cmd.MarkFlagRequired("number")

	return cmd
}

func updateSecret(cmd *cobra.Command, name string, id int64, secretType models.SecretType, meta string, data []byte) error {
	store, cnf, err := openStore()
	if err != nil {
		return err
	}

	cache, err := store.LoadCache()
	if err != nil {
		return err
	}

	current, err := findSecret(cache, name, id)
	if err != nil {
		return err
	}

	if meta == "" {
		meta = current.Meta
	}

	client, err := requireAuth(cnf)
	if err != nil {
		return err
	}
	defer client.Close()

	ctx, cancel := cmdContext(cmd)
	defer cancel()

	version, err := client.Update(ctx, &models.Secret{
		ID: current.ID, Type: secretType, Name: current.Name, Meta: meta, Data: data,
	})
	if err != nil {
		return err
	}

	fmt.Printf("секрет #%d обновлен: version=%d (выполните `sync`)\n", current.ID, version)

	return nil
}

func updateBinary(cmd *cobra.Command, name string, id int64, meta, file string) error {
	store, _, err := openStore()
	if err != nil {
		return err
	}

	cache, err := store.LoadCache()
	if err != nil {
		return err
	}

	current, err := findSecret(cache, name, id)
	if err != nil {
		return err
	}

	if meta == "" {
		meta = current.Meta
	}

	return uploadBinary(cmd, &models.Secret{
		ID: current.ID, Type: models.Binary, Name: current.Name, Meta: meta,
	}, file)
}
