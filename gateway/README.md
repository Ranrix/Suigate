<p align="center"><img src="docs/suigate-logo.png" alt="Suigate" width="420"></p>

<h1 align="center">Suigate</h1>

> **One gate. Every model.** · 一道门，通万模。

[English](#english) | [中文](#中文)

---

<a id="english"></a>

## English

A production-ready, multi-tenant **AI gateway** written in Go. Suigate sits in front of one or more LLM backends (Ollama, vLLM, or any OpenAI-compatible server) and provides **authentication, rate limiting, daily quotas, model routing, streaming proxying and token-based billing**, with full observability.

---

### Contents

- [Features](#-features)
- [Architecture](#-architecture)
- [Project layout](#-project-layout)
- [Quick start](#-quick-start)
- [Configuration](#️-configuration)
- [Backends (Ollama / vLLM)](#-backends-ollama--vllm)
- [Usage](#-usage)
- [Status codes](#-status-codes)
- [Health and metrics](#-health-and-metrics)
- [Billing](#-billing)
- [Testing](#-testing)
- [FAQ](#-faq)
- [Roadmap](#-roadmap)

---

### ✨ Features

- **Multi-tenant API-key auth**: keys (`sui_` prefix) are stored hashed in PostgreSQL, with a Redis cache-aside layer. Auth **fails closed**: if the store is unavailable you get `503`, never a free pass.
- **Rate limiting**: a per-tenant token bucket implemented as an atomic Redis Lua script, shared by all gateway replicas.
- **Daily quotas**: **reserve first, refund on failure**. Concurrent requests can't overshoot the cap, and a downstream `5xx` is never charged.
- **Redis degradation**: if Redis is down, each replica falls back to an in-memory limit of `1/N` (N = `expected_replicas`) instead of letting all traffic through.
- **Model routing**: the `model` field in the request body selects the backend.
- **Multi-backend routing**: enabled mappings in the same priority tier receive traffic by configured weight; repeated upstream 5xx responses temporarily remove a mapping from rotation, with cooldown probing for recovery.
- **Endpoint allow-list**: only inference endpoints are exposed; admin endpoints such as `/api/pull` and `/api/delete` are blocked.
- **Streaming proxy**: chunks are flushed as they arrive, with a rolling write deadline, an upstream idle timeout and a maximum stream duration.
- **Usage billing**: input/output tokens are read from responses (`stream_options.include_usage` is injected for OpenAI streams), priced from a versioned price table, and written to PostgreSQL asynchronously in batches, idempotent per `request_id`.
- **Durable usage spool**: each usage record is synced to a local JSONL spool before asynchronous PostgreSQL writes; failed batches retry and replay after restart. Set `USAGE_SPOOL_PATH` to persistent storage in production.
- **Observability**: structured `slog` logs with a `request_id` on every line, validated `X-Request-ID` passthrough, Prometheus `/metrics`, separate liveness and readiness probes.
- **Graceful shutdown**: on SIGTERM the instance starts draining, `/readyz` returns `503`, and in-flight streams finish before exit.

---

### 🧭 Architecture

```
Client (Authorization: [REDACTED_TOKEN])
  │
  ▼
RequestID → Recovery → Metrics → Logging              (global)
  │
  ├─ /healthz  /readyz  /metrics
  │
  └─ /api/*  /v1/*
       Endpoint allow-list
       → Auth (fail-closed)
       → RateLimit (token bucket, per request)
       → Routing (parse model, pick backend)
       → Quota (reserve; refund on 5xx)
       → Usage capture
       → Reverse proxy ──► Ollama / vLLM
```

Middleware order is part of the billing contract. Check it before changing anything:

| Step | Middleware | Why it sits here |
|---|---|---|
| 1 | Auth | Rate limits and quotas need a known tenant; rejects on failure |
| 2 | RateLimit | Stops floods before the body is parsed; requests later rejected by routing still use a token |
| 3 | Routing | Requests that never reach a backend (unknown model, invalid JSON) don't use quota |
| 4 | Quota | Right before forwarding: reserve first, refund on `5xx` |

Billing rules:

| Final status | Charged? |
|---|---|
| 2xx / 3xx | Yes |
| 4xx (including upstream 400/404) | Yes: the request was served; the caller sent bad input |
| 5xx (502 upstream down / 500 gateway error) | **No: refunded** |

---

### 📁 Project layout

```
gateway/
├── main.go                 # Entry point: load config, wire dependencies, graceful shutdown
├── engine.go               # Gin engine + middleware chain (order-sensitive, covered by engine_test.go)
├── shutdown.go             # Drain → shutdown sequence
├── config/config.yaml      # Runtime config (${VAR} placeholders only, no secrets)
├── migrations/             # 0001 schema, 0002 dev/test fixtures
├── cmd/
│   ├── seed/               # Import seed tenants and API keys
│   └── billing/            # Daily usage rollup + monthly invoice
└── internal/
    ├── auth/  config/  health/  logger/  metrics/
    ├── middleware/         # Auth, rate limit, quota, routing, usage, logging, recovery, ...
    ├── pgstore/            # PostgreSQL pool + cache-aside tenant store
    ├── proxy/              # Reverse proxy pool, upstream transport, stream deadlines
    ├── ratelimit/          # Redis token bucket, daily quota, in-memory fallback
    ├── redisclient/
    ├── router/             # Model → backend map + endpoint allow-list
    └── usage/              # Token capture, pricing, async batch recorder
```

---

### 🚀 Quick start

Prerequisites: Go, Redis and PostgreSQL are installed locally, and a `gateway` user and `gateway_db` database have been created.

#### 1. Create the schema

```bash
for f in migrations/0001_schema.sql migrations/0002_test_data.sql; do
  PGPASSWORD=[REDACTED_PASSWORD] psql -h localhost -U gateway -d gateway_db -f "$f"
done
```

Existing databases must also apply migrations/0003_usage_key_and_spool.sql before upgrading the Gateway.
Apply migrations/0004_usage_request_details.sql to enable request paths and error summaries in Admin request logs.
Apply migrations/0005_usage_provider_mapping.sql to associate requests with the actual Provider mapping for route and health reports.

#### 2. Configure and seed

```bash
cp .env.example .env          # fill in Redis / PostgreSQL addresses and passwords
go mod tidy
cp seed/tenants.example.yaml seed/tenants.yaml
go run ./cmd/seed -config config/config.yaml -seed seed/tenants.yaml
```

#### 3. Run the gateway

```bash
go run .                      # the whole package, not main.go; listens on :8080 by default
```

On startup the gateway runs these checks in order and exits on the first failure: load `.env` → expand `${VAR}` → strictly validate config → ping Redis and PostgreSQL → load model prices → open and recover the durable usage spool.

---

### ⚙️ Configuration

`config/config.yaml` contains no plaintext secrets; all values come from the environment:

```yaml
redis:
  addr: ${REDIS_ADDR:-localhost:6379}
  password=[REDACTED_PASSWORD]

postgres:
  host: ${POSTGRES_HOST:-localhost}
  port: ${POSTGRES_PORT:-5432}
  user: ${POSTGRES_USER:-gateway}
  password=[REDACTED_PASSWORD]
  dbname: ${POSTGRES_DB:-gateway_db}
  sslmode: ${POSTGRES_SSLMODE:-disable}   # use require or stricter in production

# Model routing table: name must exactly match the "model" field in the request body
models:
  - name: qwen2.5
    backend: ${BACKEND_QWEN:-http://localhost:11434}          # Ollama
```

- `${VAR}` is replaced by the environment variable, or an empty string if unset; `${VAR:-default}` uses the default when unset.
- Precedence: **process environment > `.env`**. Set `GATEWAY_ENV_FILE` to use another env file.
- Strict parsing: unknown fields or unresolved `${...}` references stop the gateway at startup.
- Tenants and keys are not configured here; they live in PostgreSQL and are imported with `cmd/seed`.

Key settings:

| Setting | Description |
|---|---|
| `log.level` / `LOG_LEVEL` | `debug` / `info` / `warn` / `error` |
| `log.format` / `LOG_FORMAT` | `text` (local) / `json` (Loki, ELK) |
| `server.trusted_proxies` | IPs/CIDRs allowed to set `X-Forwarded-For` |
| `server.stream_write_timeout_seconds` | Rolling write deadline per chunk (default 30) |
| `server.max_stream_seconds` | Maximum total stream duration (default 900) |
| `server.drain_seconds` / `shutdown_grace_seconds` | Graceful shutdown timing |
| `server.expected_replicas` | Used to divide limits when Redis is down |
| `upstream.*` | Backend dial, header, idle and connection-pool settings |
| `models[]` | `name` → `backend` routing table |

---

### 🔌 Backends (Ollama / vLLM)

Suigate **passes requests through as-is**: no protocol translation and no model-name rewriting. So:

1. **Clients must use the protocol the backend supports**
   - Ollama: `/api/generate`, `/api/chat` (also `/v1/*`)
   - vLLM: OpenAI-compatible only, `/v1/chat/completions`, `/v1/completions`
2. **`models[].name` must match the backend's actual model name**
   - For vLLM, the name comes from `--served-model-name`, for example:
     ```bash
     --served-model-name qwen2.5
     ```
3. **`backend` address**: use `localhost` when the backend runs on the same machine; otherwise use its IP.

---

### 📡 Usage

```bash
# Ollama-style
curl -N http://localhost:8080/api/generate \
  -H "Authorization: [REDACTED_TOKEN]" \
  -d '{"model":"qwen2.5","prompt":"Count to 10","stream":true}'

# OpenAI-compatible
curl -N http://localhost:8080/v1/chat/completions \
  -H "Authorization: [REDACTED_TOKEN]" \
  -H "Content-Type: application/json" \
  -d '{"model":"qwen2.5","messages":[{"role":"user","content":"hi"}],"stream":true}'
```

Exposed endpoints: `/api/generate`, `/api/chat`, `/api/embed`, `/api/embeddings`, `/v1/chat/completions`, `/v1/completions`, `/v1/embeddings`.

---

### 🚦 Status codes

| Status | Meaning |
|---|---|
| `401` | Missing API key, malformed header (no `Bearer `), or invalid key |
| `503` | Auth store unavailable (fail-closed) |
| `429` | Rate limited, or daily quota exceeded |
| `400` | Unknown model, or invalid JSON body |
| `404` / `405` | Endpoint not on the allow-list |
| `502` | Upstream backend unavailable |

---

### 🩺 Health and metrics

```bash
curl http://localhost:8080/healthz    # liveness: process only
curl -i http://localhost:8080/readyz  # readiness: Redis + PostgreSQL; 503 when draining
curl -s http://localhost:8080/metrics | grep '^gateway_'
```

Main metrics: `gateway_requests_total`, `gateway_request_duration_seconds` (buckets up to 300s), `gateway_inflight_requests`, `gateway_rate_limited_total`, `gateway_quota_rejected_total`, `gateway_quota_refunds_total`, `gateway_auth_failures_total`, `gateway_panics_total`, plus Redis fallback and usage write-failure counters and Go runtime metrics.

> Keep `/metrics` and `/readyz` on the internal network. They expose tenant IDs, capacity levels and internal errors.

---

### 💰 Billing

```bash
# Roll up usage for a day (idempotent; good as a CronJob)
go run ./cmd/billing -config config/config.yaml -tz UTC rollup -day 2026-12-08
# Print the monthly invoice
go run ./cmd/billing -config config/config.yaml invoice -month 2026-12
```

- Amounts are stored as integer **micro-units** (1 unit = 1,000,000 micro) to avoid floating-point drift.
- Prices are versioned by `effective_from`, so price changes never rewrite past bills.
- `-tz` must match the time zone used by the quota tracker.

---

### 🧪 Testing

```bash
go test ./...   # no Redis, PostgreSQL or LLM backend needed (fakes and stub transports)
```

---

### ❓ FAQ

**`missing or malformed authorization header`**
The header must be `Authorization: [REDACTED_TOKEN]`, with one space after `Bearer`.

**`The model xxx does not exist` (upstream 404)**
The gateway forwarded the request, but the backend has no model with that name. Set vLLM's `--served-model-name` to match `models[].name`. Note that this 4xx is billed.

**`upstream backend unavailable` (502)**
1. Check the backend directly: `curl http://<backend-ip>:8000/v1/models`
2. Check that the `backend` address and port are correct (vLLM uses `:8000` by default)

---

### 🗺 Roadmap

- [ ] OpenTelemetry distributed tracing
- [ ] Alerting rules (refund failures, auth-failure spikes, etc.)
- [x] Weighted multi-backend routing and health-based backend removal
- [ ] OpenAI ⇄ Ollama protocol translation
- [ ] mTLS between internal services

---

<a id="中文"></a>

## 中文

Suigate 是一个面向生产环境、支持多租户的 Go 语言 AI 网关。它部署在一个或多个大模型后端（Ollama、vLLM 或任何 OpenAI 兼容服务）前面，统一提供**鉴权、限流、每日配额、模型路由、流式转发、按 token 计费**和完整的可观测性。

---

### 目录

- [特性](#-特性)
- [架构](#-架构)
- [目录结构](#-目录结构)
- [快速开始](#-快速开始)
- [配置](#-配置)
- [接入后端（Ollama / vLLM）](#-接入后端ollama--vllm)
- [调用示例](#-调用示例)
- [响应码](#-响应码)
- [健康检查与指标](#-健康检查与指标)
- [计费](#-计费)
- [测试](#-测试)
- [常见问题](#-常见问题)
- [后续规划](#-后续规划)

---

### ✨ 特性

- **多租户 API Key 鉴权**：Key（`sui_` 前缀）哈希后存入 PostgreSQL，Redis 做 cache-aside 缓存。鉴权采用 **fail-closed**：存储不可用时返回 `503`，绝不放行。
- **限流**：按租户的令牌桶，用 Redis Lua 脚本原子执行，所有网关副本共享同一个桶。
- **每日配额**：**先预扣、失败再退还**。并发请求不会超额，下游 `5xx` 不计入租户额度。
- **Redis 故障降级**：Redis 不可用时，每个副本退化为本地内存限额 `1/N`（N = `expected_replicas`），而不是全部放行。
- **模型路由**：根据请求体中的 `model` 字段选择后端。
- **接口白名单**：只开放推理接口，`/api/pull`、`/api/delete` 等运维接口一律拦截。
- **流式转发**：数据块到达即转发，每个流有滚动写超时、上游空闲超时和总时长上限。
- **用量计费**：从响应中提取输入/输出 token（OpenAI 流式自动注入 `stream_options.include_usage`），按版本化价格表计价，异步批量写入 PostgreSQL，按 `request_id` 幂等。
- **可靠用量账本**：每条用量先同步写入本地 JSONL spool，再异步批量写 PostgreSQL；数据库失败时保留并重试，重启后自动回放。生产环境将 `USAGE_SPOOL_PATH` 指向持久卷。
- **可观测性**：结构化 `slog` 日志（每行带 `request_id`）、`X-Request-ID` 校验后透传、Prometheus `/metrics`、存活/就绪探针分离。
- **优雅关闭**：收到 SIGTERM 后进入下线状态，`/readyz` 返回 `503`，等在途的流处理完再退出。

---

### 🧭 架构

```
客户端（Authorization: Bearer sui_xxx）
  │
  ▼
RequestID → Recovery → Metrics → Logging              （全局）
  │
  ├─ /healthz  /readyz  /metrics
  │
  └─ /api/*  /v1/*
       接口白名单
       → Auth（fail-closed）
       → RateLimit（令牌桶，按请求计）
       → Routing（解析 model，选择后端）
       → Quota（预扣；5xx 退还）
       → 用量采集
       → 反向代理 ──► Ollama / vLLM
```

中间件顺序是计费约定的一部分，改动前请先确认：

| 顺序 | 中间件 | 原因 |
|---|---|---|
| 1 | Auth | 限流和配额都要先知道租户；失败直接拒绝 |
| 2 | RateLimit | 在解析 body 前挡住洪峰；被路由拒绝的请求同样消耗令牌 |
| 3 | Routing | 未到达后端的请求（未知模型、非法 JSON）不消耗配额 |
| 4 | Quota | 紧挨转发：先预扣，`5xx` 退还 |

计费规则：

| 最终状态码 | 是否计费 |
|---|---|
| 2xx / 3xx | 是 |
| 4xx（含上游透传的 400/404） | 是：请求已处理，是调用方参数有误 |
| 5xx（502 上游不可用 / 500 网关错误） | **否：自动退还** |

---

### 📁 目录结构

```
gateway/
├── main.go                 # 入口：加载配置、组装依赖、优雅关闭
├── engine.go               # Gin 引擎与中间件链（顺序敏感，由 engine_test.go 覆盖）
├── shutdown.go             # 先摘流量、再关闭
├── config/config.yaml      # 运行时配置（只有 ${VAR} 占位符，没有密钥）
├── migrations/             # 0001 表结构，0002 开发/测试数据
├── cmd/
│   ├── seed/               # 导入种子租户和 API Key
│   └── billing/            # 每日用量汇总 + 月度账单
└── internal/
    ├── auth/  config/  health/  logger/  metrics/
    ├── middleware/         # 鉴权、限流、配额、路由、用量、日志、恢复…
    ├── pgstore/            # PostgreSQL 连接池与 cache-aside 租户存储
    ├── proxy/              # 反向代理池、上游 Transport、流式超时
    ├── ratelimit/          # Redis 令牌桶、每日配额、内存降级
    ├── redisclient/
    ├── router/             # 模型 → 后端映射与接口白名单
    └── usage/              # token 采集、计价、异步批量写入
```

---

### 🚀 快速开始

前提：本机已安装 Go、Redis 和 PostgreSQL，并已创建 `gateway` 用户和 `gateway_db` 数据库。

#### 1. 建表

```bash
for f in migrations/0001_schema.sql migrations/0002_test_data.sql; do
  PGPASSWORD=your_password psql -h localhost -U gateway -d gateway_db -f "$f"
done
```

#### 2. 配置并导入种子数据

```bash
cp .env.example .env          # 填入 Redis / PostgreSQL 的地址和密码
go mod tidy
cp seed/tenants.example.yaml seed/tenants.yaml
go run ./cmd/seed -config config/config.yaml -seed seed/tenants.yaml
```

#### 3. 启动网关

```bash
go run .                      # 注意是整个包，不是 main.go；默认监听 :8080
```

启动时按顺序检查，任一步失败立即退出：加载 `.env` → 展开 `${VAR}` → 严格校验配置 → Ping Redis 和 PostgreSQL → 加载模型价格 → 打开并回放本地用量 spool。

升级已有数据库时，启动新版本前先执行 migrations/0003_usage_key_and_spool.sql。生产部署还需要把 USAGE_SPOOL_PATH 指向持久卷，避免容器销毁时丢失尚未回放的用量记录。

---

### ⚙️ 配置

`config/config.yaml` 中没有明文密钥，所有值都从环境变量取：

```yaml
redis:
  addr: ${REDIS_ADDR:-localhost:6379}
  password: ${REDIS_PASSWORD:-}

postgres:
  host: ${POSTGRES_HOST:-localhost}
  port: ${POSTGRES_PORT:-5432}
  user: ${POSTGRES_USER:-gateway}
  password: ${POSTGRES_PASSWORD}
  dbname: ${POSTGRES_DB:-gateway_db}
  sslmode: ${POSTGRES_SSLMODE:-disable}   # 生产环境用 require 或更严格

# 模型路由表：name 必须与请求体中的 model 字段完全一致
models:
  - name: qwen2.5
    backend: ${BACKEND_QWEN:-http://localhost:11434}          # Ollama
```

- `${VAR}` 取环境变量，未设置时为空字符串；`${VAR:-默认值}` 未设置时用默认值。
- 优先级：**进程环境变量 > `.env`**，可用 `GATEWAY_ENV_FILE` 指定其他 env 文件。
- 严格解析：出现未知字段或无法解析的 `${...}`，启动阶段即报错退出。
- 租户和 Key 不在这里配置，存在 PostgreSQL 中，用 `cmd/seed` 导入。

主要配置项：

| 配置项 | 说明 |
|---|---|
| `log.level` / `LOG_LEVEL` | `debug` / `info` / `warn` / `error` |
| `log.format` / `LOG_FORMAT` | `text`（本地）/ `json`（Loki、ELK） |
| `server.trusted_proxies` | 允许设置 `X-Forwarded-For` 的代理 IP/CIDR |
| `server.stream_write_timeout_seconds` | 每个数据块的滚动写超时（默认 30） |
| `server.max_stream_seconds` | 单个流的总时长上限（默认 900） |
| `server.drain_seconds` / `shutdown_grace_seconds` | 优雅关闭时间 |
| `server.expected_replicas` | Redis 不可用时均分限额 |
| `upstream.*` | 后端连接、响应头、空闲超时、连接池 |
| `models[]` | `name` → `backend` 路由表 |

---

### 🔌 接入后端（Ollama / vLLM）

Suigate **原样透传**请求，不做协议转换，也不改写模型名。因此：

1. **调用方要使用后端支持的协议**
   - Ollama：`/api/generate`、`/api/chat`（也支持 `/v1/*`）
   - vLLM：只支持 OpenAI 兼容接口 `/v1/chat/completions`、`/v1/completions`
2. **`models[].name` 必须与后端实际的模型名一致**
   - vLLM 的模型名由 `--served-model-name` 决定，例如：
     ```bash
     --served-model-name qwen2.5
     ```
3. **`backend` 地址**：网关和后端在同一台机器上时可以写 `localhost`；后端在虚拟机或其他机器上时写对应 IP。

---

### 📡 调用示例

```bash
# Ollama 风格
curl -N http://localhost:8080/api/generate \
  -H "Authorization: Bearer sui_xxx" \
  -d '{"model":"qwen2.5","prompt":"数到10","stream":true}'

# OpenAI 兼容
curl -N http://localhost:8080/v1/chat/completions \
  -H "Authorization: Bearer sui_xxx" \
  -H "Content-Type: application/json" \
  -d '{"model":"qwen2.5","messages":[{"role":"user","content":"你好"}],"stream":true}'
```

开放的接口：`/api/generate`、`/api/chat`、`/api/embed`、`/api/embeddings`、`/v1/chat/completions`、`/v1/completions`、`/v1/embeddings`。

---

### 🚦 响应码

| 状态码 | 含义 |
|---|---|
| `401` | 缺少 API Key、格式不对（缺 `Bearer `）或 Key 无效 |
| `503` | 鉴权存储不可用（fail-closed） |
| `429` | 触发限流，或超出每日配额 |
| `400` | 未知模型，或请求体不是合法 JSON |
| `404` / `405` | 接口不在白名单内 |
| `502` | 上游模型后端不可用 |

---

### 🩺 健康检查与指标

```bash
curl http://localhost:8080/healthz    # 存活：只看进程本身
curl -i http://localhost:8080/readyz  # 就绪：检查 Redis + PostgreSQL；下线中返回 503
curl -s http://localhost:8080/metrics | grep '^gateway_'
```

主要指标：`gateway_requests_total`、`gateway_request_duration_seconds`（最大 300 秒分桶）、`gateway_inflight_requests`、`gateway_rate_limited_total`、`gateway_quota_rejected_total`、`gateway_quota_refunds_total`、`gateway_auth_failures_total`、`gateway_panics_total`，以及 Redis 降级、用量写入失败计数和 Go 运行时指标。

> `/metrics` 和 `/readyz` 只应在内网访问，它们会暴露租户 ID、容量水位和内部错误。

---

### 💰 计费

```bash
# 汇总某天用量（幂等，适合 CronJob）
go run ./cmd/billing -config config/config.yaml -tz UTC rollup -day 2026-12-08
# 打印月度账单
go run ./cmd/billing -config config/config.yaml invoice -month 2026-12
```

- 金额以整数**微元**存储（1 元 = 1,000,000 微元），避免浮点误差。
- 价格按 `effective_from` 版本化，调价不改写历史账单。
- `-tz` 必须与配额统计的时区一致。

---

### 🧪 测试

```bash
go test ./...   # 不需要 Redis、PostgreSQL 或模型后端（使用假实现和 stub Transport）
```

---

### ❓ 常见问题

**`missing or malformed authorization header`**
请求头要写成 `Authorization: Bearer sui_xxx`，`Bearer` 后有一个空格。

**`The model xxx does not exist`（上游 404）**
网关已转发成功，但后端没有这个模型名。把 vLLM 的 `--served-model-name` 改成与 `models[].name` 一致，或加别名。注意这个 4xx 会计费。

**`upstream backend unavailable`（502）**
1. 直连后端确认存活：`curl http://<后端IP>:8000/v1/models`
2. 检查 `backend` 地址和端口是否正确（例如 vLLM 是 `:8000`）

---

### 🗺 后续规划

- [ ] 接入 OpenTelemetry 分布式追踪
- [ ] 告警规则（退还失败、鉴权失败数突增等）
- [x] 多后端加权路由，以及基于健康状态的故障摘除
- [ ] OpenAI 与 Ollama 协议互转
- [ ] 内部服务之间启用 mTLS
