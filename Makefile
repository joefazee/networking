.DEFAULT_GOAL := help

.PHONY: help build test vet fmt check \
	run-address run-stream \
	run-server run-client \
	run-file-server run-file-client \
	run-udp-server run-udp-client \
	run-netrpc-server run-netrpc-client \
	clean

help: ## Show the available targets
	@awk 'BEGIN {FS = ":.*## "} /^[a-zA-Z_-]+:.*## / {printf "  %-20s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build every program into bin/
	go build -o bin/ ./cmd/...

test: ## Run the tests
	go test ./...

vet: ## Run go vet
	go vet ./...

fmt: ## Format the Go code
	gofmt -w cmd internal

check: vet test ## Run go vet and the tests

run-address: ## Join and split a host and port (no server needed)
	go run ./cmd/address

run-stream: ## Show that one write is not one read on a byte stream (no server needed)
	go run ./cmd/stream

run-server: ## Start the RPC server on TCP 127.0.0.1:9000
	go run ./cmd/server

run-client: ## Call the RPC server with the RPC client
	go run ./cmd/client

run-file-server: ## Wait on TCP 127.0.0.1:9000 for one file and save it as go-logo-from-server.png
	go run ./cmd/file-server

run-file-client: ## Send go-logo.png to the file server
	go run ./cmd/file-client

run-udp-server: ## Start the UDP calculator on 127.0.0.1:9001
	go run ./cmd/udp-server

run-udp-client: ## Send two calculations to the UDP calculator
	go run ./cmd/udp-client

run-netrpc-server: ## Start the net/rpc server on TCP 127.0.0.1:9002
	go run ./cmd/netrpc-server

run-netrpc-client: ## Call Math.Add on the net/rpc server
	go run ./cmd/netrpc-client

clean: ## Remove built programs and the received file
	rm -rf bin go-logo-from-server.png
