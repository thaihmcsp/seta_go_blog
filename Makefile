SHELL := /bin/bash

tidy:
	go mod tidy

build:
	go build -o bin/api ./cmd/api

run:
	go run ./cmd/api

up:
	docker compose up -d --build

down:
	docker compose down -v

logs:
	docker compose logs -f api

# Use golang-migrate container for SQL migrations
migrate-up:
	docker run --rm --network host -v "$$(pwd)/migrations:/migrations" migrate/migrate:latest \
		-path=/migrations -database "$$(grep -E '^DATABASE_URL=' .env | sed 's/DATABASE_URL=//')" up

migrate-down:
	docker run --rm --network host -v "$$(pwd)/migrations:/migrations" migrate/migrate:latest \
		-path=/migrations -database "$$(grep -E '^DATABASE_URL=' .env | sed 's/DATABASE_URL=//')" down 1
