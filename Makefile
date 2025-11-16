GO          ?= go
GOCTL       ?= $(shell go env GOPATH)/bin/goctl
CUR_DIR     := $(CURDIR)
API_FILE    := $(CUR_DIR)/bookeeping.api
API_OUT     := $(CUR_DIR)
BIN_DIR     := $(CUR_DIR)/bin
BINARY      := $(BIN_DIR)/bookeeping
MODEL_SRC   := $(CUR_DIR)/docs/schema.sql
MODEL_DIR   := $(CUR_DIR)/internal/dao

.PHONY: all generate model build test clean

all: generate model build test

gen: $(API_FILE) $(MODEL_SRC)
	$(GOCTL) api go -api $(API_FILE) -dir $(API_OUT)
	mkdir -p $(MODEL_DIR)
	$(GOCTL) model mysql ddl -src $(MODEL_SRC) -dir $(MODEL_DIR) --style gozero

build: $(BIN_DIR)
	$(GO) build -o $(BINARY) $(CUR_DIR)/bookeeping.go

test:
	$(GO) test ./...

clean:
	rm -rf $(BIN_DIR)

$(BIN_DIR):
	mkdir -p $(BIN_DIR)

