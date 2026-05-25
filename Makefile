# Makefile para xs — multilanguage playground
BINARY     := xs
CMD_PATH   := ./cmd/xs
BUILD_DIR  := ./bin
VERSION    := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS    := -ldflags "-X main.version=$(VERSION) -s -w"

.PHONY: all build run run-py run-go clean test fmt vet install

## all: build el binario (por defecto)
all: build

## build: compila el binario en ./bin/xs
build:
	@mkdir -p $(BUILD_DIR)
	go build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY) $(CMD_PATH)
	@echo "✓ Binario generado en $(BUILD_DIR)/$(BINARY)"

## run: arranca xs en modo JavaScript (por defecto)
run:
	go run $(CMD_PATH)

## run-py: arranca xs en modo Python
run-py:
	go run $(CMD_PATH) --py

## run-go: arranca xs en modo Go
run-go:
	go run $(CMD_PATH) --go

## test: ejecuta los tests
test:
	go test ./... -v -race

## fmt: formatea el código con gofmt
fmt:
	gofmt -w .

## vet: analiza el código con go vet
vet:
	go vet ./...

## install: instala xs en $GOPATH/bin
install:
	go install $(LDFLAGS) $(CMD_PATH)

## clean: elimina los artefactos de build
clean:
	rm -rf $(BUILD_DIR)
	go clean

## help: muestra esta ayuda
help:
	@grep -E '^## ' Makefile | sed 's/## //'
