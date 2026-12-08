-include .env
export

COMPOSE = docker compose

.PHONY: run build up down reset restart logs psql redis-cli migrate-up migrate-down migrate-create sqlc

run:
	go run ./cmd/api
build:
	go build -o ./bin/api ./cmd/api
up:
	$(COMPOSE) up -d --wait
down:
	$(COMPOSE) down
reset:
	$(COMPOSE) down -v
restart:
	$(COMPOSE) restart
logs:
	$(COMPOSE) logs -f
psql:
	$(COMPOSE) exec postgres psql -U $(POSTGRES_USER) -d $(POSTGRES_DB)
redis-cli:
	$(COMPOSE) exec redis redis-cli
migrate-up:
	migrate -path migrations -database "$(DATABASE_URL)" up
migrate-down:
	migrate -path migrations -database "$(DATABASE_URL)" down 1
migrate-create:
	@test -n "$(strip $(name))" || (echo "Error: name is required. Usage: make migrate-create name=..." && exit 1)
	migrate create -ext sql -dir migrations -seq $(name)
migrate-version:
	migrate -path migrations -database "$(DATABASE_URL)" version
sqlc:
	sqlc generate
	