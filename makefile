GOLANGCI_VERSION = v2.13.2
GO_LINT_TOOLCHAIN = go1.26.12

help:
	@echo "make run        roda a API localmente"
	@echo "make build      compila o binário em bin/"
	@echo "make test       roda os testes"
	@echo "make cover      roda os testes com cobertura"
	@echo "make ci         roda o mesmo pipeline do GitHub (build, lint, testes, vulncheck)"
	@echo "make lint       gofmt + go vet + golangci-lint, igual ao GitHub"
	@echo "make fmt        formata o código com go fmt"
	@echo "make hooks      ativa o pre-commit do repositório"
	@echo "make vulncheck  roda o govulncheck"
	@echo "make up         sobe a API e o banco com Docker Compose"
	@echo "make down       derruba o ambiente do Docker Compose"
	@echo "make db         sobe só o PostgreSQL"
	@echo "make seed       cria o usuário de demonstração (nunca em produção)"

run:
	go run ./cmd/api

build:
	go build -o bin/mecaniflow ./cmd/api

test:
	go test ./...

cover:
	go test ./... -coverprofile=coverage.out
	go tool cover -func=coverage.out

lint: check-fmt vet golangci

fmt:
	go fmt ./...

check-fmt:
	@test -z "$$(gofmt -l .)" || (echo "arquivos sem gofmt:"; gofmt -l .; echo "rode: make fmt"; exit 1)

vet:
	go vet ./...

golangci:
	GOTOOLCHAIN=$(GO_LINT_TOOLCHAIN) go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_VERSION) run

hooks:
	git config core.hooksPath .githooks

vulncheck:
	go run golang.org/x/vuln/cmd/govulncheck@latest ./...

ci: build lint test vulncheck

up:
	docker compose up --build -d

down:
	docker compose down -v

db:
	docker compose up -d postgres

seed:
	go run ./cmd/seed

.PHONY: help run build test cover lint fmt check-fmt vet golangci hooks vulncheck ci up down db seed
