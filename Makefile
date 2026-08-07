.PHONY: all build build-web build-api run clean

BINARY_NAME=./bin/bb-stats
WEB_DIR=web
MAIN_PATH=./cmd/api

all: build

build: build-web build-api

build-web:
	@cd $(WEB_DIR) && npm run build

build-api:
	@go build -o $(BINARY_NAME) $(MAIN_PATH)

run: build
	@./$(BINARY_NAME)

clean:
	@rm -f $(BINARY_NAME)
	@rm -rf $(WEB_DIR)/dist
