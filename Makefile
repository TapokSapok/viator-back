POSTGRES_DSN ?= postgres://postgres:2108@localhost:5432/viator?sslmode=disable

migrate-up:
	goose -dir internal/adapter/postgres/migrations postgres "$(POSTGRES_DSN)" up

migrate-down:
	goose -dir internal/adapter/postgres/migrations postgres "$(POSTGRES_DSN)" down

migrate-status:
	goose -dir internal/adapter/postgres/migrations postgres "$(POSTGRES_DSN)" status

run:
	go run cmd/main.go