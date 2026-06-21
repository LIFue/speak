# Speak — 单二进制构建脚本。
# 前端（Vite/React）构建到 web/dist，由 go:embed 内嵌进 Go 二进制。
#
# 常用命令：
#   make help        查看全部目标
#   make build       构建单二进制（前端+后端） -> ./speak
#   make test        运行测试
#   make package     交叉编译并打包为发布压缩包 -> dist/
#   make docker      构建 Docker 镜像

BINARY       := speak
GO_CMD       := go
NPM          := npm
FRONTEND     := frontend
# 显式列出 Go 源码目录，避免 go ./... 扫到 frontend/node_modules 中的第三方 .go 文件。
GO_PKG_DIRS  := ./cmd/... ./internal/... ./web/...

# 交叉编译 / 打包相关
VERSION      ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
DIST_DIR     := dist
# 目标平台列表：os/arch。可按需增减。
TARGETS      := linux/amd64 linux/arm64 darwin/amd64 darwin/arm64

# Docker 相关
IMAGE        := speak
IMAGE_TAG    ?= latest
# 多架构构建平台（docker buildx），留空则只构建当前架构
DOCKER_PLATFORMS ?=

# CGO：项目依赖 mattn/go-sqlite3，必须启用 CGO 才能编译。
export CGO_ENABLED := 1

.DEFAULT_GOAL := help

.PHONY: help
help: ## 显示所有可用目标
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

# ============================================================
#  依赖
# ============================================================

.PHONY: deps deps-frontend
deps: deps-frontend ## 下载全部依赖（Go + 前端）
	$(GO_CMD) mod download

deps-frontend: ## 安装前端依赖到 frontend/node_modules
	cd $(FRONTEND) && $(NPM) install

# ============================================================
#  构建
# ============================================================

.PHONY: all build build-frontend build-binary run
all: build

build: build-frontend build-binary ## 构建单二进制：先前端再后端 -> ./$(BINARY)

build-frontend: deps-frontend ## 构建前端到 web/dist（产物由 go:embed 内嵌）
	cd $(FRONTEND) && $(NPM) run build

build-binary: ## 编译 Go 二进制（依赖 web/dist 已构建）
	$(GO_CMD) build -trimpath -ldflags "-s -w -X main.version=$(VERSION)" -o $(BINARY) ./cmd/server

run: build ## 构建并运行
	./$(BINARY)

# ============================================================
#  开发模式
# ============================================================

.PHONY: dev dev-frontend dev-backend
dev: dev-backend dev-frontend ## 同时启动前后端开发服务器（手动分两个终端更佳）

dev-backend: ## 仅启动 Go 后端 (http://localhost:8080)
	$(GO_CMD) run ./cmd/server

dev-frontend: ## 仅启动 Vite 热更新 (http://localhost:5173)
	cd $(FRONTEND) && $(NPM) run dev

# ============================================================
#  测试与检查
# ============================================================

.PHONY: test test-verbose vet fmt lint check cover
test: ## 运行 Go 单元 + 集成测试
	$(GO_CMD) test $(GO_PKG_DIRS)

test-verbose: ## 运行测试（带 -v 详细输出）
	$(GO_CMD) test -v $(GO_PKG_DIRS)

cover: ## 运行测试并生成覆盖率报告 (coverage.out / coverage.html)
	$(GO_CMD) test -coverprofile=coverage.out $(GO_PKG_DIRS)
	$(GO_CMD) tool cover -html=coverage.out -o coverage.html
	@echo "覆盖率报告: coverage.html"

vet: ## Go 静态检查
	$(GO_CMD) vet $(GO_PKG_DIRS)

fmt: ## 格式化 Go 源码
	$(GO_CMD) fmt $(GO_PKG_DIRS)

lint-frontend: ## 前端 ESLint 检查
	cd $(FRONTEND) && $(NPM) run lint

check: vet test ## 综合检查：vet + test

# ============================================================
#  打包发布（交叉编译）
# ============================================================
#
# 注意：依赖 CGO（sqlite3），交叉编译需要对应平台的 C 工具链，例如：
#   linux/amd64   -> apt install gcc-x86-64-linux-gnu
#   linux/arm64   -> apt install gcc-aarch64-linux-gnu
#   windows/amd64 -> mingw-w64
# 若本机不便配置交叉工具链，建议直接使用 `make docker` 在容器中构建。
#
# package-all 会对每个目标平台生成：
#   $(DIST_DIR)/$(BINARY)-<version>-<os>-<arch>.tar.gz

.PHONY: package package-all clean-dist
package: build-frontend package-all ## 构建前端并打包全部目标平台到 $(DIST_DIR)/

package-all:
	@mkdir -p $(DIST_DIR)
	@set -e; for target in $(TARGETS); do \
		os=$${target%/*}; \
		arch=$${target#*/}; \
		echo "==> 构建 $$os/$$arch"; \
		$(MAKE) build-cross GOOS=$$os GOARCH=$$arch; \
		case $$os in \
			windows) ext=.exe; archive=zip; ;; \
			*) ext=; archive=tar.gz; ;; \
		esac; \
		out=$(BINARY)-$(VERSION)-$$os-$$arch; \
	 staging=$(DIST_DIR)/.tmp-$$out; \
		rm -rf $$staging; mkdir -p $$staging; \
		cp $(BINARY)$$ext $$staging/$(BINARY)$$ext; \
		cp README.md $$staging/ 2>/dev/null || true; \
		if [ $$archive = zip ]; then \
			( cd $(DIST_DIR) && zip -rq $$out.zip .tmp-$$out ); \
		else \
			tar -czf $(DIST_DIR)/$$out.tar.gz -C $(DIST_DIR) .tmp-$$out; \
		fi; \
		rm -rf $$staging; \
		echo "    生成 $(DIST_DIR)/$$out.$$archive"; \
	done

# 内部目标：单个平台的交叉编译（需要对应 C 工具链）。
.PHONY: build-cross
build-cross:
	@case "$(GOOS)/$(GOARCH)" in \
		linux/amd64)  cc=x86_64-linux-gnu-gcc ;; \
		linux/arm64)  cc=aarch64-linux-gnu-gcc ;; \
		darwin/amd64) cc=x86_64-apple-darwin ;; \
		darwin/arm64) cc=arm64-apple-darwin ;; \
		windows/amd64) cc=x86_64-w64-mingw32-gcc ;; \
		*) cc=cc ;; \
	esac; \
	CC=$$cc GOOS=$(GOOS) GOARCH=$(GOARCH) $(GO_CMD) build \
		-trimpath -ldflags "-s -w -X main.version=$(VERSION)" \
		-o $(BINARY)$(if $(filter windows,$(GOOS)),.exe,) ./cmd/server

clean-dist: ## 清理打包产物
	rm -rf $(DIST_DIR)

# ============================================================
#  Docker
# ============================================================

.PHONY: docker docker-build docker-push docker-run
docker: docker-build ## 构建 Docker 镜像 (speak:latest)

docker-build: ## 构建 Docker 镜像
	@if [ -n "$(DOCKER_PLATFORMS)" ]; then \
		echo "==> 多架构构建: $(DOCKER_PLATFORMS)"; \
		docker buildx build \
			--platform "$(DOCKER_PLATFORMS)" \
			-t $(IMAGE):$(IMAGE_TAG) -t $(IMAGE):$(VERSION) \
			--load .; \
	else \
		echo "==> 单架构构建"; \
		docker build -t $(IMAGE):$(IMAGE_TAG) -t $(IMAGE):$(VERSION) .; \
	fi

docker-push: docker-build ## 推送镜像到 registry（需先 docker login）
	docker push $(IMAGE):$(IMAGE_TAG)
	docker push $(IMAGE):$(VERSION)

docker-run: ## 用 Docker 运行（端口 8080，数据库持久化到 ./data）
	docker run --rm -p 8080:8080 -v $(PWD)/data:/app/data $(IMAGE):$(IMAGE_TAG)

# ============================================================
#  清理
# ============================================================

.PHONY: clean
clean: ## 清理所有构建产物
	rm -f $(BINARY) coverage.out coverage.html
	rm -rf $(DIST_DIR) $(FRONTEND)/node_modules $(FRONTEND)/dist
