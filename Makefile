.PHONY: api build-api cli all install infra stop restart test up down

infra:
	docker compose up -d

build-api:
	cd api && go build -o ../cobre-api ./cmd

api: build-api
	AWS_ACCESS_KEY_ID=test \
	AWS_SECRET_ACCESS_KEY=test \
	AWS_DEFAULT_REGION=us-east-1 \
	AWS_ENDPOINT_URL=http://localhost:4566 \
	./cobre-api &

cli:
	cd cli && go build -o ../cobre ./cmd

all: cli api

stop:
	pkill -9 cobre-api || true

restart: stop cli api

test:
	cd api && go test ./...

install:
	cd cli && go build -o $(shell go env GOPATH)/bin/cobre-cli ./cmd

up: install
	docker compose up --build -d

down:
	docker compose down
