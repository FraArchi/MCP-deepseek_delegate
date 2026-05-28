.PHONY: build test lint install clean

build:
	go build -o bin/deepseek-pp-cli ./cmd/deepseek-pp-cli

test:
	go test ./...

lint:
	golangci-lint run

install:
	go install ./cmd/deepseek-pp-cli

clean:
	rm -rf bin/

build-mcp:
	go build -o bin/deepseek-pp-mcp ./cmd/deepseek-pp-mcp

install-mcp:
	go install ./cmd/deepseek-pp-mcp

build-all: build build-mcp
