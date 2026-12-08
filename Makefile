.PHONY: test test-integration build services-up services-down generate-proto

SERVICES_COMPOSE = docker compose -f deploy/compose.services.yaml
MODULES = shared contracts services/customers services/products services/orders services/backoffice

test:
	set -e; for module in $(MODULES); do (cd $$module && GOWORK=off go test ./...); done

test-integration:
	set -e; for module in shared services/products services/orders; do (cd $$module && GOWORK=off go test -tags=integration -count=1 ./...); done

build:
	mkdir -p bin
	set -e; for service in customers products orders backoffice; do (cd services/$$service && GOWORK=off go build -trimpath -o ../../bin/$$service ./cmd/$$service); done

services-up:
	$(SERVICES_COMPOSE) up -d --wait --build

services-down:
	$(SERVICES_COMPOSE) down

generate-proto:
	cd contracts && protoc --go_out=. --go_opt=module=market/contracts --go-grpc_out=. --go-grpc_opt=module=market/contracts proto/customers/v1/customers.proto proto/products/v1/products.proto proto/orders/v1/orders.proto
