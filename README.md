# course-go-avito-VityaPain

## Миграции базы данных

В проекте для управления миграциями используется [Goose](https://github.com/pressly/goose).

### Структура миграций

- Все миграции находятся в папке `migrations/`.
- Каждая миграция разделена на две части:
  - `Up` — применяет изменения к базе.
  - `Down` — откатывает изменения.

### Конфигурация

Goose требует указать подключение к базе данных и драйвер. Для удобства используем `.env` файл:

```env
# Конфигурация Goose
GOOSE_DBSTRING=postgres://myuser:mypassword@localhost:5432/test_db
GOOSE_DRIVER=postgres
GOOSE_DIR=./migrations
```

## Тестирование

Запуск всех тестов  
`go test ./...`

Запуск интеграционных тестов  
`go test -tags=integration ./...`

Поиск состояния гонки  
`go test -race ./...`

Поиск flaky-тестов  
`go test -count=100 ./...`

Сгенерировать отчёт о покрытии  
`go test -coverprofile=coverage.out ./...`

И открыть его в браузере  
`go tool cover -html=coverage.out -o coverage.html`
`firefox coverage.html`

Получение покрытия по всему проекту  
`go tool cover -func=coverage.out`
