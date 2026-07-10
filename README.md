# Subscription Service

REST API для агрегации и управления данными об онлайн-подписках пользователей с возможностью расчёта суммарной стоимости.

## Стек технологий

- **Язык**: Go 1.25+
- **Веб-фреймворк**: Gin
- **База данных**: PostgreSQL (lib/pq)
- **Документация API**: Swagger (gin-swagger)
- **Тестирование**: Go testing + testify
- **Контейнеризация**: Docker + Docker Compose

## Быстрый запуск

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

## Эндпоинты API

| Метод  | Путь                               | Описание                        |
|--------|------------------------------------|---------------------------------|
| POST   | `/api/v1/subscription`             | Создать подписку               |
| GET    | `/api/v1/subscription/:id`         | Получить подписку по ID        |
| PUT    | `/api/v1/subscription/:id`         | Обновить подписку              |
| DELETE | `/api/v1/subscription/:id`         | Удалить подписку               |
| GET    | `/api/v1/subscriptions`            | Список всех подписок           |
| GET    | `/api/v1/subscriptions/total-cost` | Суммарная стоимость за период  |

Swagger-документация: `GET /swagger`

## Тестирование

```bash
make test                # модульные тесты
make test-all            # все тесты
make test-integration    # интеграционные тесты (требуют PostgreSQL)
```

## Docker

```bash
docker-compose up -d
```

## Структура проекта

```
├── cmd/api/main.go          # точка входа
├── internal/
│   ├── config/              # конфигурация
│   ├── domain/              # модели данных
│   ├── handler/             # HTTP-обработчики
│   ├── repository/          # работа с БД
│   ├── routes/              # маршруты
│   └── service/             # бизнес-логика
├── migrations/              # миграции БД
├── test/integration/        # интеграционные тесты
├── docs/                    # swagger-документация
├── Dockerfile               # сборка образа
├── docker-compose.yml       # запуск окружения
├── Makefile                 # команды для сборки и тестов
└── go.mod / go.sum          # зависимости
```

## Архитектурные решения

**Слоистая архитектура** — код разделён на независимые слои:
- `handler` — обработка HTTP-запросов, валидация
- `service` — бизнес-логика
- `repository` — работа с базой данных
- `domain` — модели данных

**Почему так**:
- Каждый слой отвечает только за свою зону ответственности
- Сервисный слой принимает интерфейс, а не конкретную реализацию — это позволяет легко подменять репозиторий в тестах
- При добавлении нового источника данных (например, Redis) нужно поменять только слой repository

**Особенности реализации**:
- `UserID` хранится как `TEXT` — формат UUID, валидация не требуется по ТЗ
- `EndDate` опциональна (nullable) — подписка может быть бессрочной
- В TotalCost используется `COALESCE(SUM(price), 0)` — чтобы при пустом результате возвращался 0, а не NULL
- Фильтр по `service_name` опционален: если передан пустой string, условие игнорируется

## Что можно улучшить

- **Логирование** — добавить структурированное логирование (zerolog / slog)
- **Миграции** — подключить golang-migrate для автоматических миграций при старте
- **Валидация** — проверять формат UUID и дат на уровне handler
- **Обработка ошибок** — централизованный error handler вместо `c.JSON` в каждом методе
- **Health check** — эндпоинт `/health` для проверки состояния сервиса
- **Rate limiting** — ограничение количества запросов
- **CI/CD** — GitHub Actions для автоматического запуска тестов при пуше

## Переменные окружения

| Переменная    | По умолчанию  | Описание          |
|---------------|---------------|-------------------|
| SERVERPORT    | 8080          | Порт сервера      |
| DBHOST        | localhost     | Хост БД           |
| DBPORT        | 5432          | Порт БД           |
| DBUSER        | postgres      | Пользователь БД   |
| DBPASSWORD    | postgres      | Пароль БД         |
| DBNAME        | subscriptions | Название БД       |
| MIGRATIONPATH | ./migrations  | Путь к миграциям  |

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
