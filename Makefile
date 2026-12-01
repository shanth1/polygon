.DEFAULT_GOAL := help

GO ?= go
CORE_DIR := core
BINARY := bin/polygon
CONFIG ?= configs/scenario.example.yaml
ADDR ?= :8080
MODE ?= mock

.PHONY: help run build test test-race vet check fmt tidy clean

help:
	@printf '%s\n' \
		'Polygon development commands' \
		'' \
		'make run        Run Polygon Core in mock mode' \
		'make build      Build bin/polygon' \
		'make test       Run Core unit and integration tests' \
		'make test-race  Run Core tests with the race detector' \
		'make vet        Run Go static analysis' \
		'make check      Run vet, tests, and build' \
		'make fmt        Format Core Go sources' \
		'make tidy       Tidy Core Go module dependencies' \
		'make clean      Remove the Polygon binary' \
		'' \
		'Overrides: ADDR=:9090 MODE=mock CONFIG=configs/scenario.example.yaml'

run:
	cd $(CORE_DIR) && $(GO) run ./cmd/polygon --mode=$(MODE) --config=../$(CONFIG) --addr=$(ADDR)

build:
	mkdir -p $(dir $(BINARY))
	cd $(CORE_DIR) && $(GO) build -o ../$(BINARY) ./cmd/polygon

test:
	cd $(CORE_DIR) && $(GO) test ./...

test-race:
	cd $(CORE_DIR) && $(GO) test -race ./...

vet:
	cd $(CORE_DIR) && $(GO) vet ./...

check: vet test build

fmt:
	cd $(CORE_DIR) && gofmt -w ./cmd ./internal

tidy:
	cd $(CORE_DIR) && $(GO) mod tidy

clean:
	rm -f $(BINARY)
