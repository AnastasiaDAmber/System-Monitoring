.PHONY: proto build test clean run-server run-client lint lint-fix fmt vet

# Генерация protobuf кода
proto:
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		proto/stats.proto

# Сборка сервера
build:
	go build -o bin/system-monitoring-daemon ./cmd/daemon

# Сборка клиента
build-client:
	go build -o bin/client ./cmd/client

# Запуск тестов
test:
	go test -v ./...

# Запуск тестов с покрытием
test-coverage:
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

# Запуск тестов с race detector
test-race:
	go test -v -race ./...

# Линтинг
lint:
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run; \
	else \
		echo "golangci-lint not installed. Install it with: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest"; \
		exit 1; \
	fi

# Линтинг с автоисправлением
lint-fix:
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run --fix; \
	else \
		echo "golangci-lint not installed. Install it with: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest"; \
		exit 1; \
	fi

# Форматирование кода
fmt:
	go fmt ./...
	@if command -v gofumpt >/dev/null 2>&1; then \
		gofumpt -w .; \
	fi

# Проверка кода с помощью go vet
vet:
	go vet ./...

# Проверка всех (lint + vet + test)
check: lint vet test

# Очистка
clean:
	rm -rf bin/ coverage.out coverage.html

# Запуск сервера
run-server:
	go run ./cmd/daemon

# Запуск клиента
run-client:
	go run ./cmd/client

# Docker команды
docker-build:
	docker build -t system-monitoring:latest .

docker-run:
	docker run -d --name system-monitoring --privileged -p 50051:50051 \
		-v $(PWD)/config.example.json:/etc/system-monitoring/config.json:ro \
		system-monitoring:latest

docker-stop:
	docker stop system-monitoring
	docker rm system-monitoring

docker-compose-up:
	docker-compose up -d

docker-compose-down:
	docker-compose down

docker-logs:
	docker logs -f system-monitoring-daemon

