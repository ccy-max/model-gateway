# model-gateway

> 把多家 OpenAI 兼容的上游供应商聚合成**统一的本地模型入口**，带密钥池轮换、多层故障转移、负载策略、用量统计与可视化面板。

单二进制 / 单容器部署，配置与日志零外部依赖（JSON + SQLite）。

---

## 为什么用它

| 痛点 | 本网关切法 |
|---|---|
| 十几个上游账号，客户端要记一堆 base_url/key | 只暴露一个 `base_url` + 一个 `sk-` 客户端密钥 |
| 某家限流/欠费，业务直接挂 | 成员级故障转移 + 供应商熔断 + 额度耗尽自动跳过 |
| 不知道钱花在哪、谁在失败 | 按供应商/模型/key 的 token 与错误统计，失败可弹窗看上游原文 |
| 多 key 手动轮换很烦 | 密钥池按权重/优先级/并发/时间窗自动调度 |

---

## 架构

```
客户端 (OpenAI 协议)
   │  Authorization: Bearer sk-xxx  ← 网关自己的客户端密钥
   ▼
┌────────────────────────────────────────────────────┐
│  model-gateway                                     │
│                                                    │
│  ① 平台模型层（对外模型名 = 业务名，可带别名）      │
│     ├─ 成员 A：provider-1 / model-x   weight 5 prio 0│
│     ├─ 成员 B：provider-2 / model-y   weight 1 prio 1│
│     └─ 负载策略：round-robin / sticky / least-inflight│
│                      │                             │
│  ② 供应商层（BaseURL / 代理 / 超时覆盖 / 模型请求头）│
│     └─ 熔断、402 额度耗尽跳过                        │
│                      │                             │
│  ③ 密钥池层（每把 key 独立配置）                     │
│     └─ 权重 · 优先级 · 最大并发 · 时间窗限流 · 冷却   │
│                      │                             │
└──────────────────────┼─────────────────────────────┘
                       ▼
            上游供应商（OpenAI 兼容 API）
```

三层各有自己的负载/容错策略：

- **平台模型**：`strategy` + `sticky_limit` + `max_retry_members`
- **供应商**：`proxy`、超时覆盖、熔断（连续失败 N 次）、402 额度耗尽跳过
- **密钥池**：`key_strategy` + `key_sticky_limit` + `key_max_retry`，每把 key 的 `weight/priority/max_inflight/rate_limit`

---

## 快速开始

### Docker

```yaml
services:
  model-gateway:
    image: ghcr.io/ccy-max/model-gateway:latest
    ports: ["2325:8080"]
    volumes: ["model-gateway-data:/app/data"]
    environment:
      GW_ADMIN_PASSWORD: "换成你的面板密码"
      GW_API_KEY: "sk-换成你的客户端密钥"
      LOG_LEVEL: info
      TZ: Asia/Shanghai
    restart: unless-stopped
volumes:
  model-gateway-data:
```

```bash
docker compose up -d
curl http://127.0.0.1:2325/health
```

### 环境变量

| 变量 | 默认 | 说明 |
|---|---|---|
| `GW_PORT` | `8080` | 监听端口 |
| `GW_HOST` | `0.0.0.0` | 监听地址 |
| `GW_DATA_PATH` | `/app/data/data.json` | 配置文件路径（SQLite 同目录） |
| `GW_ADMIN_PASSWORD` | — | 首启播种的面板密码 |
| `GW_API_KEY` | — | 首启播种的客户端密钥 |
| `GW_UPSTREAM_QODER_URL` / `_KEY` | — | 首启播种一个上游供应商（可选） |
| `LOG_LEVEL` | `info` | `debug` / `info` / `warn` / `error` |

---

## 配置项（与 `Settings` 结构体一一对应）

| JSON 字段 | 默认 | 范围 | 说明 |
|---|---|---|---|
| `chat_timeout_seconds` | 600 | 10~1800 | 单次对话总超时（含流式传输） |
| `models_timeout_seconds` | 15 | >0 | 拉取上游模型目录超时 |
| `first_byte_timeout_sec` | 120 | 0=关闭 | 首字节超时，超时后自动重试 |
| `stall_timeout_sec` | 300 | 0=关闭 | 流中停滞超时，只中止不重试 |
| `timeout_retries` | 1 | 0~3 | 同 key 超时重试次数 |
| `pre_commit_heartbeat_sec` | 5 | -1=关闭, 0~60 | 首字前 SSE 心跳间隔 |
| `cooldown_base_seconds` | 10 | >0 | 密钥失败冷却基数（指数退避） |
| `cooldown_max_seconds` | 600 | >0 | 密钥冷却上限 |
| `exhausted_cooldown_seconds` | 1800 | 60~86400 | 上游 402 后整家跳过时长 |
| `debug_payloads` | false | — | 记录完整请求/响应报文到日志 |
| `log_retention_days` | 30 | 1~3650 | 请求日志保留天数 |
| `sticky_max_entries` | 8192 | 100~1000000 | 会话粘性内存条目上限 |
| `health_window_minutes` | 60 | 1~1440 | 供应商健康看板统计窗口 |

### 供应商（Provider）关键字段

| 字段 | 说明 |
|---|---|
| `base_url` | 上游地址，自动补 `/v1` |
| `proxy` | `http/https/socks5` 代理，留空直连（须容器网络可达） |
| `first_byte_timeout_sec` / `stall_timeout_sec` / `timeout_retries` | 覆盖全局超时，`0`=跟随全局，`-1`=关闭 |
| `key_strategy` | `round-robin`（默认）/ `least-inflight` / `sticky` |
| `key_sticky_limit` | 仅 sticky：同会话连续命中同一 key 的次数上限 |
| `key_max_retry` | 一次请求最多尝试几把 key，默认 5 |
| `models_headers` | 拉取 `/models` 时附加的自定义请求头（可覆盖 `Authorization`） |

### 密钥（ProviderKey）

`weight`（分流权重）· `priority`（越小越优先，同组内才按策略分流）· `max_inflight`（并发上限）· `rate_limit` + `rate_window_sec`（滑动窗口限流）· `disabled`

### 客户端密钥（APIKey）与定价

- 客户端密钥：`note`（备注）· `models`（可用模型白名单）· `daily/monthly_token_limit` · `daily/monthly_cost_micros` · `rate_limit` + `rate_window_sec` · `expires_at`（Unix 秒）。配额与限流按业务请求（`final=1`）统计，超配额返回 429 并带 `Retry-After`。
- 供应商模型定价 `ProviderModel.pricing`：`input_price` / `output_price` / `cached_input_price`，单位**微美元 / 百万 tokens**（面板按「美元 / 百万 tokens」录入）。费用落库 `cost_micros`（微美元），未定价记 0。

---

## API 端点

### 对外（OpenAI 兼容，需客户端密钥）

| 方法 | 路径 | 说明 |
|---|---|---|
| POST | `/v1/chat/completions` | 对话（流式/非流式），参数全透传 |
| GET | `/v1/models` | 按密钥授权范围返回可用模型 |
| GET | `/health` | 基础健康（`db`、`uptime`）；`?deep=1` 探测上游（30s 缓存） |
| GET | `/metrics` | Prometheus 文本指标 |

### 管理（需面板登录 Cookie）

| 方法 | 路径 | 说明 |
|---|---|---|
| POST | `/admin/api/login` `/logout` | 会话管理（同 IP 5 次失败锁 60s） |
| — | `/admin/api/providers` `/{id}` `/{id}/status` | 供应商 CRUD 与启停 |
| POST | `/admin/api/providers/batch` | 批量启停 |
| GET | `/admin/api/providers/health` | 健康看板（并发/冷却/成功率/成员命中） |
| POST | `/admin/api/providers/{id}/diagnose` | 连通性诊断（DNS→TCP→HTTP 三步） |
| — | `/admin/api/providers/{id}/models[/remote|/import]` | 模型目录与导入 |
| — | `/admin/api/providers/{id}/keys` `/{key}` | 密钥池（含 24h 统计） |
| — | `/admin/api/platform-models[/{id}]` | 平台模型与成员 |
| GET | `/admin/api/stats` | 统计（按范围汇总 + 明细 + 最近请求，含 `cost_micros`） |
| GET | `/admin/api/logs` | 日志分页（`model`/`provider_id`/`status`/`from`/`to`/`q`/`up_key`/`client_key`） |
| GET | `/admin/api/logs/export` | 按同一筛选导出 CSV（UTF-8 BOM） |
| — | `/admin/api/keys[/{key}]` | 客户端密钥（备注 + 可用模型白名单） |
| — | `/admin/api/settings` | 全局设置读写 |
| GET/POST | `/admin/api/config/export` `/import` | 配置备份与还原 |

---

## 最小可用示例

```bash
BASE=http://127.0.0.1:2325
KEY=sk-你的客户端密钥

# 1) 建供应商（含密钥池与负载策略）
curl -s -X POST $BASE/admin/api/providers \
  -b cookie.txt -H 'Content-Type: application/json' -d '{
  "name": "my-upstream",
  "base_url": "https://api.example.com",
  "key_strategy": "sticky",
  "key_sticky_limit": 20,
  "key_max_retry": 3,
  "models_headers": {"X-Api-Key": "额外鉴权头（如该上游需要）"},
  "keys": [
    {"key": "sk-up-1", "note": "主", "weight": 5, "priority": 0, "max_inflight": 8},
    {"key": "sk-up-2", "note": "备", "weight": 1, "priority": 1, "max_inflight": 4}
  ]
}'

# 2) 调用（与 OpenAI SDK 完全一致，只换 base_url）
curl -s $BASE/v1/chat/completions -H "Authorization: Bearer $KEY" \
  -H 'Content-Type: application/json' -d '{
  "model": "你的平台模型名",
  "messages": [{"role":"user","content":"hi"}],
  "stream": false
}'
```

---

## 开发

```bash
go vet ./...
go test ./gateway/... -count=1      # CI 里跑 -race
go build -o /tmp/mg ./cmd/gateway
node --test gateway/web/*.test.js   # 前端纯函数测试
```

发版：`git tag vX.Y.Z && git push origin main vX.Y.Z` → GitHub Actions 跑 test → 6 平台二进制 → buildx 多架构推送 GHCR。
运维手册见 [docs/OPS.md](docs/OPS.md)，迭代计划见 [docs/ROADMAP.md](docs/ROADMAP.md)（第二轮：[docs/ROADMAP_V2.md](docs/ROADMAP_V2.md)）。

---

## 历史沿革

本项目由上游 `qoder2api`（Qoder → OpenAI 兼容桥）演进而来，保留了其 OpenAI 兼容层与流式实现，并在其上重建了平台模型/供应商/密钥池三层路由与运维面板。
