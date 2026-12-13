.PHONY: run build test clean

run:
	go run ./cmd/server

build:
	go build -o bin/server.exe ./cmd/server

test:
	go test ./tests/... -v

clean:
	go clean
