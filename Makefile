SHELL := /usr/bin/env bash
.SILENT:

SERVICES := currency-api currency-fetcher currency-storage

.PHONY: help build run clean docker-up docker-down tidy

help:
echo "Targets:"
echo "  build        - Build all services"
echo "  run-<svc>    - Run a service (api|fetcher|storage)"
echo "  docker-up    - Start infra via docker-compose"
echo "  docker-down  - Stop infra"
echo "  tidy         - Run go mod tidy for all modules"

build: $(SERVICES:%=build-%)

build-%:
go build -o bin/$* ./services/$*/cmd/$*

run-%:
go run ./services/$*/cmd/$*

tidy:
for d in $(SERVICES); do (cd services/$$d && go mod tidy || true); done

docker-up:
docker compose -f deployments/docker/docker-compose.yml up -d

docker-down:
docker compose -f deployments/docker/docker-compose.yml down

clean:
rm -rf bin dist build
