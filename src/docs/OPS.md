# model-gateway 运维手册

面向部署与排障。开发/配置说明见 [README](../README.md)，迭代计划见 [ROADMAP](ROADMAP.md)。

---

## 1. 部署

### 1.1 生产（Docker Compose）

```yaml
services:
  model-gateway:
    image: ghcr.io/ccy-max/model-gateway:latest   # 或固定版本 :0.15.0
    container_name: model-gateway
    ports: ["2325:8080"]
    volumes: ["model-gateway-data:/app/data"]
    environment:
      GW_ADMIN_PASSWORD: "${GW_ADMIN_PASSWORD}"
      GW_API_KEY: "${GW_API_KEY}"
      LOG_LEVEL: info
      TZ: Asia/Shanghai
    restart: unless-stopped
    healthcheck:
      test: ["CMD", "wget", "-qO-", "http://127.0.0.1:8080/health"]
      interval: 30s
      timeout: 5s
      retries: 3
volumes:
  model-gateway-data:
    external: true     # 复用既有卷，避免重建丢配置
```

```bash
docker compose up -d
curl -s http://127.0.0.1:2325/health        # 期望 {"status":"ok","db":"ok",...}
```

### 1.2 首次配置

面板 `http://<host>:2325/` 登录后，按 **供应商 → 平台模型 → 客户端密钥** 顺序配置：

1. 供应商：Base URL + 至少一把 key（可多把组成密钥池）
2. 平台模型：对外名 + 成员（供应商›模型）+ 权重/优先级；在「供应商 → 模型列表」铅笔图标可设模型定价（美元 / 百万 tokens）
3. 客户端密钥：`sk-...`，可限定可用模型、日/月 token 与费用配额、速率限制、过期时间（默认 0 = 不限，升级后旧密钥行为不变）

### 1.3 数据与备份

| 路径（容器内） | 内容 |
|---|---|
| `/app/data/data.json` | 全部配置（供应商/平台模型/客户端密钥/设置） |
| `/app/data/data.json.bak` | 上一次保存的配置备份（自动） |
| `/app/data/gateway.db` | 请求日志 + 每日统计（SQLite，WAL） |

```bash
# 备份（推荐每日）
docker run --rm -v model-gateway-data:/data -v "$PWD:/out" alpine \
  sh -c 'cp /data/data.json /out/data-$(date +%F).json; cp /data/gateway.db /out/gateway-$(date +%F).db'

# 或直接导出配置 JSON（含密钥，注意保密）
curl -s -b cookie.txt http://127.0.0.1:2325/admin/api/config/export > config-backup.json
```

---

## 2. 升级

```bash
# 1) 先看变更
git -C /path/to/model-gateway log --oneline <旧tag>..<新tag>

# 2) 拉新镜像并重建
docker compose pull model-gateway
docker compose up -d --force-recreate model-gateway

# 3) 验证
curl -s http://127.0.0.1:2325/health          # version 应为新版本
GW_ADMIN_PASSWORD=xxx ./scripts/smoke.sh http://127.0.0.1:2325
```

DB 迁移是**自动且幂等**的（启动时补列/补索引，重复执行不报错），无需手工 SQL。

---

## 3. 回滚

镜像 tag 回退即可，配置与日志不受影响（数据在卷里）。

```bash
# 方式 A：compose 里把 image 固定版本改回去
sed -i 's#model-gateway:.*#model-gateway:0.14.0#' docker-compose.yml
docker compose up -d --force-recreate model-gateway
curl -s http://127.0.0.1:2325/health   # 确认 version 已回到旧版
```

```bash
# 方式 B：临时用旧 tag 起一个影子实例在测试端口演练（不影响生产）
docker run -d --name mg-rollback-test -p 2326:8080 \
  -e GW_ADMIN_PASSWORD=test -v model-gateway-data:/app/data \
  ghcr.io/ccy-max/model-gateway:0.14.0
curl -s http://127.0.0.1:2326/health
docker rm -f mg-rollback-test
```

> 回滚注意事项：新版若新增了 DB 列/索引，旧版代码仍可正常读取（只多出未知列），无需回退 DB。
> 若新版改动了配置结构，可用 `data.json.bak` 恢复上一版配置。

---

## 4. 常见故障排查

### 4.1 上游连不上（最常见）

先跑面板「诊断」按钮，或在「供应商」页点「诊断」，它会分三步定位：

| 诊断结果 | 含义 | 处理 |
|---|---|---|
| DNS 解析失败 | 域名不存在 / 容器 DNS 问题 | 检查 Base URL 拼写；容器内 `nslookup` |
| **TCP 连接超时** | 网络不通（**不是鉴权问题**） | 见下方 4.2 |
| TCP 通但 HTTP 401/403 | 服务可达，鉴权失败 | 检查 key；需要额外头时配「模型目录请求头」 |
| TCP 通但 HTTP 404 | 路径不对 | 确认 Base URL 是否含正确 `/v1` |
| HTTP 超时 | 上游响应过慢 | 调大首字超时，或检查链路质量 |

### 4.2 【实战案例】容器访问宿主 LAN IP 被拦

**症状**：供应商 Base URL 填 `http://<HOST_LAN_IP>:8001`，宿主机 `curl` 秒通，但网关报
`context deadline exceeded (Client.Timeout exceeded while awaiting headers)`。

**根因**：网关跑在容器里，访问**宿主 LAN IP** 的流量被 NAS 防火墙拦掉；容器访问自己映射的端口同样超时。

**判定方法**：

```bash
# 宿主机上（正常）
curl -m 5 http://<HOST_LAN_IP>:8001/v1/models

# 容器内（超时 = 被拦）
docker exec model-gateway wget -qO- -T 5 http://<HOST_LAN_IP>:8001/v1/models
docker exec model-gateway wget -qO- -T 5 http://<HOST_LAN_IP>:2325/health   # 连自己都超时 → 证实
```

**解决**：改用**容器名**直连（走 Docker 内网）。

```bash
# 若目标容器在不同网络，先接入同一网络
docker network connect my-pm_default <目标容器名>
# 网关容器内验证
docker exec model-gateway wget -qO- -T 5 http://<目标容器名>:<端口>/v1/models
```

Base URL 改成 `http://<目标容器名>:<端口>` 即可。

### 4.3 【实战案例】跨 docker network 不通

**症状**：两个容器都正常，但网关用容器名访问目标时报
`wget: bad address '<name>'` 或按 IP 访问超时。

**根因**：两个容器在**不同**的 Docker 网络里（如一个在默认 `bridge`，一个在自定义网络），DNS 与路由都不通。

**判定**：

```bash
docker inspect <目标容器> --format '{{range $k,$v := .NetworkSettings.Networks}}{{$k}} {{end}}'
docker inspect model-gateway  --format '{{range $k,$v := .NetworkSettings.Networks}}{{$k}} {{end}}'
# 两个列表没有交集 → 跨网
```

**解决**：`docker network connect <网关所在网络> <目标容器>`（无需重建容器，不影响运行中服务）。

### 4.4 请求失败但不知道原因

点日志页或统计页「最近结果」徽章 → 弹窗看 HTTP 状态码 + 上游原始响应；
点「复制诊断 JSON」可把完整诊断贴给他人。

若显示「未保存报文」，说明当时未开调试模式（失败记录仍会保存状态码与上游错误响应）。

### 4.5 所有密钥都 429 / 全部失败

- 面板「供应商 → 密钥」看每把 key 的 **24h 调用/成功/失败** 与冷却状态
- 「健康概览」看成功率与最近错误
- 日志页按 `status=1` 筛选，按错误关键词搜索

### 4.6 面板打不开 / 登录慢

```bash
curl -s http://127.0.0.1:2325/health     # 进程是否活着
docker logs --tail 100 model-gateway     # 看 [req] 与 [panic] 日志
```

面板与管理接口已禁用长连接（`Connection: close`），若仍慢，多半是链路问题而非服务端。
`LOG_LEVEL=debug` 可看到更详细日志。

---

## 5. 观测

### 5.1 健康检查

```bash
curl -s 'http://127.0.0.1:2325/health'          # 基础：db/uptime/计数，<10ms
curl -s 'http://127.0.0.1:2325/health?deep=1'   # 深检：探测各供应商 GET /models（30s 缓存）
```

返回 `db=error` 且 HTTP 503 表示数据库不可用。

### 5.2 Prometheus 指标

`GET /metrics`：`gw_requests_total`、`gw_tokens_total`、`gw_request_duration_seconds`、
`gw_ttft_seconds`、`gw_provider_up`、`gw_provider_breaker_open`、`gw_provider_exhausted`。

```yaml
scrape_configs:
  - job_name: model-gateway
    static_configs: [{ targets: ['<GATEWAY_HOST>:2325'] }]
```

### 5.3 日志级别

`LOG_LEVEL=debug|info|warn|error`（默认 info）。结构化输出形如：

```
time=2026-12-05T12:30:00+08:00 level=INFO msg="[chat] 完成" req_id=r-abc123 model=m1 status=200 duration_ms=1203 attempts=1
```

`grep 'req_id=r-abc123'` 可串起一次请求的全部记录。

---

## 6. 安全

- 管理密码只放环境变量或 `.env`（已 gitignore），不要提交
- 面板暴露公网时**必须**加 HTTPS 反代（nginx/Caddy），并考虑 IP 白名单
- `/metrics` 无鉴权（设计为 LAN 内开放），公网暴露前需在网络层限制
- 定期用「设置 → 配置备份」导出并离线保存（含密钥，注意保管）
