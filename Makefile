.PHONY: build test serve board

build:
	go build -o bin/ledger ./ledger/cli
	go build -o bin/ledgerd ./cmd/ledgerd
	go build -o bin/queuectl ./tools/queuectl

test:
	go test -race ./...

serve: build
	./bin/ledgerd -db ledger/ledger.db

board: build
	./bin/queuectl board

.PHONY: site
site:
	go run ./cmd/site seed
	go run ./cmd/site build
