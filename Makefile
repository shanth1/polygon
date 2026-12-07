.DEFAULT_GOAL := help

GO ?= go
DOCKER ?= docker
YARN ?= yarn
CORE_DIR := core
WEB_DIR := web
BINARY := bin/polygon
LINUX_BINARY := bin/polygon-linux
CONFIG ?= configs/scenario.example.yaml
PORT ?= 18080
ADDR ?= :$(PORT)
CORE_URL ?= http://localhost:$(PORT)
MODE ?= mock
GOARCH ?= $(shell $(GO) env GOARCH)
CORE_IMAGE ?= polygon-core:latest
NODE_IMAGE ?= polygon-demo-node:latest
CORE_CONTAINER ?= polygon-core

.PHONY: help run web build build-linux test test-race vet check fmt tidy docker-build core-image demo-image docker-run docker-up docker-stop nodes clean

help:
	@printf '%s\n' \
		'Polygon development commands' \
		'' \
		'make run           Run Polygon Core natively in mock mode' \
		'make web           Run Vite with the matching Core proxy' \
		'make build         Build bin/polygon' \
		'make build-linux   Cross-build the Linux Core binary' \
		'make test          Run Core unit and integration tests' \
		'make test-race     Run Core tests with the race detector' \
		'make vet           Run Go static analysis' \
		'make check         Run vet, tests, and build' \
		'make fmt           Format Core Go sources' \
		'make tidy          Tidy Core Go module dependencies' \
		'make docker-build  Build Core and demo node images' \
		'make docker-up     Build images and run Docker mode' \
		'make docker-run    Restart Docker mode using existing images' \
		'make docker-stop   Stop Core and remove Polygon node containers' \
		'make nodes         Show node, container, and IP mapping' \
		'make clean         Remove Polygon binaries' \
		'' \
		'Use the same PORT for Core and Web, for example:' \
		'  make docker-up PORT=18080' \
		'  make web PORT=18080' \
		'Additional overrides: MODE=mock CONFIG=configs/scenario.example.yaml CORE_URL=http://localhost:18080'

run:
	cd $(CORE_DIR) && $(GO) run ./cmd/polygon --mode=$(MODE) --config=../$(CONFIG) --addr=$(ADDR)

web:
	cd $(WEB_DIR) && POLYGON_CORE_URL=$(CORE_URL) $(YARN) dev

build:
	mkdir -p $(dir $(BINARY))
	cd $(CORE_DIR) && $(GO) build -o ../$(BINARY) ./cmd/polygon

build-linux:
	mkdir -p $(dir $(LINUX_BINARY))
	cd $(CORE_DIR) && CGO_ENABLED=0 GOOS=linux GOARCH=$(GOARCH) $(GO) build -o ../$(LINUX_BINARY) ./cmd/polygon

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

docker-build: core-image demo-image

core-image:
	$(DOCKER) build -t $(CORE_IMAGE) .

demo-image:
	$(DOCKER) build -t $(NODE_IMAGE) examples/demo-node

docker-run: docker-stop
	$(DOCKER) run --rm --name $(CORE_CONTAINER) \
		--privileged \
		--pid=host \
		-v /var/run/docker.sock:/var/run/docker.sock \
		-v "$(abspath $(CONFIG)):/etc/polygon/scenario.yaml:ro" \
		-p "$(PORT):8080" \
		$(CORE_IMAGE) --mode=docker --config=/etc/polygon/scenario.yaml --addr=:8080

docker-up: docker-build docker-run

docker-stop:
	@$(DOCKER) rm -f $(CORE_CONTAINER) >/dev/null 2>&1 || true
	@containers=$$($(DOCKER) ps -aq --filter label=io.polygon.managed=true); \
		if [ -n "$$containers" ]; then $(DOCKER) rm -f $$containers >/dev/null; fi

nodes:
	@$(DOCKER) ps --filter label=io.polygon.managed=true --format 'table {{.Label "io.polygon.node"}}\t{{.Names}}\t{{.Label "io.polygon.ip"}}'

clean:
	rm -f $(BINARY) $(LINUX_BINARY)
