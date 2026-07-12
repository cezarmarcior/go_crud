.PHONY: backend bff frontend dev-backend dev-bff dev-frontend install-frontend postgres

backend:
	cd backend && go run ./cmd/api

bff:
	cd bff && go run ./cmd/server

frontend:
	cd frontend && npm run dev

dev-backend:
	cd backend && cp -n .env.example .env 2>/dev/null || true && go run ./cmd/api

dev-bff:
	cd bff && cp -n .env.example .env 2>/dev/null || true && go run ./cmd/server

dev-frontend:
	cd frontend && npm install && npm run dev

install-frontend:
	cd frontend && npm install

postgres:
	docker compose up -d postgres

build-all:
	cd backend && go build -o bin/api ./cmd/api
	cd bff && go build -o bin/bff ./cmd/server
	cd frontend && npm install && npm run build

swagger:
	cd backend && swag init -g cmd/api/main.go -o docs --parseDependency --parseInternal

test:
	cd backend && go test ./...
	cd bff && go test ./...
