.PHONY: deps build run test test-verbose migrate docker-build docker-up docker-down lint vet format clean dev ci

# Установить зависимости
deps:
	go mod download

# Скомпилировать бинарный файл
build:
	CGO_ENABLED=0 GOOS=linux go build -o subscription-service ./cmd/api

# Запустить приложение
run: build
	./subscription-service

# Запустить unit-тесты
test:
	go test ./internal/...

# Запустить все тесты (включая интеграционные)
test-all:
	go test ./...

# Запустить тесты с подробным выводом
test-verbose:
	go test -v ./internal/...

# Запустить интеграционные тесты (требуют БД)
test-integration:
	go test -v ./test/integration/...

# Запустить миграции в базу данных
migrate:
	psql -h $(DBHOST) -p $(DBPORT) -U $(DBUSER) -d $(DBNAME) < migrations/0000001_init.up.sql

# Построить Docker образ
docker-build:
	docker build -t subscription-service .

# Запустить сервисы Docker Compose
docker-up:
	docker-compose up -d

# Остановить сервисы Docker Compose
docker-down:
	docker-compose down

# Провести статический анализ кода
vet:
	go vet ./...

# Форматировать код
format:
	go fmt ./...

# Удалить бинарные файлы
clean:
	rm -f subscription-service

# Запустить всё для разработки
dev: deps run

# Запустить всё для CI
ci: deps test vet build

# Показать список команд
help:
	@echo "Доступные цели:"
	@echo "  deps            - установить зависимости"
	@echo "  build           - скомпилировать бинарный файл"
	@echo "  run             - запустить приложение"
	@echo "  test            - запустить unit-тесты"
	@echo "  test-all        - запустить все тесты"
	@echo "  test-verbose    - запустить тесты с подробным выводом"
	@echo "  test-integration- запустить интеграционные тесты"
	@echo "  migrate         - запустить миграции БД"
	@echo "  docker-build    - собрать Docker образ"
	@echo "  docker-up       - запустить Docker Compose"
	@echo "  docker-down     - остановить Docker Compose"
	@echo "  vet             - статический анализ"
	@echo "  format          - форматировать код"
	@echo "  clean           - удалить бинарные файлы"
	@echo "  dev             - разработка (deps + run)"
	@echo "  ci              - CI (test + vet + build)"
