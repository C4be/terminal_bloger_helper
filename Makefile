BINARY := terminal-bloger-helper
OUTPUT := bin/$(BINARY)
MODULE := github.com/C4be/terminal_bloger_helper
VERSION ?= dev
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
DATE ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS := -X $(MODULE)/internal/buildinfo.Version=$(VERSION) \
	-X $(MODULE)/internal/buildinfo.Commit=$(COMMIT) \
	-X $(MODULE)/internal/buildinfo.Date=$(DATE)

.PHONY: run build test fmt vet check clean

run:
	go run .

build:
	go build -ldflags "$(LDFLAGS)" -o $(OUTPUT) .

test:
	go test ./...

fmt:
	gofmt -w $$(find . -name '*.go' -not -path './vendor/*')

vet:
	go vet ./...

check: fmt test vet

clean:
	$(RM) -r bin dist coverage.out

