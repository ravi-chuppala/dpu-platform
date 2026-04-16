SHELL := /bin/bash
GO ?= go
CONTROLLER_GEN ?= $(GO) tool controller-gen

.PHONY: generate
generate:
	$(CONTROLLER_GEN) object paths="./api/..."

.PHONY: manifests
manifests:
	$(CONTROLLER_GEN) crd paths="./api/..." output:crd:artifacts:config=config/crd/bases

.PHONY: test
test:
	$(GO) test ./...

.PHONY: fmt
fmt:
	$(GO) fmt ./...

.PHONY: vet
vet:
	$(GO) vet ./...

.PHONY: build
build:
	$(GO) build -o bin/admission-webhook ./cmd/admission-webhook

.PHONY: all
all: generate manifests fmt vet test

.PHONY: ci
ci: all
	@echo "CI checks passed."

.PHONY: e2e
e2e:
	$(GO) test -tags=e2e ./test/e2e/... -v -timeout=5m
