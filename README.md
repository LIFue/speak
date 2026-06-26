# 英文学习小工具

基于大模型的个人本地英文学习工具：英文单词/短语/句子的结构化学习、中文转英文的多表达翻译、单词查询排行与历史记录。

整个项目是一个 Go 模块，前端（React + Vite）构建后通过 `go:embed` 内嵌进单一可执行文件，**编译产物是一个开箱即用的二进制**。

## 技术栈

- 后端：Go 1.24 + Gin + SQLite
- 前端：React + TypeScript + Vite + Tailwind CSS v4 + TanStack Query
- 大模型接入：OpenAI-compatible（`/v1/chat/completions`）与 Anthropic（`/v1/messages`）
- 前端内嵌：`go:embed`

## 目录结构

```
Speak/                  # 单一 Go 模块（github.com/lifue/Speak）
  cmd/server/           # 启动入口
  internal/
    handler/            # HTTP handler
    service/            # 业务逻辑
    repository/         # SQLite 数据访问
    llm/                # 统一 LLM 接口 + adapter
    model/              # 数据模型
    migration/          # 自动建表迁移
    server/             # 依赖装配与路由（含 SPA 静态托管）
    config/             # 运行时配置加载（config.yaml + 环境变量覆盖）
  web/                  # 内嵌前端产物
    web.go              # //go:embed all:dist + DistFS()
    dist/               # Vite 构建输出（构建后生成，占位 index.html 已提交）
  frontend/             # React 前端源码
    src/
      api/              # 类型定义与 API 客户端
      components/       # 通用组件与结果渲染
      pages/            # 四个页面
      hooks/            # 通用 hook
      theme/            # 主题 Provider
  data/                 # SQLite 数据库（运行时生成）
  doc/                  # 实施方案文档
  Makefile              # 构建 / 开发 / 运行脚本
```

## 快速开始

### 一键构建（推荐）

```bash
make build      # 构建前端到 web/dist，再编译 Go 二进制 -> ./speak
./speak         # 打开 http://localhost:8080
```

生成的 `speak` 是单文件可执行，前端已内嵌，拷贝到任意机器即可运行。

### 开发模式（双进程，前端热更新）

日常开发时分别启动前后端，前端走 Vite 热更新，`/api` 自动代理到后端：

```bash
# 终端 1：后端
make dev-backend        # http://localhost:8080

# 终端 2：前端（热更新）
make dev-frontend       # http://localhost:5173
```

开发时访问 `http://localhost:5173`，前端改动即时生效。

### 配置文件

启动时默认读取项目根目录下的 `config.yaml`（不存在则使用内置默认值）。可复制示例文件后按需修改：

```bash
cp config.example.yaml config.yaml
```

```yaml
server:
  addr: ":8080"          # 监听地址
  db: "data/speak.db"    # SQLite 路径，首次启动自动建表
  cors_origin: "*"       # CORS 来源
  frontend_dir: ""       # 前端磁盘目录（覆盖内嵌资源，本地调试用）
gin_mode: ""             # 空=release；debug 时设为 debug
```

也可用 `-config` 指定其他路径：`./speak -config /etc/speak/config.yaml`。

**配置来源优先级**（高 → 低）：环境变量 > 配置文件 > 内置默认值。即同名环境变量存在且非空时，会覆盖配置文件中的值——因此下方表格中的环境变量依然有效，可在不改配置文件的情况下临时覆盖。

### 运行环境变量

| 变量 | 默认值 | 说明 |
| --- | --- | --- |
| `SPEAK_ADDR` | `:8080` | 监听地址 |
| `SPEAK_DB` | `data/speak.db` | SQLite 路径，首次启动自动建表 |
| `SPEAK_CORS_ORIGIN` | `*` | CORS 来源 |
| `SPEAK_FRONTEND` | （空） | 前端磁盘目录，**设置后覆盖内嵌资源**，便于本地调试前端而无需重新 `go build` |
| `GIN_MODE` | （空=release） | gin 运行模式，调试时设为 `debug` |

## 测试与检查

```bash
make test       # Go 单元 + 集成测试
make vet        # 静态检查
```

## 构建产物管理说明

- `web/dist/` 在 `.gitignore` 中整体忽略，但保留占位的 `web/dist/index.html`。
- 占位文件确保：即便未运行 `npm run build`，`go build` 仍可成功编译（访问时显示“前端尚未构建”提示）。
- `npm run build` 会用真实产物覆盖 `web/dist/`，之后 `go build` 即把真实前端内嵌进去。

## 安全说明

- API Key 保存在本地 SQLite，**接口返回时一律掩码**，不返回明文。
- 后端日志不输出 API Key、Authorization / x-api-key 头。
- 编辑配置时 API Key 留空表示保留原值。

## CI/CD

推送到 `main` 分支时，Gitea 通过 webhook 触发 Jenkins 自动构建 Docker 镜像并推送到私有 registry。**不含自动部署**——镜像推送完成后，需在运行环境手动拉取更新。

整体流程：

```
git push origin main
  → Gitea webhook → Jenkins
  → Dockerfile 内执行 npm lint/build + go vet/test
  → docker buildx build（复用仓库 Dockerfile，默认多平台）→ push hub.lifue.pve/lifue/speak
  → 结束（人工部署）
```

### 前置配置（仅需一次）

#### Jenkins 侧

1. **安装 Gitea 插件**：Manage Jenkins → Plugins → 安装 `Gitea Plugin`，让 Jenkins 能接收 Gitea webhook。

2. **创建凭据**（Manage Jenkins → Credentials）：
   - Docker Registry 凭据：类型 `Username with password`，**ID 填 `hub-lifue-pve-creds`**，值为 `hub.lifue.pve` 的账号密码。
   - Gitea 凭据（可选，用于构建状态回写）：类型 `Username with password` 或 `Secret text`，**ID 填 `gitea-creds`**，值为 Gitea personal access token。

3. **配置 Gitea Server**：Manage Jenkins → System → Gitea，地址填 `https://git.lifue.pve`，选择上面的 `gitea-creds`。

4. **创建 Pipeline 任务**：选 `Pipeline` 类型，定义选 `Pipeline script from SCM`，指向本仓库，Script Path = `Jenkinsfile`；或用 Gitea 插件提供的多分支任务，自动发现 `Jenkinsfile`。

> Jenkins agent 需能执行 `docker` 命令（挂载 `docker.sock` 或安装 docker CLI），并允许运行 `--privileged` 容器以注册 QEMU binfmt。Jenkinsfile 中 `agent any` 假设满足这些条件。

#### Gitea 侧

仓库 Settings → Webhooks → Add Webhook → Gitea：
- **Target URL**：Jenkins 的 webhook 地址（Gitea 插件会在 Jenkins 任务配置页给出，形如 `https://jenkins.lifue.pve/gitea-webhook/post`）。
- **HTTP Method**：`POST`。
- **触发事件**：仅勾选 `Push Events`。
- 勾选 `Active` 后点 `Test Delivery`，确认 Jenkins 收到并返回 200。

### 镜像 tag 规则

每次构建会推送两个 tag（均为多平台清单）：
- `hub.lifue.pve/lifue/speak:latest` —— 永远指向最新 main。
- `hub.lifue.pve/lifue/speak:<version>` —— `<version>` 为 `git describe`（tag 优先，否则 commit hash）。

镜像为多平台清单（linux/amd64 + linux/arm64），`docker pull` 时会自动拉取与宿主架构匹配的那一份，无需手动指定。

### 可选目标平台

默认构建**双平台** `linux/amd64,linux/arm64`，本地与 CI 行为一致。

> 技术约束：`docker buildx` 无法将多平台清单 `--load` 进本地 daemon（本地一次只能持有一个平台），因此多平台只能 `--push` 到 registry；单平台则可正常 `--load` 本地 `docker run`。

**本地（Makefile）**——通过 `PLATFORMS` 控制：

```bash
# 默认双平台：自动转 docker-push（需先 docker login）
make docker

# 仅构建单平台，产物留在本地，可直接 docker run
make docker PLATFORMS=linux/arm64

# 也可单独调用
make docker-build PLATFORMS=linux/amd64   # 单平台 -> 本地
make docker-push                           # 用 PLATFORMS 指定的平台推送
```

跨架构构建（如在 arm64 Mac 上构建 amd64）需要 QEMU 支持，首次执行一次即可：

```bash
docker run --rm --privileged tonistiigi/binfmt --install all
```

**CI（Jenkinsfile）**——手动触发时可在构建参数 `PLATFORMS` 中选择：
- `linux/amd64,linux/arm64`（默认）
- `linux/amd64`
- `linux/arm64`

webhook 自动触发时无构建参数，自动回退为双平台。

### 部署（手动）

镜像推送后，在运行环境更新。仓库内的 `docker-compose.yml` 默认已经引用 `hub.lifue.pve/lifue/speak:latest`：

```bash
docker compose pull
docker compose up -d
```

如需部署指定版本或私有镜像路径，可通过环境变量覆盖：

```bash
VERSION=<version> docker compose up -d
SPEAK_IMAGE=hub.lifue.pve/lifue/speak VERSION=<version> docker compose up -d
```

#### 容器配置与数据持久化

镜像内置一份默认配置 `/app/config.yaml`（由仓库 `config.example.yaml` 生成），**开箱即用**；同时保留两种覆盖方式：

1. **环境变量**（推荐，无需挂载文件）：见[运行环境变量](#运行环境变量)。`docker run -e` 或 compose 的 `environment:` 都可，存在且非空时覆盖配置文件。
2. **挂载自定义配置文件**：将宿主上的 `config.yaml` 以只读卷挂载到 `/app/config.yaml`，覆盖镜像内置默认配置。

```bash
# docker run：挂载自定义配置 + 数据持久化
docker run -d -p 8080:8080 \
  -v "$PWD/config.yaml:/app/config.yaml:ro" \
  -v "$PWD/data:/app/data" \
  hub.lifue.pve/lifue/speak:latest
```

```yaml
# docker-compose.yml：取消注释 volumes 中的挂载行即可
services:
  speak:
    # ...
    volumes:
      - speak-data:/app/data
      - ./config.yaml:/app/config.yaml:ro   # 可选，覆盖默认配置
```

> **注意**：挂载单文件时，宿主路径对应的 `config.yaml` 必须**预先存在**。否则 Docker 会把它当作目录挂载，容器内 `/app/config.yaml` 变成空目录，启动时报 `配置文件不存在` 或解析失败。可先 `cp config.example.yaml config.yaml` 再挂载。

数据持久化（SQLite）通过 `/app/data` 目录挂载，命名卷 `speak-data` 或宿主目录均可。

## 功能一览

| 功能 | 说明 |
| --- | --- |
| 模型配置 | 多套配置、OpenAI-compatible / Anthropic、设默认、测试连通性 |
| 英文解析 | 自动识别 word/phrase/sentence，返回音标、释义、例句、难点单词 |
| 中文转英文 | 多种英文表达 + 推荐表达 + 区别说明 |
| 单词排行 | 仅单词计入，按查询次数排序 |
| 历史记录 | 全部查询入库，单词可复用最近一次结果 |
| 主题 | 黑/白双主题，持久化到 localStorage |
