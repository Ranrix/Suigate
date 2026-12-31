 <p align="center">
  <img src="docs/suigate-logo.png" alt="Suigate" width="420">
</p>

<h1 align="center">Suigate</h1>

<p align="center">
  <a href="https://github.com/Ranrix/Suigate/blob/main/LICENSE">
    <img alt="License" src="https://img.shields.io/badge/license-MIT-blue.svg"/>
  </a>
  <a href="https://github.com/Ranrix/Suigate/releases">
    <img alt="Version" src="https://img.shields.io/badge/version-v0.2.0-orange.svg"/>
  </a>
  <a href="https://visitorbadge.io/status?path=https%3A%2F%2Fgithub.com%2FRanrix%2FSuigate">
    <img alt="Visitors" src="https://api.visitorbadge.io/api/visitors?path=https%3A%2F%2Fgithub.com%2FRanrix%2FSuigate&countColor=%23ba68c8&style=flat"/>
  </a>
</p>

<p align="center"><strong>One gate. Every model.</strong> · 一道门，通万模。</p>

<p align="center">A unified AI model gateway for Ollama, vLLM, and OpenAI-compatible backends.</p>

<p align="center">
  <a href="#english">English</a> · <a href="#简体中文">简体中文</a>
</p>

---

<a id="english"></a>

# English

## Introduction

Suigate is a multi-tenant, observable **AI model gateway and management platform**. It provides a unified entry point between applications and model services, allowing teams to manage multiple model backends through a consistent set of tenants, API keys, routing rules, and usage policies.

As your infrastructure grows from a single model to multiple providers, you may encounter inconsistent APIs, scattered credentials, limited tenant-level access control, complicated model switching, and fragmented usage tracking.

Suigate brings these capabilities together through three components:

- **Gateway** — The data plane. Authenticates tenant API keys, enforces rate limits and daily quotas, routes requests to upstream providers, supports streaming responses, and records token usage and costs.
- **Admin** — The control plane. Provides management APIs for tenants, API keys, providers, model mappings, pricing, usage records, users, and permissions.
- **Web** — The administration console. Provides a visual interface for managing the platform and a model debugging page for testing Gateway requests with tenant API keys.

Suigate is suitable for self-hosted and hybrid model infrastructure. You can expose local Ollama and vLLM instances through a unified API while managing credentials, quotas, and usage independently for each tenant.

## Screenshots

The following screenshots are from the current Web console. Business metrics, tenant names, and verification codes are local demo data. The current Web interface still uses the **Ranrix Admin** brand.

### Dashboard

 <p align="center">
  <img src="docs/screenshots/suigate-dashboard-en-light-v2.png" alt="dashboard-light" width="90%">

  <img src="docs/screenshots/suigate-dashboard-en-dark-v2.png" alt="dashboard-dark" width="90%">
</p>

### Screenshots

 <p align="center">
  <img src="docs/screenshots/suigate-provider-en-light-v2.png" alt="dashboard-light" width="380">

  <img src="docs/screenshots/suigate-provider-en-dark-v2.png" alt="dashboard-dark" width="380">
</p>
 <p align="center">
  <img src="docs/screenshots/suigate-models-en-light-v2.png" alt="dashboard-light" width="380">

  <img src="docs/screenshots/suigate-models-en-dark-v2.png" alt="dashboard-dark" width="380">
</p>
 <p align="center">
  <img src="docs/screenshots/suigate-tenant-en-light-v2.png" alt="dashboard-light" width="380">

  <img src="docs/screenshots/suigate-tenant-en-dark-v2.png" alt="dashboard-dark" width="380">
</p>
 <p align="center">
  <img src="docs/screenshots/suigate-usage-en-light-v2.png" alt="dashboard-light" width="380">

  <img src="docs/screenshots/suigate-usage-en-dark-v2.png" alt="dashboard-dark" width="380">
</p>

## Features

| Feature | Description |
| --- | --- |
| Tenant Management | Configure tenant status, requests per second (`rps`), burst capacity (`burst`), and daily request limits (`daily_cap`). A value of `0` means unlimited daily requests. |
| API Key Management | Generate `sui_<64-character hex>` API keys. Plaintext keys are shown only once; SHA-256 hashes are stored in the database. |
| Provider Management | Supports `openai-compatible` and `ollama` providers, including endpoint configuration, credentials, connection testing, and enable/disable controls. Provider credentials are encrypted using AES-256-GCM. |
| Model Registry | Manage public model IDs, display names, descriptions, and availability independently of upstream provider model names. |
| Model Routing | Map one public model to multiple providers with upstream model IDs, priorities, and weights. Lower priority values are preferred; providers at the same priority are selected by weight. |
| Failover and Circuit Breaking | Unhealthy mappings are temporarily isolated after consecutive upstream `5xx` responses. Recovery is tested using real traffic rather than additional health-check requests. |
| OpenAI-compatible API | Supports `/v1/chat/completions`, `/v1/completions`, and `/v1/embeddings`, including streaming responses. |
| Usage and Billing | Extract token usage from OpenAI and Ollama responses, calculate costs using versioned model prices, and record request details. |
| Rate Limiting and Quotas | Uses Redis-backed token buckets and daily quota reservations. Failed upstream `5xx` requests have their reserved quota refunded. |
| RBAC and Security | JWT authentication, CAPTCHA, login rate limiting, bcrypt password hashing, and role/menu-based API permissions. Password resets generate temporary passwords, and password changes invalidate existing sessions. |
| Observability | Structured logs with request IDs, Prometheus metrics, health and readiness endpoints, and graceful shutdown. |
| Admin Dashboard | Provides usage trends, provider health, recent requests, usage details, model pricing, and model debugging. |

## Routing Modes

Gateway supports two mutually exclusive routing modes.

1. **Dynamic Model Registry (Recommended)**

   Set `MODEL_REGISTRY_ENABLED=true`.

   Gateway loads enabled models, mappings, and providers from PostgreSQL, then refreshes the registry periodically. The default refresh interval is 10 seconds. If a refresh fails, the last successfully loaded snapshot remains available.

2. **Static YAML Routing**

   Set `MODEL_REGISTRY_ENABLED=false`.

   Gateway uses the `models[]` configuration in `config/config.yaml`. Model names must match the upstream model names because static routing does not rewrite model IDs.

Gateway handles authentication, routing, rate limiting, and proxying. It does **not** translate protocols. Use OpenAI-compatible providers for `/v1/*` requests and Ollama providers for native `/api/*` requests.

## Architecture

```mermaid
flowchart LR
    Client[Applications / OpenAI SDK]
    Web[Web Console<br/>Vue 3]

    subgraph Suigate[Suigate Platform]
        Admin[Admin Control Plane<br/>Go · Gin · 2027]
        Gateway[Gateway Data Plane<br/>Go · Gin · 8080]
    end

    PG[(PostgreSQL)]
    Redis[(Redis)]
    Provider[Model Providers<br/>OpenAI-compatible / vLLM / Ollama]

    Web -->|Management API| Admin
    Web -->|Model Debugging| Gateway
    Client -->|Tenant API Key| Gateway

    Admin --> PG
    Admin --> Redis
    Gateway --> PG
    Gateway --> Redis
    Gateway -->|HTTP / SSE| Provider
    Gateway -.->|Usage Records| PG
```

### Components

| Component | Default URL | Responsibilities |
| --- | --- | --- |
| **Admin** | `http://localhost:2027` | Authentication, RBAC, tenant and API key management, provider configuration, model registry, pricing, and usage management. |
| **Gateway** | `http://localhost:8080` | API key authentication, rate limiting, quota enforcement, model routing, upstream proxying, and usage collection. |
| **Web** | `http://localhost:5173` | Visual administration console and model debugging interface. |

Admin and Gateway should use the same PostgreSQL database when dynamic model registry is enabled. If providers have stored credentials, both components must also use the same `PROVIDER_CREDENTIAL_KEY`.

## Tech Stack

| Layer | Technologies |
| --- | --- |
| Admin | Go, Gin, GORM, PostgreSQL, Redis, Zap, JWT, bcrypt |
| Gateway | Go, Gin, pgx, go-redis, Prometheus, slog, YAML |
| Web | Vue 3, TypeScript, Vite, Element Plus, Pinia, Vue Router, Vue I18n, ECharts, Axios |
| Storage | PostgreSQL, Redis |
| Observability | Prometheus, structured logging, health checks, graceful shutdown |

## Requirements

| Dependency | Requirement |
| --- | --- |
| Go | Gateway requires Go 1.25+. Admin uses Go 1.26 with toolchain 1.27.5. |
| Node.js | 20.19+ or 22.12+ |
| PostgreSQL | 14+ recommended |
| Redis | 6+ recommended |
| Model Backend | At least one accessible Ollama, vLLM, or OpenAI-compatible service |

Default ports: Admin `2027`, Gateway `8080`, Web `5173`.

## Database Initialization

Create a PostgreSQL database and execute the initialization script:

```text
admin/migrations/0001_init.sql
```

This script initializes the database schema required by Suigate, including model providers, model mappings, tenants, API keys, usage records, pricing, users, roles, menus, permissions, and the initial administrator account.

Execute the script against an empty database. No other SQL migration files are required for a fresh installation.

## Configuration

Suigate uses separate configuration files for Admin, Gateway, and Web.

| File | Component | Purpose |
| --- | --- | --- |
| `admin/config/app.ini` | Admin | Non-sensitive settings, including server port, database connection, Redis address, and backup directory. |
| `admin/.env` | Admin | Sensitive settings such as JWT secret, database password, Redis password, and provider credential encryption key. |
| `gateway/config/config.yaml` | Gateway | Gateway runtime settings and static routing configuration. |
| `gateway/.env` | Gateway | Database, Redis, model registry, and provider credential settings. |
| `web/.env.development` | Web | Public API addresses used during development. |
| `web/.env.production` | Web | Public API addresses used for production builds. |

### Admin

From the Admin directory, create your environment file:

```bash
cp .env.example .env
```

Configure `admin/config/app.ini` for non-sensitive settings:

```ini
RUN_MODE = debug

[app]
PAGE_SIZE = 20

[server]
HTTP_PORT = 2027
READ_TIMEOUT = 60
WRITE_TIMEOUT = 60

[database]
TYPE = postgres
NAME = suigate
USER = suigate
HOST = 127.0.0.1
PORT = 5432
SSLMODE = disable
TABLE_PREFIX = sui_
RDBHOST = 127.0.0.1:6379
RDBDB = 0

[backup]
DIR = backup
```

Configure sensitive values in `admin/.env`:

```dotenv
JWT_SECRET=<at-least-32-byte-random-secret>
POSTGRES_PASSWORD=<database-password>
REDIS_PASSWORD=

# Base64-encoded 32-byte encryption key
PROVIDER_CREDENTIAL_KEY=<base64-encoded-key>
```

`PROVIDER_CREDENTIAL_KEY` must remain identical between Admin and Gateway when provider credentials are stored in the registry.

### Gateway

From the Gateway directory, create your environment file:

```bash
cp .env.example .env
```

Example configuration for dynamic model registry:

```dotenv
GATEWAY_PORT=8080
LOG_LEVEL=info
LOG_FORMAT=text

REDIS_ADDR=127.0.0.1:6379
REDIS_PASSWORD=
REDIS_DB=0

POSTGRES_HOST=127.0.0.1
POSTGRES_PORT=5432
POSTGRES_USER=suigate
POSTGRES_PASSWORD=<database-password>
POSTGRES_DB=suigate
POSTGRES_SSLMODE=disable

MODEL_REGISTRY_ENABLED=true
MODEL_REGISTRY_DSN=
MODEL_REGISTRY_REFRESH_SECONDS=10

USAGE_SPOOL_PATH=./data/usage-spool.jsonl

PROVIDER_CREDENTIAL_KEY=<same-key-as-admin>
```

When `MODEL_REGISTRY_DSN` is empty, Gateway reuses its PostgreSQL connection settings. Set it only when the model registry is hosted in a separate database.

### Web

The Web application uses Vite environment variables:

- `VITE_API_BASE_URL`
- `VITE_AUTH_BASE_URL`
- `VITE_GATEWAY_BASE_URL`

Only public URLs should be placed in `VITE_*` variables. Never put secrets in frontend environment files.

## Local Development

Start PostgreSQL and Redis first, then initialize the database.

### 1. Start Admin

```bash
cd admin
go mod download
go run .
```

Admin listens on `http://localhost:2027`.

### 2. Start Gateway

```bash
cd gateway
go mod download
go run .
```

Gateway listens on `http://localhost:8080`.

Use `go run .` rather than `go run main.go` to start the complete package.

### 3. Start Web

```bash
cd web
npm ci
npm run dev
```

Open `http://localhost:5173`.

### 4. Configure Your First Model

1. Log in to the Web console.
2. Create a Provider and configure its endpoint.
3. Create a public model ID and add a provider mapping.
4. Configure model pricing if billing is required.
5. Create a tenant and configure its rate limits and daily quota.
6. Generate an API key for the tenant.
7. Use the Model Debugging page or API examples below to test inference.

## Default Administrator

| Item | Value |
| --- | --- |
| Username | `admin` |
| Initial password | `888888` |
| Role | `super_admin` |

The initial password is intended for local initialization and should be changed immediately after the first login. Do not reuse it in a shared or internet-accessible environment.

## API Usage

All inference requests are sent to **Gateway**, not Admin.

Set your Gateway URL and tenant API key:

```bash
export SUIGATE_BASE_URL=http://localhost:8080
export SUIGATE_API_KEY='<TENANT_API_KEY>'
```

### Chat Completion

```bash
curl -sS "$SUIGATE_BASE_URL/v1/chat/completions" \
  -H "Authorization: Bearer $SUIGATE_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "<PUBLIC_MODEL_ID>",
    "messages": [
      {"role": "user", "content": "Introduce Suigate in one sentence."}
    ],
    "stream": false
  }'
```

### Streaming Completion

```bash
curl -N "$SUIGATE_BASE_URL/v1/chat/completions" \
  -H "Authorization: Bearer $SUIGATE_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "<PUBLIC_MODEL_ID>",
    "messages": [
      {"role": "user", "content": "Tell me about AI gateways."}
    ],
    "stream": true
  }'
```

### OpenAI Python SDK

```python
from openai import OpenAI

client = OpenAI(
    base_url="http://localhost:8080/v1",
    api_key="<TENANT_API_KEY>",
)

response = client.chat.completions.create(
    model="<PUBLIC_MODEL_ID>",
    messages=[
        {"role": "user", "content": "Hello from Suigate"}
    ],
)

print(response.choices[0].message.content)
```

### Ollama Native API

```bash
curl -N "$SUIGATE_BASE_URL/api/chat" \
  -H "Authorization: Bearer $SUIGATE_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "<PUBLIC_MODEL_ID>",
    "messages": [
      {"role": "user", "content": "Hello"}
    ],
    "stream": true
  }'
```

### Health Checks

```bash
curl http://localhost:8080/healthz
curl http://localhost:8080/readyz
```

## License

Suigate is released under the MIT License.

Copyright (c) 2026 Suigate contributors.

## Contact

If you find this project useful or have suggestions, feel free to open an issue or submit a pull request.

Email: ggfugg8@icloud.com

---

<a id="简体中文"></a>

# 简体中文

## 项目介绍

Suigate 是一个多租户、可观测的 **AI 模型网关及管理平台**。它在应用与模型服务之间提供统一的接入入口，让团队可以用同一套租户、API Key、路由和计费规则管理多个模型后端。

当业务从单个模型扩展为多个 Provider 时，通常会遇到不同后端协议和地址不统一、API Key 分散、租户访问控制不足、模型切换复杂，以及 Token 用量和成本难以核对等问题。

Suigate 将这些能力整合到三个组件中：

- **Gateway**：数据面。负责租户 API Key 鉴权、限流、每日配额、模型路由、上游转发、流式响应和 Token 用量记录。
- **Admin**：控制面。提供租户、API Key、Provider、模型映射、模型价格、用量、用户与权限等管理 API。
- **Web**：可视化管理控制台。用于管理平台配置，并提供模型调试页面，通过租户 API Key 直接调用 Gateway。

Suigate 适用于自建或混合模型集群，可以统一接入 Ollama、vLLM 和其他 OpenAI 兼容服务，并为不同租户配置独立的访问凭证和配额。

## 界面预览

以下截图取自当前 Web 前端。截图中的业务数值、租户名称和验证码为本地演示数据。Web 当前沿用的界面品牌为 **Ranrix Admin**。

### 运营仪表盘

 <p align="center">
  <img src="docs/screenshots/suigate-dashboard-light-v2.png" alt="dashboard-light" width="90%">

  <img src="docs/screenshots/suigate-dashboard-dark-v2.png" alt="dashboard-dark" width="90%">
</p>

### 内容界面

 <p align="center">
  <img src="docs/screenshots/suigate-provider-light-v2.png" alt="dashboard-light" width="380">

  <img src="docs/screenshots/suigate-provider-dark-v2.png" alt="dashboard-dark" width="380">
</p>
 <p align="center">
  <img src="docs/screenshots/suigate-models-light-v2.png" alt="dashboard-light" width="380">

  <img src="docs/screenshots/suigate-models-dark-v2.png" alt="dashboard-dark" width="380">
</p>
 <p align="center">
  <img src="docs/screenshots/suigate-tenant-light-v2.png" alt="dashboard-light" width="380">

  <img src="docs/screenshots/suigate-tenant-dark-v2.png" alt="dashboard-dark" width="380">
</p>
 <p align="center">
  <img src="docs/screenshots/suigate-usage-light-v2.png" alt="dashboard-light" width="380">

  <img src="docs/screenshots/suigate-usage-dark-v2.png" alt="dashboard-dark" width="380">
</p>

## 核心功能

| 能力 | 说明 |
| --- | --- |
| 租户管理 | 租户是配额和统计的基本单位。支持配置 `rps`、`burst`、`daily_cap`，并可启用或暂停租户。`daily_cap = 0` 表示不限制每日请求数。 |
| API Key | 生成 `sui_<64 位十六进制随机数>` 格式的密钥，明文只在创建时返回一次，数据库只保存 SHA-256 哈希。 |
| Provider 管理 | 支持 `openai-compatible` 和 `ollama`，可配置 Endpoint、凭证和启停状态。Provider 凭证使用 AES-256-GCM 加密存储。 |
| 模型目录 | 维护公开模型 ID、展示名、描述和启用状态，客户端无需感知真实 Provider 和上游模型名称。 |
| 模型映射与路由 | 一个公开模型可以映射到多个 Provider，支持上游模型 ID、优先级和权重配置。 |
| 故障隔离 | 映射连续收到上游 `5xx` 后进入熔断冷却，随后通过真实流量探测恢复。 |
| OpenAI 兼容接入 | 支持 `/v1/chat/completions`、`/v1/completions`、`/v1/embeddings`，包括流式响应。 |
| 用量统计与计费 | 从 OpenAI 或 Ollama 响应中提取 Token 用量，根据模型价格计算费用，并记录请求明细。 |
| 限流与每日配额 | 使用 Redis 令牌桶限制请求速率和突发量，每日配额采用先预占、失败后退回的方式。 |
| RBAC 与安全 | 支持 JWT、登录验证码、接口限流、bcrypt 密码哈希及基于角色/菜单的 API 权限校验。 |
| 可观测性 | 提供结构化日志、请求 ID、Prometheus 指标、健康检查和优雅停机。 |
| 可视化运营 | 提供运营仪表盘、调用趋势、Provider 健康状态、最近调用、用量明细、模型价格和模型调试页面。 |

## 路由模式

Gateway 支持两种互斥的路由来源：

1. **Admin 动态模型目录（推荐）**

   设置 `MODEL_REGISTRY_ENABLED=true`。

   Gateway 从 PostgreSQL 加载已启用的模型、映射和 Provider，并定期刷新。默认刷新间隔为 10 秒。刷新失败时继续使用上一份成功快照。

2. **YAML 静态路由**

   设置 `MODEL_REGISTRY_ENABLED=false`。

   Gateway 使用 `config/config.yaml` 中的 `models[]` 配置，模型名称需要与上游服务名称一致，不会进行模型名改写。

Gateway 负责鉴权、路由、限流与转发，**不负责协议翻译**。调用 `/v1/*` 接口应选择 OpenAI 兼容后端，调用 Ollama 原生 `/api/*` 接口则应选择 Ollama 后端。

## 系统架构

```mermaid
flowchart LR
    Client[业务应用 / OpenAI SDK]
    Web[Web 管理控制台<br/>Vue 3]

    subgraph Suigate[Suigate 平台]
        Admin[Admin 控制面<br/>Go · Gin · 2027]
        Gateway[Gateway 数据面<br/>Go · Gin · 8080]
    end

    PG[(PostgreSQL)]
    Redis[(Redis)]
    Provider[模型后端<br/>OpenAI 兼容 / vLLM / Ollama]

    Web -->|管理 API| Admin
    Web -->|模型调试| Gateway
    Client -->|租户 API Key| Gateway

    Admin --> PG
    Admin --> Redis
    Gateway --> PG
    Gateway --> Redis
    Gateway -->|HTTP / SSE| Provider
    Gateway -.->|用量记录| PG
```

### 组件说明

| 组件 | 默认地址 | 主要职责 |
| --- | --- | --- |
| **Admin** | `http://localhost:2027` | 登录与 RBAC、租户/API Key/Provider/模型/价格管理、用量统计。 |
| **Gateway** | `http://localhost:8080` | API Key 鉴权、限流与配额、模型路由、推理转发和用量采集。 |
| **Web** | `http://localhost:5173` | 可视化管理界面和模型调试页面。 |

启用动态模型目录时，Admin 和 Gateway 应连接同一个 PostgreSQL 数据库。如果 Provider 保存了凭证，两者还必须配置相同的 `PROVIDER_CREDENTIAL_KEY`。

## 技术栈

| 层次 | 技术 |
| --- | --- |
| Admin | Go、Gin、GORM、PostgreSQL、Redis、Zap、JWT、bcrypt |
| Gateway | Go、Gin、pgx、go-redis、Prometheus、slog、YAML |
| Web | Vue 3、TypeScript、Vite、Element Plus、Pinia、Vue Router、Vue I18n、ECharts、Axios |
| 数据与中间件 | PostgreSQL、Redis |
| 可观测性 | Prometheus、结构化日志、健康检查、优雅停机 |

## 环境要求

| 依赖 | 版本与说明 |
| --- | --- |
| Go | Gateway 要求 Go 1.25+；Admin 使用 Go 1.26，并指定 toolchain 1.27.5。 |
| Node.js | 20.19+ 或 22.12+ |
| PostgreSQL | 建议 14 及以上 |
| Redis | 建议 6 及以上 |
| 模型后端 | 至少一个可访问的 Ollama、vLLM 或 OpenAI 兼容服务 |

默认本地端口：Admin `2027`、Gateway `8080`、Web `5173`。

## 数据库初始化

创建 PostgreSQL 数据库后，执行初始化脚本：

```text
admin/migrations/0001_init.sql
```

该脚本是当前版本的整合初始化基线，负责创建 Suigate 所需的数据表、索引、触发器，以及初始角色、菜单权限和管理员账号。

全新数据库只需要执行这一份 SQL 脚本，无需再执行其他历史 SQL 文件。

## 配置说明

Suigate 的 Admin、Gateway 和 Web 分别使用独立配置文件。

| 文件 | 所属组件 | 作用 |
| --- | --- | --- |
| `admin/config/app.ini` | Admin | 非敏感配置，包括运行模式、端口、数据库地址、Redis 地址和备份目录。 |
| `admin/.env` | Admin | JWT 密钥、数据库密码、Redis 密码、Provider 凭证加密密钥。 |
| `gateway/config/config.yaml` | Gateway | Gateway 运行参数和静态路由配置。 |
| `gateway/.env` | Gateway | 数据库、Redis、模型目录及 Provider 凭证配置。 |
| `web/.env.development` | Web | 开发环境公开 API 地址。 |
| `web/.env.production` | Web | 构建时使用的公开 API 地址。 |

### Admin 配置

进入 Admin 目录，复制环境变量示例：

```bash
cp .env.example .env
```

`admin/config/app.ini` 用于非敏感配置：

```ini
RUN_MODE = debug

[app]
PAGE_SIZE = 20

[server]
HTTP_PORT = 2027
READ_TIMEOUT = 60
WRITE_TIMEOUT = 60

[database]
TYPE = postgres
NAME = suigate
USER = suigate
HOST = 127.0.0.1
PORT = 5432
SSLMODE = disable
TABLE_PREFIX = sui_
RDBHOST = 127.0.0.1:6379
RDBDB = 0

[backup]
DIR = backup
```

`admin/.env` 用于敏感配置：

```dotenv
JWT_SECRET=<至少32字节的随机密钥>
POSTGRES_PASSWORD=<数据库密码>
REDIS_PASSWORD=

# Base64 编码的 32 字节加密密钥
PROVIDER_CREDENTIAL_KEY=<Base64编码密钥>
```

启用 Provider 凭证存储时，Admin 和 Gateway 必须使用相同的 `PROVIDER_CREDENTIAL_KEY`。

### Gateway 配置

进入 Gateway 目录：

```bash
cp .env.example .env
```

动态模型目录模式的配置示例：

```dotenv
GATEWAY_PORT=8080
LOG_LEVEL=info
LOG_FORMAT=text

REDIS_ADDR=127.0.0.1:6379
REDIS_PASSWORD=
REDIS_DB=0

POSTGRES_HOST=127.0.0.1
POSTGRES_PORT=5432
POSTGRES_USER=suigate
POSTGRES_PASSWORD=<数据库密码>
POSTGRES_DB=suigate
POSTGRES_SSLMODE=disable

MODEL_REGISTRY_ENABLED=true
MODEL_REGISTRY_DSN=
MODEL_REGISTRY_REFRESH_SECONDS=10

USAGE_SPOOL_PATH=./data/usage-spool.jsonl

PROVIDER_CREDENTIAL_KEY=<与Admin相同的密钥>
```

`MODEL_REGISTRY_DSN` 留空时，Gateway 复用自身的 PostgreSQL 连接配置。只有模型目录位于独立数据库时才需要填写。

### Web 配置

Web 使用 Vite 环境变量：

- `VITE_API_BASE_URL`
- `VITE_AUTH_BASE_URL`
- `VITE_GATEWAY_BASE_URL`

`VITE_*` 变量会被打包进前端代码，只能存放公开地址，不能放置密钥。

## 本地启动

先启动 PostgreSQL 和 Redis，并完成数据库初始化。

### 1. 启动 Admin

```bash
cd admin
go mod download
go run .
```

Admin 默认监听 `http://localhost:2027`。

### 2. 启动 Gateway

```bash
cd gateway
go mod download
go run .
```

Gateway 默认监听 `http://localhost:8080`。

使用 `go run .` 启动整个包，不要使用 `go run main.go`。

### 3. 启动 Web

```bash
cd web
npm ci
npm run dev
```

浏览器打开 `http://localhost:5173`。

### 4. 配置第一个模型

1. 登录 Web 管理控制台。
2. 在 Provider 管理中创建 Provider，填写上游服务地址。
3. 在模型管理中创建公开模型 ID，并添加 Provider 映射。
4. 如果需要计费，在模型价格中配置输入和输出价格。
5. 在租户管理中创建租户并设置限流和配额。
6. 为租户创建 API Key。
7. 在模型调试页面或使用下方 API 示例测试推理。

## 默认管理员账号

| 项目 | 默认值 |
| --- | --- |
| 用户名 | `admin` |
| 初始密码 | `888888` |
| 角色 | `super_admin` |

初始密码仅用于本地初始化，首次登录后请立即修改，不要在共享或可公开访问的环境中继续使用。

## API 使用示例

所有推理请求都发送到 **Gateway**，而不是 Admin。

先设置 Gateway 地址和租户 API Key：

```bash
export SUIGATE_BASE_URL=http://localhost:8080
export SUIGATE_API_KEY='<TENANT_API_KEY>'
```

### OpenAI 兼容：非流式对话

```bash
curl -sS "$SUIGATE_BASE_URL/v1/chat/completions" \
  -H "Authorization: Bearer $SUIGATE_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "<PUBLIC_MODEL_ID>",
    "messages": [
      {"role": "user", "content": "用一句话介绍 Suigate。"}
    ],
    "stream": false
  }'
```

### OpenAI 兼容：流式响应

```bash
curl -N "$SUIGATE_BASE_URL/v1/chat/completions" \
  -H "Authorization: Bearer $SUIGATE_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "<PUBLIC_MODEL_ID>",
    "messages": [
      {"role": "user", "content": "介绍一下 AI Gateway。"}
    ],
    "stream": true
  }'
```

### OpenAI Python SDK

```python
from openai import OpenAI

client = OpenAI(
    base_url="http://localhost:8080/v1",
    api_key="<TENANT_API_KEY>",
)

response = client.chat.completions.create(
    model="<PUBLIC_MODEL_ID>",
    messages=[
        {"role": "user", "content": "Hello from Suigate"}
    ],
)

print(response.choices[0].message.content)
```

### Ollama 原生接口

```bash
curl -N "$SUIGATE_BASE_URL/api/chat" \
  -H "Authorization: Bearer $SUIGATE_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "<PUBLIC_MODEL_ID>",
    "messages": [
      {"role": "user", "content": "你好"}
    ],
    "stream": true
  }'
```

### 健康检查

```bash
curl http://localhost:8080/healthz
curl http://localhost:8080/readyz
```

## License

Suigate 基于 MIT License 开源。

Copyright (c) 2026 Suigate contributors.

## 联系方式

如果你觉得这个项目对你有帮助，欢迎 Star、提交 Issue 或 PR。

Email: ggfugg8@icloud.com