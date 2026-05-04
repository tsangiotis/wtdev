.PHONY: build test lint tidy clean

BINARY := wtdev
PKG    := github.com/tsangiotis/wtdev
VERSION := $(shell git describe --tags --dirty --always 2>/dev/null || echo "dev")

build:
	go build -ldflags "-X $(PKG)/cmd/wtdev.version=$(VERSION)" -o ./bin/$(BINARY) ./cmd/wtdev

test:
	go test ./...

lint:
	go vet ./...
	gofmt -l . | tee /dev/stderr | (! read)

tidy:
	go mod tidy

clean:
	rm -rf ./bin
