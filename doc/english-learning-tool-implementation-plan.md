# 英文学习小工具实施方案

## 1. 项目目标

实现一个个人本地使用的英文学习小工具，用于英文单词、短语、句子的结构化学习，以及中文到英文的多表达翻译。核心能力由大模型提供，系统支持通过 API Key 和 Base URL 接入 OpenAI-compatible 与 Anthropic 两类模型服务。

v1 聚焦个人本地或可信内网使用，不包含登录、多用户隔离、权限系统和流式输出。

## 2. 技术栈

| 模块 | 技术 |
| --- | --- |
| 后端 | Go 1.24 + Gin |
| 数据库 | SQLite |
| 前端 | React + TypeScript + Vite |
| 样式 | Tailwind CSS |
| 请求状态 | TanStack Query |
| 大模型接入 | OpenAI-compatible API、Anthropic Messages API |

推荐项目结构：

```text
backend/
frontend/
output/doc/
```

后端采用清晰分层：

```text
handler/
service/
repository/
llm/
```

## 3. 核心功能

### 3.1 大模型配置

系统支持保存多套模型配置，并允许选择一套默认配置。

配置字段：

| 字段 | 说明 |
| --- | --- |
| name | 配置名称 |
| provider | `openai_compatible` 或 `anthropic` |
| base_url | 模型服务地址 |
| model | 模型名称 |
| api_key | API Key，后端保存 |
| is_default | 是否默认配置 |

安全要求：

- API Key 保存在后端 SQLite。
- 接口返回配置时必须对 API Key 做掩码处理，不返回明文。
- 后端日志不得输出 API Key、Authorization header 或包含密钥的完整请求体。

模型配置能力：

- 新增配置
- 编辑配置
- 删除配置
- 设置默认配置
- 测试配置是否可用

### 3.2 英文转中文学习

输入可以是英文单词、短语或句子，后端识别输入类型：

| 类型 | 说明 |
| --- | --- |
| word | 单个英文单词 |
| phrase | 英文短语 |
| sentence | 英文句子 |

单词结果需要包含：

- 原词
- 音标
- 词性
- 中英文释义
- 常见搭配
- 例句
- 例句翻译
- 近义词
- 反义词
- 易混点

短语和句子结果需要包含：

- 整体翻译
- 语义解释
- 自然表达
- 语法或用法难点
- 例句
- 例句翻译
- 难点单词列表

难点单词应作为可点击词条返回，前端点击后可以继续查询该单词的详细信息。

### 3.3 中文转英文

输入中文内容，返回多种英文表达，并解释各种表达之间的区别。

每种英文表达需要包含：

- 英文句子
- 中文含义
- 适用场景
- 正式程度
- 自然度说明
- 与其他表达的区别
- 例句

系统需要返回一个推荐表达，并说明推荐理由。

### 3.4 单词查询排行

仅英文单词进入查询排行。

规则：

- 同一个单词重复查询时累加查询次数。
- 排行按 `query_count DESC, last_queried_at DESC` 排序。
- 短语和句子只进入普通查询历史，不进入单词排行。
- 单词排行页支持点击单词进入详细查询。

### 3.5 查询历史

所有查询都进入历史记录，包括：

- 英文单词
- 英文短语
- 英文句子
- 中文转英文输入

同一个英文单词再次查询时，可以复用最近一次结构化结果，但仍需要累加查询次数。

## 4. 后端 API

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | `/api/health` | 健康检查 |
| GET | `/api/model-configs` | 获取模型配置列表 |
| POST | `/api/model-configs` | 新增模型配置 |
| PUT | `/api/model-configs/:id` | 更新模型配置 |
| DELETE | `/api/model-configs/:id` | 删除模型配置 |
| POST | `/api/model-configs/:id/default` | 设置默认模型配置 |
| POST | `/api/model-configs/:id/test` | 测试模型配置 |
| POST | `/api/learn/en-to-zh` | 英文转中文学习 |
| POST | `/api/learn/zh-to-en` | 中文转英文 |
| GET | `/api/words?limit=50` | 获取单词查询排行 |
| GET | `/api/words/:word` | 获取指定单词记录 |
| GET | `/api/history?limit=50` | 获取查询历史 |

## 5. 数据模型

### 5.1 model_configs

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| id | INTEGER | 主键 |
| name | TEXT | 配置名称 |
| provider | TEXT | `openai_compatible` 或 `anthropic` |
| base_url | TEXT | 模型服务地址 |
| model | TEXT | 模型名称 |
| api_key | TEXT | API Key |
| is_default | BOOLEAN | 是否默认配置 |
| created_at | DATETIME | 创建时间 |
| updated_at | DATETIME | 更新时间 |

### 5.2 word_stats

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| word | TEXT | 单词，唯一 |
| query_count | INTEGER | 查询次数 |
| last_queried_at | DATETIME | 最近查询时间 |
| created_at | DATETIME | 创建时间 |
| updated_at | DATETIME | 更新时间 |

### 5.3 query_history

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| id | INTEGER | 主键 |
| input_text | TEXT | 输入内容 |
| input_type | TEXT | `word`、`phrase`、`sentence` 或 `chinese` |
| direction | TEXT | `en_to_zh` 或 `zh_to_en` |
| result_json | TEXT | 结构化结果 JSON |
| model_config_id | INTEGER | 使用的模型配置 ID |
| created_at | DATETIME | 创建时间 |

## 6. LLM 接入设计

后端定义统一 LLM 接口，例如：

```text
GenerateJSON(ctx, config, systemPrompt, userPrompt, schemaHint)
```

Provider 实现：

| Provider | 接入方式 |
| --- | --- |
| openai_compatible | 调用 `/v1/chat/completions` |
| anthropic | 调用 `/v1/messages` |

LLM 行为要求：

- 学习功能要求模型返回 JSON。
- 后端负责解析 JSON 并做基础字段校验。
- 如果模型返回非 JSON 或字段缺失，允许进行一次修复或重试。
- 重试后仍失败时，返回清晰错误，提示用户检查模型配置或重试。
- prompt 使用中文说明，要求输出中文解释和自然英文例句。

## 7. 前端设计

前端不做营销首页，首屏就是工具界面。

页面模块：

| 页面 | 功能 |
| --- | --- |
| 英文解析 | 输入英文单词、短语或句子，展示结构化学习结果 |
| 中文转英文 | 输入中文，展示多种英文表达及区别 |
| 单词排行 | 展示查询次数最多的英文单词 |
| 模型配置 | 新增、编辑、删除、设为默认、测试模型配置 |

交互要求：

- 英文解析页支持输入、模型选择、提交和结构化结果展示。
- 难点单词点击后使用侧栏或弹窗展示详细查询结果。
- 中文转英文页突出推荐表达，并清晰展示不同表达的区别。
- 单词排行页可点击单词进入详细查询。
- 模型配置页的 API Key 输入默认隐藏。
- 所有加载、错误、空状态都需要有清晰 UI。

视觉要求：

- 简约大气，信息密度适中。
- 支持黑色和白色两种主题。
- 主题选择保存到 localStorage。
- 使用 CSS variables + Tailwind dark mode。
- 不使用花哨渐变背景。

## 8. 测试计划

### 8.1 后端单元测试

- 输入类型识别：单词、短语、英文句子、中文句子。
- OpenAI-compatible 请求体构造。
- Anthropic 请求体构造。
- 模型配置 CRUD。
- 默认配置切换。
- API Key 掩码返回。
- 单词查询次数累加和排序。
- 模型返回 JSON 解析失败时的错误处理。

### 8.2 后端集成测试

- 使用 mock LLM server 验证 `/api/learn/en-to-zh`。
- 使用 mock LLM server 验证 `/api/learn/zh-to-en`。
- 验证查询历史写入逻辑。
- 验证单词排行写入和排序逻辑。

### 8.3 前端验收

- 可以新增 OpenAI-compatible 或 Anthropic 配置。
- 可以测试模型配置。
- 可以查询英文单词并看到音标、释义、例句等结构化结果。
- 可以查询英文短语或句子并看到解释和难点单词。
- 可以输入中文，获得多种英文表达及区别。
- 单词查询次数会累加，排行正确。
- 黑白主题切换可用并能持久化。

## 9. 验收标准

- 后端可以本地启动。
- 前端可以本地启动。
- SQLite 首次启动自动迁移建表。
- 大模型配置可以新增、编辑、删除、设为默认和测试。
- 英文解析功能返回结构化学习结果。
- 中文转英文功能返回多种表达和区别说明。
- 查询历史可以保存。
- 英文单词排行可以按查询次数正确排序。
- 黑色和白色主题都可正常使用。
- 后端测试通过。
- 前端构建通过。

## 10. 默认假设

- v1 面向个人本地或可信内网使用。
- v1 不做登录、多用户隔离和权限系统。
- v1 不做流式输出。
- SQLite 数据库默认放在 `backend/data/speak.db`。
- API Key v1 保存在本地 SQLite 中。
- 英文单词排行只统计单词。
- 短语和句子只保留在历史记录中。
