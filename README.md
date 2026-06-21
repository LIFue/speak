# 英文学习小工具

基于大模型的个人本地英文学习工具：英文单词/短语/句子的结构化学习、中文转英文的多表达翻译、单词查询排行与历史记录。

## 技术栈

- 后端：Go 1.24 + Gin + SQLite
- 前端：React + TypeScript + Vite + Tailwind CSS v4 + TanStack Query
- 大模型接入：OpenAI-compatible（`/v1/chat/completions`）与 Anthropic（`/v1/messages`）

## 目录结构

```
backend/                # Go 后端
  cmd/server/           # 启动入口
  internal/
    handler/            # HTTP handler
    service/            # 业务逻辑
    repository/         # SQLite 数据访问
    llm/                # 统一 LLM 接口 + adapter
    model/              # 数据模型
    migration/          # 自动建表迁移
    server/             # 依赖装配与路由
  data/                 # SQLite 数据库（运行时生成）
frontend/               # React 前端
  src/
    api/                # 类型定义与 API 客户端
    components/         # 通用组件与结果渲染
    pages/              # 四个页面
    hooks/              # 通用 hook
    theme/              # 主题 Provider
doc/                    # 实施方案文档
```

## 本地启动

### 1. 启动后端

```bash
cd backend
go run ./cmd/server
```

- 默认监听 `http://localhost:8080`
- SQLite 默认位于 `backend/data/speak.db`，首次启动自动建表
- 可用环境变量覆盖：
  - `SPEAK_ADDR` 监听地址（默认 `:8080`）
  - `SPEAK_DB` 数据库路径（默认 `data/speak.db`）
  - `SPEAK_CORS_ORIGIN` CORS 来源（默认 `*`）
  - `SPEAK_FRONTEND` 前端构建产物目录（可选，用于后端托管 SPA）

### 2. 启动前端

```bash
cd frontend
npm install
npm run dev
```

- 默认监听 `http://localhost:5173`
- 开发模式下 `/api` 自动代理到后端 `http://localhost:8080`

### 3. 使用流程

1. 打开前端，进入「模型配置」页，新增一套模型配置（填写 Base URL、Model、API Key），设为默认并点击「测试配置」。
2. 进入「英文解析」页，输入单词（如 `apple`）、短语（如 `make up`）或句子，查看结构化结果。
3. 短语/句子结果中的「难点单词」可点击，在侧栏查看该词详情。
4. 进入「中文转英文」页，输入中文，获取多种英文表达及区别说明。
5. 「单词排行」页展示查询次数最多的单词，可点击进入详情。

## 测试与构建

```bash
# 后端测试（单元 + 集成）
cd backend && go test ./...

# 前端构建
cd frontend && npm run build
```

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
