.PHONY: build test lint run-example tidy

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOLINT=golangci-lint
GORUN=$(GOCMD) run
GOTIDY=$(GOCMD) mod tidy

# Binary names
BINARY_NAME=example-app
BINARY_UNIX=$(BINARY_NAME)

all: build

build:
	$(GOBUILD) -o ./bin/$(BINARY_NAME) ./cmd/example-app

test:
	$(GOTEST) -v ./...

# Note: Requires golangci-lint to be installed
lint:
	# $(GOLINT) run
	go vet ./...

run-example:
	$(GORUN) ./cmd/example-app

tidy:
	$(GOTIDY)

clean:
	$(GOCLEAN)
	rm -f ./bin/$(BINARY_NAME)

