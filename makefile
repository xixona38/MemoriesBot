-include .env
export

DB_URL := postgres://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@localhost:$(POSTGRES_PORT)/$(POSTGRES_DB)?sslmode=disable

.PHONY: run up down migrate-up migrate-down

run:
	@go run cmd/bot/main.go

up:
	@docker compose up -d

down:
	@docker compose down

migrate-up:
	@migrate -path ./migrations -database "$(DB_URL)" up

migrate-down:
	@migrate -path ./migrations -database	"$(DB_URL)" down 1