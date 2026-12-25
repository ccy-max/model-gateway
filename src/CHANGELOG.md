# 更新日志

## v0.17.0 — 费用与配额治理

- **模型定价**：`ProviderModel.pricing` 支持输入/输出/缓存输入单价（微美元 / 百万 tokens），面板「供应商 → 模型列表」铅笔图标录入美元价格；缓存单价留空按输入价计
- **成本计算与落库**：`request_logs.cost_micros` / `daily_stats.cost_micros` 自动迁移（DEFAULT 0）；成功尝试按成员定价计算费用，统计汇总/明细/CSV 同步露出，历史记录记 0
- **统计页费用视图**：新增「费用 (USD)」指标卡与明细列，支持 8 个日期预设与自定义区间
- **客户端密钥配额与限流**：支持日/月 token 与费用配额、滑动窗口速率限制、过期时间；超限返回 429 并带 `Retry-After`（过期 401 `key_expired`）；用量从 `final=1` 日志回填，重启不丢
- **密钥页用量与进度条**：展示今日/本月请求数、tokens、费用与配额进度（≥80% 黄、≥100% 红）；弹窗可编辑全部配额字段
- **按客户端密钥筛选**：`request_logs.client_key` 记掩码，日志页可按完整密钥或掩码筛选、CSV 同步导出

## v0.16.1 — 统计范围新增预设

- 统计范围新增四个预设：**昨天、近三天、近半年、近一年**（原有：今天/近7天/近30天/全部）
- 预设改为按天偏移表驱动（`STAT_PRESET_DAYS`），「昨天」特判为仅昨天单日
- 分段控件内边距收窄以容纳 8 个按钮

## v0.16.0 — 结果列显示 HTTP 状态码

- 日志表新增 `http_status` 列（自动迁移），记录上游真实状态码（0=未收到响应）
- 结果列由「成功/失败/中断」改为状态码徽章：2xx 绿 / 4xx 红 / 5xx 橙；无状态码时回退三态文案
- 状态码来源优先级：上游响应 > 调试报文 > 错误文案前三位；成功且无报文按 200
- 历史数据自动回填（`BackfillHTTPStatus`，幂等）：成功→200，失败从 error 文案提取
- 日志/统计两页、详情弹窗、CSV 导出口径统一

## v0.15.1 — 验收审计补漏

- 2.5 成员级健康补前端：平台模型成员徽章 hover 显示近 N 分钟命中次数与成功率
- 2.2 供应商页健康卡片接入 10s 自动刷新（仅在页签激活时）
- 2.4 密钥池统计口径修正：`up_key` 筛选归一化为掩码（完整密钥/掩码均可查）；24h 数字可点击跳转日志筛选

## v0.15.0 — 工程化与前端可维护性

**前端拆分 + 测试 + 文档**

- 前端拆分：`index.html` 1969 行 → 746 行（仅结构）+ `app.css`(217) + `app.js`(1267) + `pure.js`，Go `embed` 多文件打包，仍是单二进制；三份资源各自 gzip + ETag/304
- 前端纯函数测试：`pure.js` + `pure.test.js`，29 个用例（`node --test`，零外部依赖）
- CI 增加 Frontend tests 步骤（失败阻断 build-push，已验证退出码 1）
- 重写 `README.md`：架构图、配置项表（13 项与 `Settings` 逐一比对）、API 端点表、最小示例
- 新增 `docs/OPS.md` 运维手册（部署/升级/回滚/6 类故障排查，含「容器访问宿主 LAN IP 被拦」与「跨 docker network 不通」实战案例）
- 新增 `scripts/smoke.sh` 冒烟脚本（健康→登录→models→chat→筛选→CSV，密码仅从环境变量读）
- 长函数拆分：`dispatchChat` 159→55 行、`attemptOnce` 148→39 行、`handleStats` 120→29 行；抽出 `buildCandidates`/`runAttempts`/`handleSuccessResponse`/`handleUpstreamError`/`handleNoResponse`/`mergeDailyStats`/`aggregateClientTotals`

## v0.14.0 — 排障效率与供应商能力延伸

**日志筛选、健康看板、连通性诊断**

- 日志服务端筛选：`/admin/api/logs` 支持 `model`/`provider_id`/`status`/`from`/`to`/`q`/`up_key`，`total` 为筛选后总数（修复面板文案虚标）；面板加筛选栏 + 页码自动回 1
- 日志 CSV 导出：`/admin/api/logs/export`，与筛选同条件、UTF-8 BOM、分批流式写出（上限 20 万行）
- 供应商健康看板：`/admin/api/providers/health`，启用 key 数/并发/冷却数/成功率/最近错误/额度熔断状态/成员命中分布；面板顶部卡片，无调用显示 `—`
- 连通性诊断：`POST /admin/api/providers/{id}/diagnose`，分 DNS→TCP→HTTP 三步定位，401 提示鉴权、TCP 超时提示容器网络问题
- 密钥池 24h 统计：`/keys` 返回 `calls_24h`/`ok_24h`/`err_24h`，面板密钥池弹窗新增列
- 失败详情弹窗「复制诊断 JSON」（无报文时用 error/http_status 兜底）
- 供应商批量操作：`POST /admin/api/providers/batch` 批量启停 + 批量探测结果表

## v0.13.3 — 稳定性与可观测性加固

**不炸、能看见**

- HTTP panic recover 中间件（最外层）：panic → 500 `internal_error` + 带栈日志；`statusWriter` 增加 `wrote` 标记避免重复写
- 结构化日志（`log/slog`，零外部依赖）：`LOG_LEVEL` 控制级别；23 处 `log.Printf` 全部迁移；chat 关键路径带 `req_id`/`duration_ms`
- 配置落盘备份：rename 前保留 `data.json.bak`；主文件损坏时自动回退备份
- sticky/冷却定时清理：`Router.PruneOlderThan`，后台每 10 分钟回收 1 小时未命中条目；`sticky_max_entries` 可配
- `/health` 依赖探测：`db` 状态 + `uptime`，DB 故障返回 503；`?deep=1` 探测上游 `/models`（30s 缓存）
- 日志表索引：新增 `idx_logs_model_ts`/`provider_ts`/`status_ts`/`reqid`/`upkey_ts`（`EXPLAIN` 验证走 COVERING INDEX）
- 硬编码收敛：`remoteModelsTimeout`/`modelsClientTimeout`/`logPageSize`/`debugCap` 等提为常量
