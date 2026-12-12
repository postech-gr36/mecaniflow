help:
	@echo "make run        roda a API localmente"
	@echo "make build      compila o binário em bin/"
	@echo "make test       roda os testes"
	@echo "make cover      roda os testes com cobertura"
	@echo "make lint       go fmt + go vet"
	@echo "make vulncheck  roda o govulncheck"
	@echo "make up         sobe a API e o banco com Docker Compose"
	@echo "make down       derruba o ambiente do Docker Compose"
	@echo "make db         sobe só o PostgreSQL"

run:
	go run ./cmd/api

build:
	go build -o bin/mecaniflow ./cmd/api

test:
	go test ./...

cover:
	go test ./... -coverprofile=coverage.out
	go tool cover -func=coverage.out

lint:
	go fmt ./...
	go vet ./...

vulncheck:
	go run golang.org/x/vuln/cmd/govulncheck@latest ./...

up:
	docker compose up --build -d

down:
	docker compose down

db:
	docker compose up -d postgres

.PHONY: help run build test cover lint vulncheck up down db
