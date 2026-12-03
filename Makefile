.PHONY: run up down test build build-services services-up services-down generate-proto

COMPOSE = docker compose -f deploy/compose.yaml
SERVICES_COMPOSE = docker compose -f deploy/compose.services.yaml

run:
	set -a && . deploy/.env && set +a && go run ./cmd/market

up:
	$(COMPOSE) up -d --wait --build

down:
	$(COMPOSE) down

services-up:
	$(SERVICES_COMPOSE) up -d --build

services-down:
	$(SERVICES_COMPOSE) down

test:
	go test ./...
	for service in services/customers services/products services/orders services/backoffice; do (cd $$service && GOWORK=off go test ./...); done
	(cd contracts && GOWORK=off go test ./...)

build:
	go build -trimpath -o bin/market ./cmd/market

build-services:
	for service in services/customers services/products services/orders services/backoffice; do (cd $$service && GOWORK=off go build -trimpath -o ../../bin/$$(basename $$service) ./cmd/$$(basename $$service)); done

generate-proto:
	cd contracts && protoc --go_out=. --go_opt=module=market/contracts --go-grpc_out=. --go-grpc_opt=module=market/contracts proto/customers/v1/customers.proto proto/products/v1/products.proto proto/orders/v1/orders.proto
