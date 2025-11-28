.PHONY: build run test clean docker-up docker-down lint help

# 应用名称
APP_NAME := worker-server
# 主程序入口
MAIN_PATH := ./cmd/worker/main.go
# 二进制输出目录
BIN_DIR := bin
# 配置文件路径
CONFIG_PATH := configs/config.yaml

# 默认目标
.DEFAULT_GOAL := help

## build: 编译项目
build:
	@echo "Building $(APP_NAME)..."
	@mkdir -p $(BIN_DIR)
	@go build -o $(BIN_DIR)/$(APP_NAME) $(MAIN_PATH)
	@go build -o $(BIN_DIR)/test-client ./cmd/test/main.go
	@echo "Build complete: $(BIN_DIR)/$(APP_NAME) and $(BIN_DIR)/test-client"

## build-test: 编译测试客户端
build-test:
	@echo "Building test-client..."
	@go build -o $(BIN_DIR)/test-client ./cmd/test/main.go
	@echo "Build complete: $(BIN_DIR)/test-client"

## run: 运行 Worker 服务
run: build
	@echo "Starting $(APP_NAME)..."
	@./$(BIN_DIR)/$(APP_NAME) -config $(CONFIG_PATH)

## test-task: 投递测试任务
test-task: build
	@echo "Enqueuing test task..."
	@./$(BIN_DIR)/test-client -config $(CONFIG_PATH)

## test: 运行所有测试
test:
	@echo "Running tests..."
	@go test ./... -v -count=1

## test-cover: 运行测试并生成覆盖率报告
test-cover:
	@echo "Running tests with coverage..."
	@go test ./... -coverprofile=coverage.out
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

## clean: 清理编译产物
clean:
	@echo "Cleaning..."
	@rm -rf $(BIN_DIR)
	@rm -f coverage.out coverage.html
	@echo "Clean complete"

## docker-up: 启动 Docker Compose 服务
docker-up:
	@echo "Starting Docker services..."
	@docker-compose up -d
	@echo "Docker services started"

## docker-down: 停止 Docker Compose 服务
docker-down:
	@echo "Stopping Docker services..."
	@docker-compose down
	@echo "Docker services stopped"

## docker-logs: 查看 Docker 日志
docker-logs:
	@docker-compose logs -f

## lint: 运行代码检查
lint:
	@echo "Running linter..."
	@golangci-lint run ./...

## fmt: 格式化代码
fmt:
	@echo "Formatting code..."
	@go fmt ./...

## mod-tidy: 整理依赖
mod-tidy:
	@echo "Tidying modules..."
	@go mod tidy

## help: 显示帮助信息
help:
	@echo "Available commands:"
	@echo ""
	@sed -n 's/^##//p' $(MAKEFILE_LIST) | column -t -s ':' | sed -e 's/^/ /'
