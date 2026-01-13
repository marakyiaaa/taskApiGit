APP_NAME=proj
MAIN_PATH=cmd/api/main.go
BIN_DIR=bin

.PHONY: all build run clean up down restart tidy dev

run:
	@go run $(MAIN_PATH)

build:
	@mkdir -p $(BIN_DIR)
	@go build -o $(BIN_DIR)/$(APP_NAME) $(MAIN_PATH)

clean:
	@rm -rf $(BIN_DIR)

tidy:
	@go mod tidy

up:
	@docker-compose up -d

down:
	@docker-compose down

dev: up run
