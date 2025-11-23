.PHONY: build run stop clean test

build:
	docker-compose build

run:
	docker-compose up

stop:
	docker-compose down

clean:
	docker-compose down -v

test:
	go test -v ./...

lint:
	golangci-lint run

dev:
	go run cmd/server/main.go
