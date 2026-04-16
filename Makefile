.PHONY: build run test test-unit test-integration lint docker-up docker-down clean tidy

APP_NAME := company-service
MAIN_PKG := ./cmd/server

tidy:
	go mod tidy

build: tidy
	go build -o bin/$(APP_NAME) $(MAIN_PKG)

run: build
	./bin/$(APP_NAME) -config config.yaml

test-unit:
	go test ./internal/domain/... -v -race -count=1

test-integration: test-db-up
	@echo "Waiting for test database..."
	@sleep 3
	TEST_DATABASE_URL="postgres://postgres:postgres@localhost:5433/companydb_test?sslmode=disable" \
		go test ./internal/handler/... -v -race -count=1 -tags=integration
	$(MAKE) test-db-down

test: test-unit test-integration

test-db-up:
	docker compose -f docker-compose.test.yml up -d
	@echo "Waiting for database to be ready..."
	@sleep 3

test-db-down:
	docker compose -f docker-compose.test.yml down -v

lint:
	golangci-lint run ./...

docker-up:
	docker compose up --build -d

docker-down:
	docker compose down -v

clean:
	rm -rf bin/
