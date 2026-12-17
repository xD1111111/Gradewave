# Gradewave

Gradewave веде електронний журнал: зберігає дисципліни, зарахування, оцінки й коментарі та формує звіти.

Стек: Go 1.27.4, Fiber v3, PostgreSQL 18, pgx v5, sqlc v1.31.1 і Goose. Тести написані на Go з пакетом `testing`.

## Запуск

Після копіювання [`.env.example`](.env.example) відкрийте `.env` і замініть пароль PostgreSQL та токен у `AUTH_TOKENS`. Для генерації токена виконайте `openssl rand -hex 32`.

```sh
cp .env.example .env
docker compose up --build -d
curl -fsS http://localhost:8080/api/health
```

Compose генерує Go-код під час збірки образу. API застосовує міграції при запуску; дані PostgreSQL лишаються в томі `pgdata`. Якщо оновлюєте наявну базу, прочитайте розділ про [міграції](docs/schema.md#міграції).

Для запуску без Docker задайте `DATABASE_URL` і `AUTH_TOKENS` у змінних оточення або у файлі `.env`.

```sh
go install github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1
sqlc generate
go run ./cmd/api
```

## Приклад API

У прикладі `$ADMIN_TOKEN` містить токен адміністратора. Для ролей `teacher` і `student` додайте до запису в `AUTH_TOKENS` поле `id` з ID профілю. Після зміни токенів перезапустіть API.

```sh
curl -fsS http://localhost:8080/api/admin/groups \
  -H "Authorization: Bearer $ADMIN_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"code":"ІМ-11"}'
```

## Тести

Профіль `test` запускає інтеграційні тести з `-race` і створює для них тимчасову базу PostgreSQL. Файл `.env` не потрібен.

```sh
docker compose run --build --rm test
docker compose --profile test stop test-db
```

Для тестів без Docker задайте в `TEST_DATABASE_URL` адресу окремої бази. Користувач цієї бази має мати право створювати схеми. Виконайте `sqlc generate`, потім `go test -race ./...`. Окремо тест міграцій можна запустити командою `go test -run '^TestMigrateExistingGrades$' ./internal/app`.

[Схема бази даних](docs/schema.md) · [SQL-звіти](docs/queries.md) · [Методичка](docs/course_work.md)
