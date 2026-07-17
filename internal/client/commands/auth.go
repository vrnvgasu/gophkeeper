package commands

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newRegisterCmd() *cobra.Command {
	var login, password string

	cmd := &cobra.Command{
		Use:   "register",
		Short: "Зарегистрировать нового пользователя",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return authenticate(cmd, login, password, true)
		},
	}

	cmd.Flags().StringVarP(&login, "login", "l", "", "логин пользователя")
	cmd.Flags().StringVarP(&password, "password", "p", "", "пароль пользователя")
	_ = cmd.MarkFlagRequired("login")
	_ = cmd.MarkFlagRequired("password")

	return cmd
}

func newLoginCmd() *cobra.Command {
	var login, password string

	cmd := &cobra.Command{
		Use:   "login",
		Short: "Войти под существующим пользователем",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return authenticate(cmd, login, password, false)
		},
	}

	cmd.Flags().StringVarP(&login, "login", "l", "", "логин пользователя")
	cmd.Flags().StringVarP(&password, "password", "p", "", "пароль пользователя")
	_ = cmd.MarkFlagRequired("login")
	_ = cmd.MarkFlagRequired("password")

	return cmd
}

func authenticate(cmd *cobra.Command, login, password string, register bool) error {
	store, cnf, err := openStore()
	if err != nil {
		return err
	}

	client, err := dial(cnf)
	if err != nil {
		return err
	}
	defer client.Close()

	ctx, cancel := cmdContext(cmd)
	defer cancel()

	var token string
	if register {
		token, err = client.Register(ctx, login, password)
	} else {
		token, err = client.Login(ctx, login, password)
	}
	if err != nil {
		return err
	}

	// Новая учетная запись/сессия — сбрасываем локальный кеш и версию синхронизации.
	cnf.Token = token
	cnf.SyncVersion = 0
	if err = store.SaveConfig(cnf); err != nil {
		return err
	}
	if err = store.SaveCache(nil); err != nil {
		return err
	}

	fmt.Println("успешно, токен сохранен")

	return nil
}
