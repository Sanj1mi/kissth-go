BINARY  := kissth
PKG     := ./cmd/kissth
BIN_DIR := bin
PREFIX  ?= $(HOME)/.local
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X main.version=$(VERSION)

.PHONY: all build run test vet fmt check install uninstall clean

all: check build

build:
	go build -trimpath -ldflags '$(LDFLAGS)' -o $(BIN_DIR)/$(BINARY) $(PKG)

run:
	go run $(PKG) daemon

test:
	go test -race ./...

vet:
	go vet ./...

fmt:
	gofmt -s -w .

# fails if anything is not gofmt-ed, vet or tests are broken
check:
	@test -z "$$(gofmt -s -l .)" || (gofmt -s -l . && exit 1)
	$(MAKE) vet
	$(MAKE) test

install: build
	install -Dm755 $(BIN_DIR)/$(BINARY) $(PREFIX)/bin/$(BINARY)

uninstall:
	rm -f $(PREFIX)/bin/$(BINARY)

clean:
	rm -rf $(BIN_DIR) dist coverage.*
