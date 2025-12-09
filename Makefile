# -------------------------------------------------------------
# 1. Загрузка переменных из .env
# -------------------------------------------------------------

# Проверяем, существует ли файл .env (чтобы не падать в CI/CD)
ifneq (,$(wildcard .env))
    include .env
    export
endif

# -------------------------------------------------------------
# 2. Команды
# -------------------------------------------------------------

.PHONY: migrate-up migrate-down migrate-create

# Задача: Накатить миграции
migrate-up:
	# Проверка: установлена ли переменная DB_URL
	@if [ -z "$(DB_URL)" ]; then echo "Error: DB_URL is not set in .env"; exit 1; fi
	migrate -path $(MIGRATE_PATH) -database "$(DB_URL)" up

# Задача: Откатить последнюю миграцию
migrate-down:
	@if [ -z "$(DB_URL)" ]; then echo "Error: DB_URL is not set"; exit 1; fi
	migrate -path $(MIGRATE_PATH) -database "$(DB_URL)" down 1

# Задача: Создать новую миграцию
# Пример: make migrate-create name=add_users
migrate-create:
	@if [ -z "$(name)" ]; then echo "Error: name is required (make migrate-create name=...)"; exit 1; fi
	migrate create -ext sql -dir $(MIGRATE_PATH) -seq $(name)