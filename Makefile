.PHONY: build test lint fmt vet clean cover

GO := /usr/local/go/bin/go

build:
	$(GO) build ./...

test:
	$(GO) test ./... -race

cover:
	$(GO) test ./... -coverprofile=coverage.out
	$(GO) tool cover -html=coverage.out -o coverage.html

lint: vet
	$(GO) run golang.org/x/lint/golint@latest ./...

fmt:
	$(GO) fmt ./...

vet:
	$(GO) vet ./...

clean:
	rm -f coverage.out coverage.html
