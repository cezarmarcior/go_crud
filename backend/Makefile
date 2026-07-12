.PHONY: run build swagger test tidy

run:
	go run ./cmd/api

build:
	go build -o bin/api ./cmd/api

swagger:
	swag init -g cmd/api/main.go -o docs --parseDependency --parseInternal

test:
	go test ./...

tidy:
	go mod tidy
