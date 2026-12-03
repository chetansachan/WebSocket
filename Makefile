.PHONY: run test tidy migrate-up

run:
	go run ./cmd/api

test:
	go test ./...

tidy:
	go mod tidy

migrate-up:
	psql "$$DATABASE_URL" -f migrations/001_init.sql
