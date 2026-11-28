# Cryptocurrency data collector

Микросервисное приложение для сбора и предоставления статистики криптовалют: получает цены из CoinGecko, сохраняет историю в PostgreSQL и передаёт обновления через Kafka.

## Сервисы

- `fetcher` — получение курсов и gRPC-сервис.
- `updater` — чтение обновлений из Kafka и запись в PostgreSQL.
- `server-api` — HTTP API статистики.

Стек: Go, PostgreSQL, Kafka, gRPC, Docker Compose.

## Запуск

Создайте в корне `.env`:

```env
POSTGRES_USER=postgres
POSTGRES_PASSWORD=postgres
POSTGRES_DB=petcrypto
DATABASE_URL=postgres://postgres:postgres@postgres:5432/petcrypto?sslmode=disable
COINGECKO_URL=https://api.coingecko.com/api/v3/simple/price
COINGECKO_INTERVAL=2s
GRPC_PORT=:50051
KAFKA_BROKERS=kafka:9092
KAFKA_GROUP_ID=updater-group
GRPC_SERVER_ADDRESS=fetcher-service:50051
HTTP_PORT=:8080
```

Запустите сервисы: `docker compose up --build -d`.

## API

`GET /stats?currencies=bitcoin,ethereum` возвращает текущую цену, дневные минимум и максимум, а также изменение за час. Swagger: `http://localhost:8080/swagger/index.html`.