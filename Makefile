VERSION ?= dev
GOFLAGS ?=

.PHONY: fmt vet test test-race build install docs clean

fmt:
	gofmt -w .

vet:
	go vet ./...

test:
	go test ./...

test-race:
	go test -race ./...

build:
	go build -trimpath -ldflags "-s -w -X main.version=$(VERSION)" -o dist/terraform-provider-aeza .

install:
	go install -trimpath -ldflags "-s -w -X main.version=$(VERSION)" .

docs:
	@echo "Provider documentation is maintained in README.md and docs/."

clean:
	rm -rf dist coverage.out

