APP_NAME := server
BUILD_DIR := bin
MAIN := ./cmd/rest/
MIGRATE_MAIN := ./cmd/migrate/
EMULATOR_MAIN := ./cmd/bus_emulator/
WORKER_MAIN := ./cmd/worker/
SWAG_FLAGS := -g internal/router/fiber.go -o docs --parseInternal

.PHONY: build run dev clean tidy test lint migrate-up migrate-down swag emulator worker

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

migrate-up:
	go run $(MIGRATE_MAIN) up

migrate-down:
	go run $(MIGRATE_MAIN) down

# Publishes mock locations to MQTT; VEHICLE_IDS=B1234XYZ,B5678ABC for more buses.
emulator:
	go run $(EMULATOR_MAIN)

# Regenerates docs/ (swagger.json is what Postman imports).
swag:
	swag init $(SWAG_FLAGS)

# Consumes geofence_alerts and logs each alert.
worker:
	go run $(WORKER_MAIN)
