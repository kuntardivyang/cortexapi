.PHONY: dev build test lint bench clean

dev:
	go run ./cmd/cortexapi

build:
	CGO_ENABLED=0 go build -o bin/cortexapi ./cmd/cortexapi

test:
	go test ./... -v -count=1

lint:
	golangci-lint run ./...

bench:
	go test ./... -bench=. -benchmem

clean:
	rm -rf bin/ data/

docker-build:
	docker build -t cortexapi:latest .

docker-up:
	docker compose up -d

docker-down:
	docker compose down
