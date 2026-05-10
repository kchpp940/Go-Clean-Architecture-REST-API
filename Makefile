.PHONY: migrate migrate_down migrate_up migrate_version migrate_create migrate_lint migrate_lint_strict migrate_status setup-hooks docker prod docker_delve local swaggo test mock-generate mock-verify mock-clean

# ==============================================================================
# Go migrate postgresql

force:
	migrate -database postgres://postgres:postgres@localhost:5432/auth_db?sslmode=disable -path migrations force 1

version:
	migrate -database postgres://postgres:postgres@localhost:5432/auth_db?sslmode=disable -path migrations version

migrate_up:
	migrate -database postgres://postgres:postgres@localhost:5432/auth_db?sslmode=disable -path migrations up 1

migrate_down:
	migrate -database postgres://postgres:postgres@localhost:5432/auth_db?sslmode=disable -path migrations down 1

migrate_create:
	@if [ -z "$(name)" ]; then echo "Usage: make migrate_create name=description"; exit 1; fi
	@timestamp=$$(date +%Y%m%d%H%M%S); \
	migrate create -ext sql -dir migrations -seq -format "20060102150405" $(name)

migrate_lint:
	go run ./cmd/migration-lint/ -strict=false

migrate_lint_strict:
	go run ./cmd/migration-lint/ -strict=true

migrate_status:
	migrate -database postgres://postgres:postgres@localhost:5432/auth_db?sslmode=disable -path migrations version

setup-hooks:
	chmod +x scripts/git/setup-hooks.sh
	./scripts/git/setup-hooks.sh


# ==============================================================================
# Docker compose commands

develop:
	echo "Starting docker environment"
	docker-compose -f docker-compose.dev.yml up --build

docker_delve:
	echo "Starting docker debug environment"
	docker-compose -f docker-compose.delve.yml up --build

prod:
	echo "Starting docker prod environment"
	docker-compose -f docker-compose.prod.yml up --build

local:
	echo "Starting local environment"
	docker-compose -f docker-compose.local.yml up --build


# ==============================================================================
# Tools commands

run-linter:
	echo "Starting linters"
	golangci-lint run ./...

swaggo:
	echo "Starting swagger generating"
	swag init -g **/**/*.go


# ==============================================================================
# Mock Generation and Verification

MOCK_DIRS := \
	./internal/auth \
	./internal/news \
	./internal/comments \
	./internal/session

mock-generate:
	@echo "Generating mocks for all modules..."
	@./scripts/mock-generate.sh

mock-verify:
	@echo "Verifying mock files consistency..."
	@./scripts/mock-verify.sh

mock-clean:
	@echo "Cleaning all generated mock files..."
	@for dir in $(MOCK_DIRS); do \
		mock_subdir="$$dir/mock"; \
		if [ -d "$$mock_subdir" ]; then \
			echo "Cleaning: $$mock_subdir"; \
			rm -f "$$mock_subdir"/*_mock.go; \
		fi; \
	done
	@echo "Mock files cleaned successfully."


# ==============================================================================
# Main

run:
	go run ./cmd/api/main.go

build:
	go build ./cmd/api/main.go

test:
	go test -cover ./...


# ==============================================================================
# Modules support

deps-reset:
	git checkout -- go.mod
	go mod tidy
	go mod vendor

tidy:
	go mod tidy
	go mod vendor

deps-upgrade:
	# go get $(go list -f '{{if not (or .Main .Indirect)}}{{.Path}}{{end}}' -m all)
	go get -u -t -d -v ./...
	go mod tidy
	go mod vendor

deps-cleancache:
	go clean -modcache


# ==============================================================================
# Docker support

FILES := $(shell docker ps -aq)

down-local:
	docker stop $(FILES)
	docker rm $(FILES)

clean:
	docker system prune -f

logs-local:
	docker logs -f $(FILES)