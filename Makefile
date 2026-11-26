APP_NAME := server
BUILD_DIR := bin
MAIN := ./cmd/rest/

.PHONY: build run dev clean tidy test lint

build:
	go build -o $(BUILD_DIR)/$(APP_NAME) $(MAIN)

run: build
	./$(BUILD_DIR)/$(APP_NAME)

dev:
	go run $(MAIN)

clean:
	rm -rf $(BUILD_DIR)

tidy:
	go mod tidy

test:
	go test ./... -v

lint:
	golangci-lint run ./...
