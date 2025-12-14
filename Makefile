# Makefile для управления миграциями через Goose

# Подгружаем переменные из .env
ifneq (,$(wildcard .env))
    include .env
    export
endif

# Папка с миграциями
MIGRATIONS_DIR ?= $(GOOSE_DIR)

# Команды Goose
GOOSE_CMD ?= goose

# Применить все миграции
migrate-up:
	@echo "Применяем миграции..."
	@$(GOOSE_CMD) -dir $(MIGRATIONS_DIR) $(GOOSE_DRIVER) "$(GOOSE_DBSTRING)" up

# Откатить последнюю миграцию
migrate-down:
	@echo "Откатываем последнюю миграцию..."
	@$(GOOSE_CMD) -dir $(MIGRATIONS_DIR) $(GOOSE_DRIVER) "$(GOOSE_DBSTRING)" down

# Создать новую миграцию
# Пример: make migrate-create NAME=add_couriers_table
migrate-create:
ifndef NAME
	$(error NAME переменная обязательна, например: make migrate-create NAME=add_couriers_table)
endif
	@echo "Создаём новую миграцию: $(NAME)"
	@$(GOOSE_CMD) -dir $(MIGRATIONS_DIR) create $(NAME) sql
