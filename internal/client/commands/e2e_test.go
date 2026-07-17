package commands

import (
	"context"
	"database/sql"
	"encoding/json"
	"net"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/vrnvgasu/gophKeeper/internal/client/local"
	"github.com/vrnvgasu/gophKeeper/internal/config"
	"github.com/vrnvgasu/gophKeeper/internal/repository/postgres"
	grpcserver "github.com/vrnvgasu/gophKeeper/internal/server/grpc"
	"github.com/vrnvgasu/gophKeeper/internal/service/auth"
	"github.com/vrnvgasu/gophKeeper/internal/service/vault"
	"github.com/vrnvgasu/gophKeeper/pkg/crypto"
	"github.com/vrnvgasu/gophKeeper/pkg/jwt"
)

// Тест пропускается, если не задана переменная окружения TEST_DATABASE_DSN
// (поднять базу: make infra-up).
func startServer(t *testing.T) (string, func()) {
	t.Helper()

	dsn := os.Getenv("TEST_DATABASE_DSN")
	if dsn == "" {
		t.Skip("TEST_DATABASE_DSN not set; e2e test requires PostgreSQL (make infra-up)")
	}

	lis, err := net.Listen("tcp", "localhost:0")
	require.NoError(t, err)
	addr := lis.Addr().String()
	_ = lis.Close()

	storage := postgres.NewStorage()
	require.NoError(t, storage.Start(context.Background(), dsn), "postgres start")
	cleanDB(t, dsn)

	tokens := jwt.NewManager("test-secret", time.Hour)
	cipher, err := crypto.NewCipher("test-encryption")
	require.NoError(t, err)
	authSvc := auth.NewService(storage, tokens)
	vaultSvc := vault.NewService(storage, cipher)

	srv, err := grpcserver.NewServer(authSvc, vaultSvc, tokens, &config.ServerCnf{GRPCAddress: addr})
	require.NoError(t, err)

	go func() { _ = srv.Run() }()
	time.Sleep(150 * time.Millisecond)

	// Нейтрализуем переменные окружения клиента: пользовательские
	t.Setenv("GOPHKEEPER_SERVER", addr)
	t.Setenv("GOPHKEEPER_TLS_CERT", "")

	return addr, func() {
		srv.Stop()
		_ = storage.Stop()
	}
}

func cleanDB(t *testing.T, dsn string) {
	t.Helper()

	db, err := sql.Open("pgx", dsn)
	require.NoError(t, err)
	defer func() { _ = db.Close() }()

	_, err = db.Exec(`TRUNCATE secrets, users RESTART IDENTITY CASCADE`)
	require.NoError(t, err, "truncate")
}

func run(t *testing.T, args ...string) error {
	t.Helper()
	cmd := NewRootCmd()
	cmd.SetArgs(args)

	return cmd.Execute()
}

// TestEndToEnd_FullFlow прогоняет полный пользовательский сценарий через CLI.
func TestEndToEnd_FullFlow(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	addr, stop := startServer(t)
	defer stop()

	// Записываем адрес сервера в конфигурацию клиента.
	store, err := local.NewStore()
	require.NoError(t, err)
	cnf := config.NewClientCnf()
	cnf.ServerAddress = addr
	require.NoError(t, store.SaveConfig(cnf))

	// Регистрация.
	require.NoError(t, run(t, "register", "-l", "alice", "-p", "pass123"))

	// Добавление секретов всех четырех типов.
	steps := [][]string{
		{"add", "credentials", "-n", "site", "-l", "user", "-p", "secret", "-m", "example.com"},
		{"add", "text", "-n", "note", "-t", "hello world"},
		{"add", "card", "-n", "visa", "--number", "4111111111111111", "--holder", "ALICE"},
	}
	for _, s := range steps {
		require.NoError(t, run(t, s...), "%v", s)
	}

	// Бинарный секрет крупнее лимита gRPC-сообщения (~4МБ) —
	// загружается потоком чанками.
	binData := make([]byte, 5<<20)
	for i := range binData {
		binData[i] = byte(i)
	}
	binFile := home + "/data.bin"
	require.NoError(t, os.WriteFile(binFile, binData, 0o600))
	require.NoError(t, run(t, "add", "binary", "-n", "blob", "-f", binFile))

	// Синхронизация — локальный кеш должен получить 4 секрета.
	require.NoError(t, run(t, "sync"))
	cache, err := store.LoadCache()
	require.NoError(t, err)
	require.Len(t, cache, 4)

	// Содержимое бинарного секрета не хранится в кеше — только метаданные.
	blob, err := findSecret(cache, "blob", 0)
	require.NoError(t, err)
	require.Empty(t, blob.Data, "binary content must not be cached")

	// Скачиваем бинарные данные потоком и сверяем побайтово.
	outFile := home + "/data.out"
	require.NoError(t, run(t, "get", "-n", "blob", "-o", outFile))
	got, err := os.ReadFile(outFile)
	require.NoError(t, err)
	require.Equal(t, binData, got, "binary streaming roundtrip failed")

	// Потоковое обновление бинарного секрета и повторное скачивание.
	binData2 := []byte("updated binary payload")
	require.NoError(t, os.WriteFile(binFile, binData2, 0o600))
	require.NoError(t, run(t, "update", "binary", "-n", "blob", "-f", binFile))
	require.NoError(t, run(t, "get", "-n", "blob", "-o", outFile))
	got, err = os.ReadFile(outFile)
	require.NoError(t, err)
	require.Equal(t, binData2, got, "binary update roundtrip failed")

	// Проверяем, что данные учетки расшифровались end-to-end.
	var credID int64
	for _, s := range cache {
		if s.Name == "site" {
			credID = s.ID
			var p CredentialsPayload
			require.NoError(t, json.Unmarshal(s.Data, &p))
			require.Equal(t, "secret", p.Password, "credentials roundtrip failed")
		}
	}
	require.NotZero(t, credID, "credential secret not found in cache")

	// Обновление секрета — после синхронизации кеш должен содержать новые данные.
	require.NoError(t, run(t, "update", "text", "-n", "note", "-t", "updated text"))
	require.NoError(t, run(t, "sync"))
	cache, err = store.LoadCache()
	require.NoError(t, err)
	updated, err := findSecret(cache, "note", 0)
	require.NoError(t, err)
	require.Equal(t, "updated text", string(updated.Data))

	// list, get, delete.
	require.NoError(t, run(t, "list"))
	require.NoError(t, run(t, "get", "-n", "note"))
	require.NoError(t, run(t, "delete", "-n", "note"))

	// Повторная синхронизация — удаленный секрет должен исчезнуть из кеша.
	require.NoError(t, run(t, "sync"))
	cache, err = store.LoadCache()
	require.NoError(t, err)
	require.Len(t, cache, 3, "expected 3 secrets after delete")
}

func TestEndToEnd_SecondClientSees(t *testing.T) {
	addr, stop := startServer(t)
	defer stop()

	// Первый клиент: регистрация и добавление секрета.
	home1 := t.TempDir()
	t.Setenv("HOME", home1)
	seedServerAddr(t, addr)
	require.NoError(t, run(t, "register", "-l", "bob", "-p", "pw"))
	require.NoError(t, run(t, "add", "text", "-n", "shared", "-t", "from client 1"))

	// Второй клиент: вход под тем же пользователем и синхронизация.
	home2 := t.TempDir()
	t.Setenv("HOME", home2)
	seedServerAddr(t, addr)
	require.NoError(t, run(t, "login", "-l", "bob", "-p", "pw"))
	require.NoError(t, run(t, "sync"))

	store, err := local.NewStore()
	require.NoError(t, err)
	cache, err := store.LoadCache()
	require.NoError(t, err)
	require.Len(t, cache, 1, "second client did not see shared secret")
	require.Equal(t, "shared", cache[0].Name)
	require.Equal(t, "from client 1", string(cache[0].Data))
}

func seedServerAddr(t *testing.T, addr string) {
	t.Helper()
	store, err := local.NewStore()
	require.NoError(t, err)
	cnf := config.NewClientCnf()
	cnf.ServerAddress = addr
	require.NoError(t, store.SaveConfig(cnf))
}
