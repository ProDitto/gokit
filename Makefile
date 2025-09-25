.PHONY: all build clean test lint run-example tidy

GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
# GOLINT=golangci-lint run
GOLINT=$(GOCMD) vet
GORUN=$(GOCMD) run
GOTIDY=$(GOCMD) mod tidy
BINARY_NAME=example-app
BINARY_UNIX=$(BINARY_NAME)

all: build

build:
	$(GOBUILD) -o bin/$(BINARY_NAME) -v cmd/example-app/main.go

test:
	$(GOTEST) -v ./...

lint:
	$(GOLINT) ./...

run-example:
	$(GORUN) cmd/example-app/main.go

tidy:
	$(GOTIDY)

clean:
	$(GOCLEAN) -testcache
	rm -f bin/$(BINARY_UNIX)

