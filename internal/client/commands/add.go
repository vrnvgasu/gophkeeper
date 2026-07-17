package commands

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	models "github.com/vrnvgasu/gophKeeper/internal/model"
)

func newAddCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "add",
		Short: "Добавить новый секрет",
	}

	cmd.AddCommand(
		newAddCredentialsCmd(),
		newAddTextCmd(),
		newAddBinaryCmd(),
		newAddCardCmd(),
	)

	return cmd
}

func newAddCredentialsCmd() *cobra.Command {
	var name, meta, login, password string

	cmd := &cobra.Command{
		Use:   "credentials",
		Short: "Добавить пару логин/пароль",
		RunE: func(cmd *cobra.Command, _ []string) error {
			data, err := encodePayload(CredentialsPayload{Login: login, Password: password})
			if err != nil {
				return err
			}

			return createSecret(cmd, &models.Secret{
				Type: models.Credentials, Name: name, Meta: meta, Data: data,
			})
		},
	}

	cmd.Flags().StringVarP(&name, "name", "n", "", "имя секрета")
	cmd.Flags().StringVarP(&meta, "meta", "m", "", "метаинформация")
	cmd.Flags().StringVarP(&login, "login", "l", "", "логин")
	cmd.Flags().StringVarP(&password, "password", "p", "", "пароль")
	_ = cmd.MarkFlagRequired("name")
	_ = cmd.MarkFlagRequired("login")
	_ = cmd.MarkFlagRequired("password")

	return cmd
}

func newAddTextCmd() *cobra.Command {
	var name, meta, text, file string

	cmd := &cobra.Command{
		Use:   "text",
		Short: "Добавить произвольный текст (из --text или --file)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			data := []byte(text)
			if file != "" {
				var err error
				if data, err = os.ReadFile(file); err != nil {
					return fmt.Errorf("read file: %w", err)
				}
			}

			return createSecret(cmd, &models.Secret{
				Type: models.Text, Name: name, Meta: meta, Data: data,
			})
		},
	}

	cmd.Flags().StringVarP(&name, "name", "n", "", "имя секрета")
	cmd.Flags().StringVarP(&meta, "meta", "m", "", "метаинформация")
	cmd.Flags().StringVarP(&text, "text", "t", "", "текст")
	cmd.Flags().StringVarP(&file, "file", "f", "", "путь к текстовому файлу")
	_ = cmd.MarkFlagRequired("name")

	return cmd
}

func newAddBinaryCmd() *cobra.Command {
	var name, meta, file string

	cmd := &cobra.Command{
		Use:   "binary",
		Short: "Добавить бинарные данные из файла (потоковая загрузка)",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return uploadBinary(cmd, &models.Secret{
				Type: models.Binary, Name: name, Meta: meta,
			}, file)
		},
	}

	cmd.Flags().StringVarP(&name, "name", "n", "", "имя секрета")
	cmd.Flags().StringVarP(&meta, "meta", "m", "", "метаинформация")
	cmd.Flags().StringVarP(&file, "file", "f", "", "путь к файлу")
	_ = cmd.MarkFlagRequired("name")
	_ = cmd.MarkFlagRequired("file")

	return cmd
}

func newAddCardCmd() *cobra.Command {
	var name, meta, number, holder, expiry, cvv string

	cmd := &cobra.Command{
		Use:   "card",
		Short: "Добавить данные банковской карты",
		RunE: func(cmd *cobra.Command, _ []string) error {
			data, err := encodePayload(CardPayload{
				Number: number, Holder: holder, Expiry: expiry, CVV: cvv,
			})
			if err != nil {
				return err
			}

			return createSecret(cmd, &models.Secret{
				Type: models.Card, Name: name, Meta: meta, Data: data,
			})
		},
	}

	cmd.Flags().StringVarP(&name, "name", "n", "", "имя секрета")
	cmd.Flags().StringVarP(&meta, "meta", "m", "", "метаинформация")
	cmd.Flags().StringVar(&number, "number", "", "номер карты")
	cmd.Flags().StringVar(&holder, "holder", "", "держатель карты")
	cmd.Flags().StringVar(&expiry, "expiry", "", "срок действия (MM/YY)")
	cmd.Flags().StringVar(&cvv, "cvv", "", "CVV-код")
	_ = cmd.MarkFlagRequired("name")
	_ = cmd.MarkFlagRequired("number")

	return cmd
}

func createSecret(cmd *cobra.Command, secret *models.Secret) error {
	_, cnf, err := openStore()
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

	id, version, err := client.Create(ctx, secret)
	if err != nil {
		return err
	}

	fmt.Printf("секрет создан: id=%d version=%d\n", id, version)

	return nil
}

func uploadBinary(cmd *cobra.Command, secret *models.Secret, file string) error {
	_, cnf, err := openStore()
	if err != nil {
		return err
	}

	client, err := requireAuth(cnf)
	if err != nil {
		return err
	}
	defer client.Close()

	f, err := os.Open(file)
	if err != nil {
		return fmt.Errorf("open file: %w", err)
	}
	defer f.Close()

	ctx, cancel := cmdContext(cmd)
	defer cancel()

	id, version, err := client.Upload(ctx, secret, f)
	if err != nil {
		return err
	}

	if secret.ID == 0 {
		fmt.Printf("секрет создан: id=%d version=%d\n", id, version)
	} else {
		fmt.Printf("секрет #%d обновлен: version=%d (выполните `sync`)\n", id, version)
	}

	return nil
}
