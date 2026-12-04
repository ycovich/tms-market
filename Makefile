.PHONY: run up down test build

COMPOSE = docker compose -f deploy/compose.yaml

run:
	set -a && . deploy/.env && set +a && go run ./cmd/market

up:
	$(COMPOSE) up -d --wait --build

down:
	$(COMPOSE) down

test:
	go test ./...

build:
	go build -trimpath -o bin/market ./cmd/market
