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
