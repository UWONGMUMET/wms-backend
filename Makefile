include .env

.PHONY: run build test migrate docker-up docker-down

run:
	go run cmd/api/main.go

build:
	go build -o bin/wms-api cmd/api/main.go

test:
	go test ./... -v -cover

fmt:
	gofmt -s -w .

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

docker-logs:
	docker-compose logs -f

DB_URL=postgresql://$(DB_USER):$(DB_PASSWORD)@localhost:$(DB_PORT)/$(DB_NAME)?sslmode=disable

migrate-up:
	migrate -path migrations -database "${DB_URL}" up

migrate-down:
	migrate -path migrations -database "${DB_URL}" down