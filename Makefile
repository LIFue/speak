# Speak — 单二进制构建脚本。
# 前端（Vite/React）构建到 web/dist，由 go:embed 内嵌进 Go 二进制。

BINARY   := speak
GO_CMD   := go
NPM      := npm
FRONTEND := frontend
# 显式列出 Go 源码目录，避免 go ./... 扫到 frontend/node_modules 中的第三方 .go 文件。
GO_PKG_DIRS := ./cmd/... ./internal/... ./web/...

.PHONY: all build build-frontend build-binary dev dev-frontend dev-backend run clean fmt test vet help

all: build

## 构建单二进制：先前端再后端
build: build-frontend build-binary

## 仅构建前端到 web/dist
build-frontend:
	cd $(FRONTEND) && $(NPM) install && $(NPM) run build

## 仅编译 Go 二进制（依赖 web/dist 已构建）
build-binary:
	$(GO_CMD) build -o $(BINARY) ./cmd/server

## 构建并运行
run: build
	./$(BINARY)

## 开发模式：分别启动前后端（两个进程，前端热更新）
dev: dev-backend dev-frontend

dev-backend:
	$(GO_CMD) run ./cmd/server

dev-frontend:
	cd $(FRONTEND) && $(NPM) run dev

## 测试 / 检查
test:
	$(GO_CMD) test $(GO_PKG_DIRS)

vet:
	$(GO_CMD) vet $(GO_PKG_DIRS)

fmt:
	$(GO_CMD) fmt $(GO_PKG_DIRS)

## 清理产物
clean:
	rm -f $(BINARY)
	rm -rf $(FRONTEND)/node_modules $(FRONTEND)/dist

help:
	@echo "Targets:"
	@echo "  make build          构建单二进制（前端+后端） -> ./$(BINARY)"
	@echo "  make run            构建并运行"
	@echo "  make dev            同时启动前后端开发服务器（手动分两个终端更佳）"
	@echo "  make dev-frontend   仅启动 Vite 热更新 (http://localhost:5173)"
	@echo "  make dev-backend    仅启动 Go 后端 (http://localhost:8080)"
	@echo "  make test / vet     Go 测试与静态检查"
	@echo "  make clean          清理产物"
