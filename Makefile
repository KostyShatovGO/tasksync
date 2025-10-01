SHELL := pwsh

run:
	go run ./cmd/tasksync

build:
	go build -o bin/tasksync ./cmd/tasksync

test:
	go test ./...

dev-db:
	docker compose up db -d

down:
	docker compose down

compose:
	docker compose up --build
