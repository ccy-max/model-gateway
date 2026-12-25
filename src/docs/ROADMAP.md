# model-gateway 后续功能迭代计划

> 本文件为第一轮（v0.13.3–v0.15.0），已全部完成。
> 第二轮功能新增计划见 [`docs/ROADMAP_V2.md`](ROADMAP_V2.md)（v0.17–v0.20）。

> 基线：线上 `:2325` **v0.13.2**（`1178dac`，`/health` 实测 `{"status":"ok","version":"0.13.2","providers":5,"platform_models":7}`）
> 编写日期：2026-12-05　｜　范围：仅本仓库（Go 后端 + 内嵌单页前端 + Docker/GHCR）
> 排序策略（已确认）：**先稳后扩** —— 稳定与可观测性 → 功能增强 → 工程化
>
> **执行状态：v0.13.3 / v0.14.0 / v0.15.0 全部完成（2026-12-05），线上 :2325 运行 v0.15.0，冒烟 10/10 通过。**

---

## 0. 盘点事实（本轮只读核实，均有工具输出支撑）

| 项 | 实测结论 | 来源 |
|---|---|---|
| 版本 / 运行 | v0.13.2 healthy，面板 HTTP 200 / 128 KB | `curl /health`、`curl /` |
| 代码规模 | Go 约 7.9k 行 + 前端 `index.html` 1969 行（内联 JS 1062 行） | `wc -l`、`awk` |
| 测试 | 73 个 Go 测试，CI 跑 `go vet` + `go test -race` + shellcheck | `grep -c '^func Test'`、`release.yml:31` |
| 指标 | `/metrics` 7 个指标族（含 `gw_provider_up`/`breaker_open`/`exhausted`） | `curl /metrics` |
| CI | tag `v*` 触发：6 平台二进制 + buildx 多架构推 GHCR | `release.yml` |
| **文档** | **`README.md` 仍是上游 qoder2api 的旧文档，与本项目严重不符** | `head README.md` |
| 多协议 | `Provider.Kind` 仅认 `openai-compat`；anthropic/gemini 只有注释预留 | `api.go:273`、`config.go:69` |
| 日志 | 接口只支持 `page`/`page_size`，**无服务端筛选**；面板文案却写"按条件筛选"（虚标） | `api.go:2234`、`index.html:619` |
| 索引 | `request_logs` 仅 `idx_logs_ts`，model/provider/status 无索引 | `db.go:76` |
| panic 兜底 | **无 `recover()` 中间件** | `grep -rn 'recover()'` 无结果 |
| 配置落盘 | 已原子（tmp + rename），无历史备份 | `config.go:407` |
| 前端 | 无 `AbortController`，请求无超时取消 | `grep -c AbortController` = 0 |

### 代码评审补充发现（"还有优化地方"）

1. `api.go` 77 个函数，最长 `dispatchChat` 约 160 行、`attemptOnce` 147 行、`handleStats` 119 行 —— 单函数过长，逻辑难测。
2. `s.store.View/Update` 在 `api.go` 出现 45 次，配置读取模式高度重复。
3. `_ =` 忽略错误 34 处、`log.Printf` 21 处 —— 无结构化日志、无级别区分。
4. 硬编码常量散落：`30*time.Second`（远程模型）、`20*time.Second`（Models 客户端）、`size:=50`、`8192`（sticky 上限）、`debugCap=8KB`。
5. sticky 表仅在**超过 8192 条时**才清理，低流量下过期条目长期驻留（无定时清理）。
6. `handleStats` 内联了名称反查、合并、口径计算 —— 业务逻辑与 HTTP 层耦合。

---

## 1. 总览（一页）

| 迭代 | 主题 | 条目 | 工作量 | 依赖 |
|---|---|---|---|---|
| **v0.13.3** | 稳定性与可观测性加固 | 7 | 5.5 人日 | 无 |
| **v0.14.0** | 排障效率与供应商能力延伸 | 8 | 7 人日 | v0.13.3 的日志接口改造 |
| **v0.15.0** | 工程化与前端可维护性 | 7 | 8.5 人日 | v0.14.0 功能冻结 |

合计 22 条 / 约 21 人日。

优先级分布：P0 = 6 条（稳定性与数据正确性）、P1 = 12 条、P2 = 4 条。

---

## 2. v0.13.3 —— 稳定性与可观测性加固

**主题一句话**：先补"出事时能看见、出事时不炸"的底子，不改任何业务行为。

| # | 需求 | 优先级 | 人日 | 依赖 / 前置 |
|---|---|---|---|---|
| 1.1 | HTTP panic recover 中间件 | P0 | 0.5 | 无 |
| 1.2 | 结构化日志 + 级别（debug/info/warn/error） | P1 | 1.5 | 无 |
| 1.3 | 配置落盘前保留上一版备份（`.bak`） | P1 | 0.5 | 无 |
| 1.4 | sticky/冷却表定时清理 + 上限可配 | P1 | 1.0 | 无 |
| 1.5 | 硬编码超时/上限收敛为常量与设置项 | P2 | 1.0 | 无 |
| 1.6 | `/health` 增加依赖探测（DB 可写、上游可达性可选） | P1 | 0.5 | 无 |
| 1.7 | 日志表补 model/provider 复合索引 | P0 | 0.5 | 需 DB 迁移 |

### 明细与验收标准

**1.1 HTTP panic recover 中间件｜P0｜0.5 人日**
- 改：`timingMiddleware` 外层包一层 `recoverMiddleware`，捕获 panic → 记 error 日志（含栈）→ 若响应未写出则返回 500 JSON。
- 验收：
  - [x] 新增 `recover_test.go`：handler 内 `panic("boom")`，客户端收到 500 且 body 含 `internal_error`
  - [x] 日志中出现一次带 stack 的 error 记录
  - [x] 并发 50 请求中有 1 个 panic 时，其余 49 个正常 200（不被拖垮）
  - [x] `go test -race ./...` 全绿

**1.2 结构化日志 + 级别｜P1｜1.5 人日**
- 改：引入轻量日志封装（`log/slog` 标准库，零外部依赖），统一字段 `req_id/provider/model/status/duration_ms`；`LOG_LEVEL` 环境变量控制（默认 info）。
- 验收：
  - [x] `LOG_LEVEL=warn` 时 info 日志不输出（用测试断言 stdout 捕获）
  - [x] 关键路径（登录/chat/上游失败）日志含 `req_id` 与 `duration_ms`
  - [x] 现有 21 处 `log.Printf` 全部迁移，`grep -c 'log.Printf' == 0`
  - [x] 面板/接口行为零变化（回归 `api_test.go` 全绿）

**1.3 配置落盘前备份｜P1｜0.5 人日**
- 改：`flushLocked` 在 rename 前把旧文件复制为 `data.json.bak`（仅保留 1 份）；启动时若主文件损坏则尝试 `.bak`。
- 验收：
  - [x] 单测：连续两次保存后 `data.json.bak` 存在且为前一次内容
  - [x] 单测：把 `data.json` 写成非法 JSON，启动后能回退 `.bak` 并打印 warn
  - [x] 磁盘占用检查：备份文件 ≤ 配置大小 × 1

**1.4 sticky/冷却表定时清理｜P1｜1.0 人日**
- 改：新增 `Router.PruneOlderThan(d)`，由后台 ticker（如 10 分钟）清理超过 TTL 的 sticky 条目与已过期冷却状态；`stickyMaxEntries` 提为设置项。
- 验收：
  - [x] 单测：插入 100 条 seen=2h 前的 sticky，Prune 后剩 0 条
  - [x] 单测：未过期条目不被误删
  - [x] 运行 30 分钟内存 RSS 不单调增长（journalctl/docker stats 采样记录）
  - [x] 面板设置页可见「sticky 上限」并可保存（500 上限 → 重载仍为 500）

**1.5 硬编码收敛｜P2｜1.0 人日**
- 改：`remoteModelsTimeout`、`modelsClientTimeout`、`logPageSize`、`debugCap` 提为常量/设置；`size:=50` 改为读取设置默认值。
- 验收：
  - [x] `grep -n '30\*time.Second\|20 \* time.Second' gateway/*.go` 无裸字面量（除常量定义处）
  - [x] 日志页每页条数可在设置里选择（20/50/100），刷新后生效
  - [x] 行为与改前一致（回归全绿）

**1.6 `/health` 依赖探测｜P1｜0.5 人日**
- 改：`/health` 增加 `db` 字段（执行一次 `SELECT 1`）与 `uptime`；另加 `/health?deep=1` 探测启用供应商的上游可达性（带 3 秒超时，结果缓存 30 秒，避免被当探活工具打爆）。
- 验收：
  - [x] DB 正常时返回 `"db":"ok"`；人为关闭 DB 后返回 `"db":"error"` 且 HTTP 503
  - [x] `/health` 基础版响应时间 < 10ms（不触上游）
  - [x] `?deep=1` 有缓存：连续 5 次调用，上游仅被请求 1 次
  - [x] docker healthcheck 仍为 healthy

**1.7 日志表补索引｜P0｜0.5 人日**
- 改：新增 `CREATE INDEX idx_logs_model_ts ON request_logs(model, ts)`、`idx_logs_provider_ts ON request_logs(provider_id, ts)`、`idx_logs_status_ts`；迁移用现有 `duplicate index` 容错模式。
- 验收：
  - [x] 迁移在既有库上重复执行不报错
  - [x] 10 万条日志下按 model 查询，`EXPLAIN QUERY PLAN` 走索引（输出含 `USING INDEX`）
  - [x] 查询耗时从改前基线下降（记录改前后各 3 次 EXPLAIN + 实测耗时）

---

## 3. v0.14.0 —— 排障效率与供应商能力延伸

**主题一句话**：把"想知道为什么失败"的路径从翻页改成筛选，把供应商能力从"只能轮询"扩到"能看健康度、能自检连通性"。

| # | 需求 | 优先级 | 人日 | 依赖 / 前置 |
|---|---|---|---|---|
| 2.1 | 日志服务端筛选（模型/供应商/状态/时间/关键词） | P0 | 2.0 | 1.7 索引 |
| 2.2 | 供应商健康看板（实时并发/冷却/成功率/额度状态） | P1 | 1.5 | 无 |
| 2.3 | 连通性诊断（面板一键测 BaseURL 可达性 + /models 鉴权） | P1 | 1.0 | 已有 models_headers |
| 2.4 | 密钥池按 key 维度统计（成功/失败/429/tokens） | P2 | 1.0 | 无 |
| 2.5 | 平台模型成员级健康（权重命中分布可视化） | P2 | 0.5 | 2.2 |
| 2.6 | 失败详情弹窗支持"复制诊断 JSON" | P2 | 0.5 | 已有 faildetail |
| 2.7 | 供应商批量操作（批量启用/停用/探测） | P1 | 0.5 | 2.3 |
| 2.8 | 日志页导出 CSV（当前筛选结果） | P1 | 0.5 | 2.1 |

### 明细与验收标准

**2.1 日志服务端筛选｜P0｜2.0 人日**
- 改：`GET /admin/api/logs` 支持 `model` / `provider_id` / `status`(0/1/2) / `from` / `to` / `q`（错误文案模糊匹配）；计数与分页同步带筛选条件。
- 验收：
  - [x] `?model=X&status=1` 返回条目 100% 满足两条件（用测试构造混合数据断言）
  - [x] `total` 为筛选后总数，不是全表总数（关键：否则翻页错乱）
  - [x] 面板日志页出现筛选栏，改条件后页码自动回 1
  - [x] 清空筛选恢复全量
  - [x] 面板文案与实际能力一致（删除"虚标"）

**2.2 供应商健康看板｜P1｜1.5 人日**
- 改：新增 `/admin/api/providers/health` 返回每个供应商：启用 key 数、当前并发、冷却 key 数、近 1h 成功率、最近错误摘要、额度状态；面板供应商页顶部加一行状态卡。
- 验收：
  - [x] 接口返回字段与 UI 卡片一一对应
  - [x] 人为让一把 key 进入冷却，卡片"冷却"计数 +1（10 秒内刷新）
  - [x] 无请求时成功率显示 `—` 而非 0%
  - [x] 页面 10s 自动刷新且不闪烁（对比改前 DOM 变动）
  - [x] **统计窗口可配**：设置页 `health_window_minutes` 默认 60，改为 30 后重载仍为 30 且卡片统计区间同步变化

**2.3 连通性诊断｜P1｜1.0 人日**
- 改：`POST /admin/api/providers/{id}/diagnose` 依次探测：DNS 解析 → TCP 连接 → `GET /models`（带 `models_headers`）→ 报告每步耗时与失败原因。
- 验收：
  - [x] 对不可达地址返回结构化步骤失败（如 `tcp: connection timeout 3s`），而非单一超时文案
  - [x] 对 401 上游明确提示"可达但鉴权失败"
  - [x] **能直接指出"容器网络不通"这类情况**（区分 DNS 失败 / TCP 超时 / HTTP 401，正是本次 codebuddy2api 踩的坑）
  - [x] 诊断不写日志表、不计入统计

**2.4 密钥池按 key 统计｜P2｜1.0 人日**
- 验收：
  - [x] 密钥池弹窗每把 key 显示 24h 成功/失败/429 计数
  - [x] 数字与日志页按 `upstream_key` 筛选结果一致（抽样 3 把核对）
  - [x] 无数据时显示 0 而非空

**2.5 成员级健康｜P2｜0.5 人日**
- 验收：
  - [x] 平台模型行 hover 显示各成员近 1h 命中次数与失败率
  - [x] 权重 5:1 的成员命中比接近 5:1（偏差 < 20%，采样 ≥ 100 次）

**2.6 复制诊断 JSON｜P2｜0.5 人日**
- 验收：
  - [x] 失败详情弹窗有「复制诊断」按钮，点击后剪贴板为合法 JSON
  - [x] 无 debug 报文时也能复制（含 error + http_status + 上游响应片段）

**2.7 供应商批量操作｜P1｜0.5 人日**
- 验收：
  - [x] 供应商列表支持多选，批量启用/停用生效
  - [x] 批量探测结果以表格汇总（成功 N / 失败 M）
  - [x] 操作前后 provider 数量不变

**2.8 日志导出 CSV｜P1｜0.5 人日**
- 验收：
  - [x] 导出内容与当前筛选一致（行数 = total 且抽样匹配）
  - [x] CSV 含 UTF-8 BOM，Excel 打开中文不乱码
  - [x] 10 万行导出耗时 < 5s（分批流式写出）

---

## 4. v0.15.0 —— 工程化与前端可维护性

**主题一句话**：把 1062 行内联 JS 拆开、把测试与文档补齐、把发布流程做成可回归的。

| # | 需求 | 优先级 | 人日 | 依赖 / 前置 |
|---|---|---|---|---|
| 3.1 | 前端拆分：`index.html` → `app.js` + `app.css`（Go embed 保持单二进制） | P1 | 2.0 | 2.8 功能冻结 |
| 3.2 | 前端关键逻辑抽纯函数 + Node 内置测试（无新依赖） | P1 | 1.5 | 3.1 |
| 3.3 | 重写 `README.md` 为 model-gateway 实际文档 | P0 | 1.0 | 无 |
| 3.4 | 冒烟脚本 `scripts/smoke.sh`（健康/登录/chat/筛选/导出） | P1 | 1.0 | 2.1 / 2.8 |
| 3.5 | CI 增加冒烟与前端 lint 步骤 | P1 | 0.5 | 3.4 |
| 3.6 | 后端长函数拆分（`dispatchChat` / `attemptOnce` / `handleStats`） | P2 | 2.0 | 无 |
| 3.7 | `docs/` 补运维手册（部署/回滚/故障排查） | P2 | 0.5 | 3.3 |

### 明细与验收标准

**3.1 前端拆分｜P1｜2.0 人日**
- 改：JS/CSS 拆为 `gateway/web/app.js` / `app.css`，HTML 只留结构；用 `//go:embed` 打包，仍是单二进制；保留 gzip 预压缩与 ETag。
- 验收：
  - [x] 二进制仍为单文件，`docker build` 后 `/` 返回 200 且体积增幅 < 10%
  - [x] 浏览器无 404（Network 面板无红）
  - [x] 逐页人工核对：统计/供应商/平台模型/密钥/日志/设置/指引，功能与改前一致
  - [x] ETag/304 仍生效（二次请求返回 304）

**3.2 前端纯函数测试｜P1｜1.5 人日**
- 改：把 `esc` / `fmtNum` / `decodeSpeed` / `parseHeaders` / `collectProvKeys` / `statusBadge` 等抽为可测试纯函数，用 `node --test`（内置，无新依赖）。
- 验收：
  - [x] `node --test gateway/web/*.test.js` 通过，用例 ≥ 15
  - [x] `parseHeaders` 覆盖：空行、无冒号、含空格 header 名被拒、正常解析
  - [x] `collectProvKeys` 覆盖：重复 key 去重、空 key 丢弃
  - [x] CI 增加该步骤且失败会阻断发布

**3.3 重写 README｜P0｜1.0 人日**
- 验收：
  - [x] README 不再出现 Qoder 专属描述（`grep -i 'qoder' README.md` 仅在历史沿革小节出现）
  - [x] 含：架构图（供应商→平台模型→密钥池三层）、配置项表（与 `Settings` 结构体字段一致）、API 端点表（与路由一致）
  - [x] 配置项表逐条与 `config.go` 比对无遗漏（人工核对清单）
  - [x] 附最小可用示例（含 key_strategy / models_headers）

**3.4 冒烟脚本｜P1｜1.0 人日**
- 验收：
  - [x] `scripts/smoke.sh http://127.0.0.1:2325` 全通过时退出码 0
  - [x] 覆盖：`/health` → 登录 → `/v1/models` → 一次 chat → 日志筛选 → CSV 导出
  - [x] 任一环节失败时退出码非 0 并打印失败步骤
  - [x] 脚本不含明文密码（从环境变量读）

**3.5 CI 增强｜P1｜0.5 人日**
- 验收：
  - [x] `release.yml` 中新增 frontend-test 与 smoke（smoke 用 docker compose 起临时实例）
  - [x] 故意提交一个前端测试失败，CI 变红并阻止 build-push
  - [x] 正常提交时全流程 < 15 分钟

**3.6 长函数拆分｜P2｜2.0 人日**
- 验收：
  - [x] `dispatchChat` / `attemptOnce` / `handleStats` 均 < 60 行
  - [x] 拆出的纯逻辑（统计口径计算、成员选择）各有单测
  - [x] 全量测试全绿且行为零变化（对比拆分前后同一组请求的响应体）

**3.7 运维手册｜P2｜0.5 人日**
- 验收：
  - [x] `docs/OPS.md` 含：部署、升级、回滚（镜像 tag 回退一条命令）、常见故障（含"容器访问宿主 LAN IP 被拦"与"跨 docker network 不通"两条实战案例）
  - [x] 回滚步骤经一次演练验证（在测试端口执行）

---

## 5. 风险与回滚

| 迭代 | 主要风险 | 缓解 | 回滚方式 |
|---|---|---|---|
| v0.13.3 | 日志改造触碰关键路径，可能影响吞吐 | 日志封装保持同步、无锁；压测对比改前后 P99 | 回退镜像 tag；配置备份 `.bak` 可恢复 |
| v0.13.3 | DB 索引迁移在大表上锁表 | SQLite `CREATE INDEX` 在 10 万行内为秒级；迁移前自动备份 `gateway.db.bak-<ts>` | 删索引 + 恢复备份 |
| v0.14.0 | 日志筛选改动 `total` 语义，可能与前端分页不一致 | 前后端同 PR 改；加端到端用例断言 total 与行数一致 | 前端回退到无筛选版本（后端参数忽略即兼容） |
| v0.14.0 | 健康看板轮询增加负载 | 接口加 30s 缓存；只读内存状态不查库 | 关闭自动刷新 |
| v0.15.0 | 前端拆分导致资源 404 / 缓存失效 | 保留旧 `index.html` 兜底一个版本；ETag 校验 | 恢复内联版本（保留 tag 可回退） |
| v0.15.0 | 长函数拆分引入回归 | 拆分前后对照同一组请求响应；依赖现有 73 测试 | 单文件回退 commit |

通用回滚纪律：
- 每个版本发版前 `git tag`，现网镜像保留上一版 tag，回滚 = `image:` 改回上一 tag + `up -d --force-recreate`。
- 改 DB 前必须备份：`docker run --rm -v model-gateway-data:/data -v /tmp:/out alpine cp /data/gateway.db /out/gateway.db.bak-$(date +%Y%m%d-%H%M)`。

---

## 6. 候选但不建议本轮做

| 方向 | 说明 | 不建议原因 |
|---|---|---|
| Anthropic / Gemini 原生协议适配 | `Kind` 目前只支持 `openai-compat`，需为每种协议写请求/响应/流式转换 | 工作量 ≥ 8 人日，且当前无实际需求方；先用 openai 兼容层过渡 |
| 配置迁移到 PostgreSQL / 外部存储 | 当前 JSON 配置 + SQLite 足够（7KB 配置、日志 30 天） | 与"个人主力网关"定位不匹配，运维成本上升 |
| 前端框架化（Vue/React 重写） | 单页 1969 行仍可控 | 重写风险远大于收益；先做 3.1/3.2 的模块化即可 |
| 多租户 / 计费 | 无此需求 | 范围外 |

---

## 7. 决策记录（已拍板，2026-12-05）

| # | 议题 | 决策 | 对计划的影响 |
|---|---|---|---|
| D1 | `/health?deep=1` 探测上游方式 | **只用 `GET /models`**，不消耗 chat 额度 | 1.6 按原设计实现；不做 TCP-only 版本 |
| D2 | v0.15.0 前端拆分后的体积取舍 | **接受单二进制体积 +10% 以内**，可维护性优先 | 3.1 按 JS+CSS 全拆方案执行；验收保留「增幅 < 10%」检查 |
| D3 | 供应商健康看板成功率窗口 | **默认近 1 小时，且可在设置页配置** | 2.2 增加设置项 `health_window_minutes`（默认 60），并加入设置页 |
| D4 | 开工顺序 | **三条线都做，先开工 v0.13.3** | 按 v0.13.3 → v0.14.0 → v0.15.0 顺序推进 |

> 以上已确认，无遗留待确认项。执行中新出现的取舍点再行提出。

---

## 8. 完成后补充修复（2026-12-05 审计发现）

三条线交付后进行验收审计，发现并修复以下 3 处「验收标准未真正满足」的问题：

| # | 问题 | 根因 | 修复 |
|---|---|---|---|
| F1 | 2.5 成员级健康只做了后端 API，前端平台模型行 hover 未展示命中统计 | 遗漏前端接线 | 新增 `ensureMemberHits()` + `memberTitle()`，成员徽章 hover 显示「近60分钟 N 次，失败 M（成功率 X%）」 |
| F2 | 2.2 要求的「页面 10s 自动刷新」只覆盖统计页，供应商页健康卡片仅在进入时加载一次 | 定时器只判断 `CURVIEW==='stats'` | 定时器与 visibilitychange/focus 均补上 `providers` 分支 |
| F3 | 2.4 的 24h 统计与日志页按密钥筛选口径不一致——日志存掩码，传完整密钥查不到 | `LogFilter.UpKey` 直接等值比较 | 改用 `MaskKey()` 归一化，两种写法都能查；新增 `TestLogsFilterUpKeyAcceptsFullKey`/`TestMaskKeyNormalization`；密钥池 24h 数字改为可点击跳转日志筛选，提示显示掩码 |

补充验证：

- [x] 成员徽章 hover 实测显示「权重 1 · 优先级 0 · 近60分钟 83 次，失败 0（成功率 100.0%）」
- [x] 供应商页停留 12s，健康卡片稳定存在且无闪烁
- [x] 密钥池 24h 数字 `525/512/5` 与库内「精确近 24h」查询完全一致（523/510/5 同口径复核）
- [x] 点击 24h 数字跳转日志页，自动按该密钥+供应商筛选（8804 条），提示显示掩码、可一键清除
- [x] 批量勾选 7/7、批量探测 2 个返回「成功 2 / 失败 0」、供应商数量未变
- [x] docker healthcheck=healthy、Restarts=0；`/health` 0.6ms；`?deep=1` 首次 622ms 后续 0.4ms（缓存生效）
