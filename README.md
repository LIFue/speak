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

## 功能一览

| 功能 | 说明 |
| --- | --- |
| 模型配置 | 多套配置、OpenAI-compatible / Anthropic、设默认、测试连通性 |
| 英文解析 | 自动识别 word/phrase/sentence，返回音标、释义、例句、难点单词 |
| 中文转英文 | 多种英文表达 + 推荐表达 + 区别说明 |
| 单词排行 | 仅单词计入，按查询次数排序 |
| 历史记录 | 全部查询入库，单词可复用最近一次结果 |
| 主题 | 黑/白双主题，持久化到 localStorage |
