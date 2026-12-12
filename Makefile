BINARY := bin/payments-api

.PHONY: test lint build run up down smoke

test:
	go test -race -count=1 ./...

lint:
	test -z "$$(gofmt -l $$(find . -name '*.go' -not -path './.git/*'))"
	go vet ./...

build:
	mkdir -p bin
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o $(BINARY) ./cmd/api

run:
	go run ./cmd/api

up:
	docker compose up --build -d

down:
	docker compose down

smoke:
	./scripts/smoke-test.sh
