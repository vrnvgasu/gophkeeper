# GophKeeper

Клиент-серверный менеджер паролей и приватных данных: надежное хранение
логинов/паролей, текстов, бинарных данных и банковских карт с синхронизацией
между несколькими клиентами одного владельца.

## Архитектура

Слоистая архитектура с внедрением зависимостей через интерфейсы. Транспорт —
**gRPC** (опционально поверх TLS). Приватные данные шифруются на сервере
алгоритмом **AES-256-GCM** перед записью в хранилище, поэтому в базе они лежат
только в зашифрованном виде.

## Модель данных и синхронизация

Каждый секрет получает монотонно растущую версию (`secrets_version_seq`).
Клиент хранит номер последней синхронизации и запрашивает у сервера только
секреты с большей версией (`ListSecrets(since_version)` — серверный стрим).
Удаление выполняется через tombstone (`deleted = true`), что корректно
распространяется на все клиенты.

Бинарные секреты передаются потоково чанками по 64КБ (`UploadSecret` —
клиентский стрим, `DownloadSecret` — серверный), поэтому их размер не ограничен
лимитом gRPC-сообщения. В локальном кеше хранятся только их метаданные;
содержимое скачивается по запросу (`get -o <файл>`).

## Сборка

```sh
make build              # bin/server и bin/gophkeeper
make build-client-all   # кроссплатформенный клиент (linux/darwin/windows)
make cert               # самоподписанный TLS-сертификат в certs/
make generate           # перегенерировать protobuf и моки
```

## Запуск сервера

Серверу необходимы PostgreSQL (`-d`/`DATABASE_DSN`), JWT-секрет
(`--jwt-secret`/`JWT_SECRET`) и ключ шифрования
(`--encryption-key`/`ENCRYPTION_KEY`) — без них сервер не стартует:

```sh
make infra-up
./bin/server \
  -a localhost:3200 \
  -d "postgres://gophkeeper:gophkeeper@localhost:5432/gophkeeper?sslmode=disable" \
  --jwt-secret "your-jwt-secret" \
  --encryption-key "your-encryption-key" \
  --tls-cert certs/server.crt --tls-key certs/server.key
```

Параметры (флаг / переменная окружения): `-a/GRPC_ADDRESS`, `-d/DATABASE_DSN`,
`-l/LOG_LEVEL`, `--jwt-secret/JWT_SECRET`, `--token-ttl/TOKEN_TTL`,
`--encryption-key/ENCRYPTION_KEY`, `--tls-cert/TLS_CERT`, `--tls-key/TLS_KEY`.

## Использование клиента

```sh
# версия и дата сборки
./bin/gophkeeper version

# регистрация и вход
./bin/gophkeeper register -l alice -p secret
./bin/gophkeeper login    -l alice -p secret

# добавление данных всех типов
./bin/gophkeeper add credentials -n github -l alice -p token123 -m "github.com"
./bin/gophkeeper add text        -n note   -t "любой текст"
./bin/gophkeeper add text        -n big    -f ./notes.txt
./bin/gophkeeper add binary      -n key    -f ./id_rsa
./bin/gophkeeper add card        -n visa   --number 4111111111111111 --holder ALICE --expiry 12/29 --cvv 123

# обновление содержимого секрета (поиск по имени или --id)
./bin/gophkeeper update credentials -n github -l alice -p newtoken456
./bin/gophkeeper update text        -n note   -t "новый текст"
./bin/gophkeeper update binary      -n key    -f ./id_rsa_new

# синхронизация, просмотр, удаление
./bin/gophkeeper sync
./bin/gophkeeper list
./bin/gophkeeper get    -n github
./bin/gophkeeper get    -n key -o ./id_rsa_copy   # бинарные данные — потоком с сервера
./bin/gophkeeper delete -n note
```

Клиент хранит адрес сервера, токен доступа и локальный кеш секретов в
`~/.gophkeeper/`. Адрес сервера и путь к TLS-сертификату можно задать в
`~/.gophkeeper/config.json` (`server_address`, `tls_cert`) или через переменные
`GOPHKEEPER_SERVER`, `GOPHKEEPER_TLS_CERT`.

## Тестирование

```sh
make test      # юнит-тесты
make infra-up  # PostgreSQL для e2e-тестов
make test-e2e  # сквозные тесты (нужен PostgreSQL)
make cover     # покрытие (бизнес-логика > 70%; для полного отчета нужен PostgreSQL)
```

В набор входит сквозной (end-to-end) тест `internal/client/commands`,
поднимающий реальный сервер с PostgreSQL и прогоняющий полный пользовательский
сценарий через CLI, включая синхронизацию между двумя клиентами. E2e-тесты
читают строку подключения из `TEST_DATABASE_DSN` и пропускаются, если она не
задана.
