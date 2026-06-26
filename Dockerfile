# syntax=docker/dockerfile:1
# Speak — 多阶段构建。
# 依赖 CGO（mattn/go-sqlite3），因此各阶段均启用 CGO 工具链。
#
#   docker build -t speak:latest .
#   docker run --rm -p 8080:8080 -v "$PWD/data:/app/data" speak:latest
#   # 覆盖内置默认配置（可选）：
#   docker run --rm -p 8080:8080 -v "$PWD/config.yaml:/app/config.yaml:ro" -v "$PWD/data:/app/data" speak:latest

########################################
# 阶段 1：构建前端（Vite -> web/dist）
########################################
FROM node:22-alpine AS frontend

WORKDIR /build

# 先复制依赖描述，利用层缓存。
COPY frontend/package.json frontend/package-lock.json* ./
RUN npm ci

# 复制前端源码与 vite 配置，构建产物输出到 /web/dist。
COPY frontend/ ./
# vite.config.ts 中 outDir 为 ../web/dist，WORKDIR 为 /build，故 ../web/dist 解析为 /web/dist，需要其父目录（/）存在。
RUN npm run lint && mkdir -p ../web/dist && npm run build

########################################
# 阶段 2：构建 Go 二进制（内嵌前端）
########################################
FROM golang:1.24-alpine AS backend

# CGO（sqlite3）需要 gcc 与 musl-dev。
RUN apk add --no-cache gcc musl-dev

WORKDIR /src

# 先复制依赖清单，利用层缓存。
COPY go.mod go.sum ./
RUN go mod download

# 复制源码。
COPY cmd/ ./cmd/
COPY internal/ ./internal/
COPY web/web.go ./web/web.go

# 从前端阶段拷贝构建产物，供 go:embed 内嵌。
COPY --from=frontend /web/dist ./web/dist

# 版本号来自 build arg（与 Makefile 一致）。
ARG VERSION=dev
ENV CGO_ENABLED=1 GOOS=linux

RUN go vet ./cmd/... ./internal/... ./web/... \
    && go test ./cmd/... ./internal/... ./web/...

RUN go build -trimpath \
    -ldflags "-s -w -X main.version=${VERSION}" \
    -o /out/speak ./cmd/server

########################################
# 阶段 3：最小运行时镜像
########################################
FROM alpine:3.20

# sqlite3 运行时库 + curl 用于健康检查 + ca-certificates 用于 HTTPS 调用 LLM。
RUN apk add --no-cache sqlite-libs ca-certificates tzdata curl \
    && addgroup -S app && adduser -S app -G app

WORKDIR /app

# 拷贝二进制。
COPY --from=backend /out/speak ./speak

# 内置默认配置：以仓库里的 config.example.yaml 作为镜像内的 /app/config.yaml，
# 使镜像开箱即用；运行时可通过 -v ./config.yaml:/app/config.yaml:ro 覆盖。
COPY config.example.yaml ./config.yaml

# 数据目录（挂载卷以持久化 SQLite）。
RUN mkdir -p /app/data && chown -R app:app /app

USER app

# 运行时配置（可通过 docker run -e 或 compose 覆盖）。
ENV SPEAK_ADDR=:8080 \
    SPEAK_DB=/app/data/speak.db \
    GIN_MODE=release

EXPOSE 8080

# 数据卷：持久化 SQLite。
VOLUME ["/app/data"]

# 健康检查：服务暴露 GET /api/health。
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
    CMD curl -fsS http://127.0.0.1:8080/api/health || exit 1

ENTRYPOINT ["./speak"]
