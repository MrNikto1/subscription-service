# Subscription Service

REST API for aggregating and managing user subscription data with total cost calculations.

## Tech Stack

- **Language**: Go 1.25+
- **Web Framework**: Gin
- **Database**: PostgreSQL (lib/pq)
- **API Documentation**: Swagger (gin-swagger)
- **Testing**: Go testing + testify
- **Containerization**: Docker + Docker Compose

## Quick Start

```bash
git clone <repo-url>
cd subscription-service
```

```bash
go mod download
```

```bash
cp .env.example .env
# или export SERVERPORT=8080 DBHOST=localhost ...
```

```bash
psql -h $DBHOST -p $DBPORT -U $DBUSER -d $DBNAME < migrations/0000001_init.up.sql
```

```bash
make run    # или go run ./cmd/api
```

API доступен на `http://localhost:8080`

## API Endpoints

| Метод  | Путь                               |        Описание               |
|--------|------------------------------------|-------------------------------|
| POST   | `/api/v1/subscription`             | Создать подписку              |
| GET    | `/api/v1/subscription/:id`         | Получить подписку по ID       |
| PUT    | `/api/v1/subscription/:id`         | Обновить подписку             |
| DELETE | `/api/v1/subscription/:id`         | Удалить подписку              |
| GET    | `/api/v1/subscriptions`            | Список всех подписок          |
| GET    | `/api/v1/subscriptions/total-cost` | Суммарная стоимость за период |

Swagger: `GET /swagger`

## Тестирование

```bash
make test                # unit-тесты
make test-all            # все тесты
make test-integration    # интеграционные (требуют PostgreSQL)
```

## Docker

```bash
docker-compose up -d
```

## Структура проекта

```
|- cmd/api/main.go          # точка входа
|- internal/
│   |-- config/              # конфигурация
│   |-- domain/              # модели данных
│   |-- handler/             # HTTP-обработчики
│   |-- repository/          # работа с БД
│   |-- routes/              # маршруты
│   |-- service/             # бизнес-логика
|-- migrations/              # миграции
|-- test/integration/        # интеграционные тесты
|-- docs/                    # swagger
```

## Переменные окружения

| Переменная    | По умолчанию  | Описание         |
|---------------|---------------|------------------|
| SERVERPORT    | 8080          | Порт сервера     |
| DBHOST        | localhost     | Хост БД          |
| DBPORT        | 5432          | Порт БД          |
| DBUSER        | postgres      | Пользователь БД  |
| DBPASSWORD    | postgres      | Пароль БД        |
| DBNAME        | subscriptions | Название БД      |
| MIGRATIONPATH | ./migrations  | Путь к миграциям |

## Пример запроса

```json
POST /api/v1/subscription
{
    "service_name": "Yandex Plus",
    "price": 400,
    "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
    "start_date": "07-2025"
}
```
