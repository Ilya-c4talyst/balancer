.PHONY: build backend1 backend2 balancer test

build:
	go build ./...

backend1:
	go run ./cmd/testbackend -port=8082

backend2:
	go run ./cmd/testbackend -port=8083

balancer:
	BACKENDS=http://localhost:8082,http://localhost:8083 go run ./cmd/server

test:
	go test ./... -v -count=1

test-race:
	go test -race ./... -count=1
