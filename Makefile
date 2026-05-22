.PHONY: test test-v build build-notification run run-notification docker-up docker-down lint clean

# запуск всех тестов
test:
	go test ./... -count=1

# тесты с подробным выводом
test-v:
	go test ./... -v -count=1

# тесты с покрытием
test-cover:
	go test ./... -coverprofile=coverage.out
	go tool cover -func=coverage.out

# собрать бинарь
build:
	go build -o bin/quickslot ./cmd/app

build-notification:
	go build -o bin/notification-service ./cmd/notification

# запустить локально
run:
	go run ./cmd/app

run-notification:
	go run ./cmd/notification

# docker
docker-up:
	docker-compose up --build -d

docker-down:
	docker-compose down

# линтер
lint:
	golangci-lint run ./...

# очистка
clean:
	rm -rf bin/ coverage.out
