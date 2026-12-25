package gateway

// SQLite 持久层：请求日志 + 每日统计。
// 选择 SQLite(WAL, pure-Go driver) 的原因：单实例自用、零运维、单文件备份；
// 相比 JSON 文件：追加写不再需要压缩重写，且支持按时间/供应商索引查询。
// 配置（供应商/模型/成员/密钥）仍走内存缓存 + data.json 落盘：
// 它是小 blob、读路径全在内存，SQLite 化没有收益。

import (
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite" // 纯 Go SQLite 驱动，无 CGO
)

// DB SQLite 句柄。
type DB struct {
	db *sql.DB
}

// OpenDB 打开（必要时创建）数据目录下的 SQLite 库并建表。
func OpenDB(dataDir string) (*DB, error) {
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return nil, err
	}
	sqlDB, err := sql.Open("sqlite", filepath.Join(dataDir, "gateway.db"))
	if err != nil {
		return nil, err
	}
	// WAL：读写不互斥；NORMAL：掉电最多丢最后一个事务（监控数据可接受）
	for _, p := range []string{
		"PRAGMA journal_mode=WAL",
		"PRAGMA synchronous=NORMAL",
		"PRAGMA busy_timeout=5000",
	} {
		if _, err := sqlDB.Exec(p); err != nil {
			sqlDB.Close()
			return nil, err
		}
	}
	d := &DB{db: sqlDB}
	if err := d.migrate(); err != nil {
		sqlDB.Close()
		return nil, err
	}
	return d, nil
}

func (d *DB) migrate() error {
	_, err := d.db.Exec(`
CREATE TABLE IF NOT EXISTS request_logs (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	ts INTEGER NOT NULL,
	key_note TEXT DEFAULT '',
	model TEXT DEFAULT '',
	provider TEXT DEFAULT '',
	provider_id TEXT DEFAULT '',
	up_model TEXT DEFAULT '',
	up_key TEXT DEFAULT '',
	client_key TEXT DEFAULT '',
	status INTEGER DEFAULT 0,
	http_status INTEGER DEFAULT 0,
	latency_ms INTEGER DEFAULT 0,
	ttft_ms INTEGER DEFAULT 0,
	stream INTEGER DEFAULT 0,
	prompt_tokens INTEGER DEFAULT 0,
	completion_tokens INTEGER DEFAULT 0,
	cached_tokens INTEGER DEFAULT 0,
	cost_micros INTEGER DEFAULT 0,
	req_id TEXT DEFAULT '',
	final INTEGER DEFAULT 0,
	error TEXT DEFAULT ''
);
CREATE INDEX IF NOT EXISTS idx_logs_ts ON request_logs(ts);
CREATE TABLE IF NOT EXISTS daily_stats (
	day TEXT NOT NULL,
	provider_id TEXT NOT NULL,
	model TEXT NOT NULL,
	requests INTEGER DEFAULT 0,
	errors INTEGER DEFAULT 0,
	prompt_tok INTEGER DEFAULT 0,
	compl_tok INTEGER DEFAULT 0,
	cached_tok INTEGER DEFAULT 0,
	cost_micros INTEGER DEFAULT 0,
	latency_sum INTEGER DEFAULT 0,
	ttft_sum INTEGER DEFAULT 0,
	ttft_n INTEGER DEFAULT 0,
	creq INTEGER DEFAULT 0,
	cfail INTEGER DEFAULT 0,
	PRIMARY KEY (day, provider_id, model)
);`)
	if err != nil {
		return err
	}
	// 旧库升级：已有表补列（列已存在时报错忽略）
	for _, alter := range []string{
		"ALTER TABLE request_logs ADD COLUMN cached_tokens INTEGER DEFAULT 0",
		"ALTER TABLE daily_stats ADD COLUMN cached_tok INTEGER DEFAULT 0",
		"ALTER TABLE request_logs ADD COLUMN debug TEXT DEFAULT ''",
		"ALTER TABLE request_logs ADD COLUMN provider_id TEXT DEFAULT ''",
		"ALTER TABLE request_logs ADD COLUMN ttft_ms INTEGER DEFAULT 0",
		"ALTER TABLE daily_stats ADD COLUMN ttft_sum INTEGER DEFAULT 0",
		"ALTER TABLE daily_stats ADD COLUMN ttft_n INTEGER DEFAULT 0",
		"ALTER TABLE request_logs ADD COLUMN req_id TEXT DEFAULT ''",
		"ALTER TABLE request_logs ADD COLUMN final INTEGER DEFAULT 0",
		"ALTER TABLE request_logs ADD COLUMN http_status INTEGER DEFAULT 0",
		"ALTER TABLE daily_stats ADD COLUMN creq INTEGER DEFAULT 0",
		"ALTER TABLE daily_stats ADD COLUMN cfail INTEGER DEFAULT 0",
		"ALTER TABLE request_logs ADD COLUMN client_key TEXT DEFAULT ''",
		"ALTER TABLE request_logs ADD COLUMN cost_micros INTEGER DEFAULT 0",
		"ALTER TABLE daily_stats ADD COLUMN cost_micros INTEGER DEFAULT 0",
	} {
		if _, err := d.db.Exec(alter); err != nil && !strings.Contains(err.Error(), "duplicate column") {
			return err
		}
	}
	// 查询索引：日志筛选（模型/供应商/状态 + 时间）与按 req_id 关联重试用。
	// 与列迁移同样容错：已存在时报 "duplicate"/"already exists" 均忽略。
	for _, idx := range []string{
		"CREATE INDEX IF NOT EXISTS idx_logs_model_ts ON request_logs(model, ts)",
		"CREATE INDEX IF NOT EXISTS idx_logs_provider_ts ON request_logs(provider_id, ts)",
		"CREATE INDEX IF NOT EXISTS idx_logs_status_ts ON request_logs(status, ts)",
		"CREATE INDEX IF NOT EXISTS idx_logs_reqid ON request_logs(req_id)",
		"CREATE INDEX IF NOT EXISTS idx_logs_upkey_ts ON request_logs(up_key, ts)",
		"CREATE INDEX IF NOT EXISTS idx_logs_client_key_ts ON request_logs(client_key, ts)",
	} {
		if _, err := d.db.Exec(idx); err != nil &&
			!strings.Contains(err.Error(), "already exists") &&
			!strings.Contains(err.Error(), "duplicate") {
			return err
		}
	}
	// 用请求日志重算有日志日期的每日统计（修复历史统计错数，幂等）
	d.RebuildStatsFromLogs()
	// 回填历史记录的 http_status（旧版本未存该列，可从 error 文案/status 推断）
	d.BackfillHTTPStatus()
	return nil
}

// BackfillHTTPStatus 回填 http_status=0 的历史记录（幂等，可重复执行）：
//   - status=0 成功 → 200
//   - status=1 失败且 error 以三位状态码开头 → 该状态码
//   - status=2 客户端中断 → 保持 0（展示为「中断」）
//   - 其他无法推断的保持 0（前端退回三态文案）
//
// 只在首次升级后产生一次性写放大；后续启动因没有 http_status=0 的成功/可解析失败行而立即返回。
func (d *DB) BackfillHTTPStatus() {
	// 成功记录统一记 200
	if _, err := d.db.Exec(`UPDATE request_logs SET http_status = 200 WHERE status = 0 AND http_status = 0`); err != nil {
		logWarn("[db] 回填 http_status(成功) 失败", "err", err)
		return
	}
	// 失败记录：error 形如 "400 xxx" / "429 xxx"，取前三位
	rows, err := d.db.Query(`SELECT id, error FROM request_logs WHERE status = 1 AND http_status = 0 AND error <> ''`)
	if err != nil {
		logWarn("[db] 回填 http_status(失败) 查询失败", "err", err)
		return
	}
	type pair struct {
		id  int64
		val int
	}
	var updates []pair
	for rows.Next() {
		var id int64
		var e string
		if err := rows.Scan(&id, &e); err != nil {
			continue
		}
		if v := statusFromErrText(e); v > 0 {
			updates = append(updates, pair{id, v})
		}
	}
	rows.Close()
	if len(updates) == 0 {
		return
	}
	tx, err := d.db.Begin()
	if err != nil {
		logWarn("[db] 回填 http_status 开事务失败", "err", err)
		return
	}
	stmt, err := tx.Prepare(`UPDATE request_logs SET http_status = ? WHERE id = ?`)
	if err != nil {
		tx.Rollback()
		return
	}
	for _, u := range updates {
		stmt.Exec(u.val, u.id)
	}
	stmt.Close()
	if err := tx.Commit(); err != nil {
		logWarn("[db] 回填 http_status 提交失败", "err", err)
		return
	}
	logInfo("[db] 已回填历史 http_status", "rows", len(updates))
}

// statusFromErrText 从错误文案前三位解析 HTTP 状态码（100~599 且后跟空格或结尾）。
func statusFromErrText(e string) int {
	if len(e) < 3 {
		return 0
	}
	if e[0] < '1' || e[0] > '5' {
		return 0
	}
	for i := 0; i < 3; i++ {
		if e[i] < '0' || e[i] > '9' {
			return 0
		}
	}
	if len(e) > 3 && e[3] != ' ' {
		return 0
	}
	n := int(e[0]-'0')*100 + int(e[1]-'0')*10 + int(e[2]-'0')
	if n < 100 || n > 599 {
		return 0
	}
	return n
}

// Ping 探测数据库可用性（/health 用）。
func (d *DB) Ping() error {
	var n int
	return d.db.QueryRow("SELECT 1").Scan(&n)
}

// RebuildStatsFromLogs 用请求日志重算「有日志日期」的每日统计，覆盖这些日的旧聚合；
// 没有日志覆盖的更早日期保持不动（日志保留期短于统计保留期）。
func (d *DB) RebuildStatsFromLogs() {
	if _, err := d.db.Exec(`DELETE FROM daily_stats WHERE day IN
(SELECT DISTINCT date(ts,'unixepoch','localtime') FROM request_logs)`); err != nil {
		logWarn("[db] 重算统计-清理旧聚合失败", "err", err)
		return
	}
	if _, err := d.db.Exec(`INSERT INTO daily_stats (day,provider_id,model,requests,errors,prompt_tok,compl_tok,cached_tok,cost_micros,latency_sum,ttft_sum,ttft_n,creq,cfail)
SELECT date(ts,'unixepoch','localtime') AS day, provider_id, model,
       COUNT(*), SUM(CASE WHEN status=1 THEN 1 ELSE 0 END),
       SUM(prompt_tokens), SUM(completion_tokens), SUM(cached_tokens), SUM(cost_micros), SUM(latency_ms), SUM(ttft_ms),
       SUM(CASE WHEN ttft_ms>0 THEN 1 ELSE 0 END),
       SUM(CASE WHEN final=1 THEN 1 ELSE 0 END),
       SUM(CASE WHEN final=1 AND status=1 THEN 1 ELSE 0 END)
FROM request_logs GROUP BY day, provider_id, model`); err != nil {
		logWarn("[db] 重算统计失败", "err", err)
		return
	}
	// 历史行（业务请求口径引入前）没有 final 标记，creq/cfail 为 0：
	// 用尝试数回填，避免跨天汇总出现「卡处只有今天」的观感
	if _, err := d.db.Exec(`UPDATE daily_stats SET creq=requests, cfail=errors WHERE creq=0 AND requests>0`); err != nil {
		logWarn("[db] 回填历史业务请求口径失败", "err", err)
	}
	logInfo("[db] 已从请求日志重算每日统计")
}

// Close 关闭连接。
func (d *DB) Close() { _ = d.db.Close() }

// InsertLog 追加一条请求日志。
func (d *DB) InsertLog(r RequestLog) {
	_, err := d.db.Exec(`INSERT INTO request_logs
(ts,key_note,model,provider,provider_id,up_model,up_key,status,http_status,latency_ms,ttft_ms,stream,prompt_tokens,completion_tokens,cached_tokens,req_id,final,error,debug,client_key,cost_micros)
VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		r.Time, r.KeyNote, r.Model, r.Provider, r.ProviderID, r.UpModel, r.UpKey, r.Status, r.HTTPStatus, r.Latency, r.TTFT,
		boolToInt(r.Stream), r.PromptTok, r.ComplTok, r.CachedTok, r.ReqID, boolToInt(r.Final), r.Error, r.Debug, r.ClientKey, r.CostMicros)
	if err != nil {
		logWarn("[db] 写请求日志失败", "err", err)
	}
}

// UpsertStat 累加一条尝试到每日统计（含失败尝试）。兼容旧调用：费用按 0 计。
func (d *DB) UpsertStat(day, providerID, model string, isErr bool, prompt, compl, cached, latency, ttft int64, final bool) {
	d.UpsertStatCost(day, providerID, model, isErr, prompt, compl, cached, 0, latency, ttft, final)
}

// UpsertStatCost 同 UpsertStat，额外累加费用（微美元）。
// 注意列位：requests 插入即记 1（冲突时 +1），errors 按是否失败记 0/1。
func (d *DB) UpsertStatCost(day, providerID, model string, isErr bool, prompt, compl, cached, cost, latency, ttft int64, final bool) {
	creq, cfail := int64(0), int64(0)
	if final {
		creq = 1
		if isErr {
			cfail = 1
		}
	}
	_, err := d.db.Exec(`INSERT INTO daily_stats
(day,provider_id,model,requests,errors,prompt_tok,compl_tok,cached_tok,cost_micros,latency_sum,ttft_sum,ttft_n,creq,cfail)
VALUES(?,?,?,1,?,?,?,?,?,?,?,?,?,?)
ON CONFLICT(day,provider_id,model) DO UPDATE SET
	requests=requests+1,
	errors=errors+excluded.errors,
	prompt_tok=prompt_tok+excluded.prompt_tok,
	compl_tok=compl_tok+excluded.compl_tok,
	cached_tok=cached_tok+excluded.cached_tok,
	cost_micros=cost_micros+excluded.cost_micros,
	latency_sum=latency_sum+excluded.latency_sum,
	ttft_sum=ttft_sum+excluded.ttft_sum,
	ttft_n=ttft_n+excluded.ttft_n,
	creq=creq+excluded.creq,
	cfail=cfail+excluded.cfail`,
		day, providerID, model, boolToInt(isErr), prompt, compl, cached, cost, latency, ttft, boolToInt(ttft > 0), creq, cfail)
	if err != nil {
		logWarn("[db] 更新每日统计失败", "err", err)
	}
}

// DaysWithFinal 返回存在 final=1 日志的日期（该日期起才有真正的业务请求口径）。
func (d *DB) DaysWithFinal() map[string]bool {
	out := map[string]bool{}
	rs, err := d.db.Query(`SELECT DISTINCT date(ts,'unixepoch','localtime') FROM request_logs WHERE final=1`)
	if err != nil {
		return out
	}
	defer rs.Close()
	for rs.Next() {
		var day string
		if err := rs.Scan(&day); err == nil {
			out[day] = true
		}
	}
	return out
}

// FinalizeAttempt 把某次业务请求的最后一条尝试标记为 final（成功已由写入方直接标记）。
// 用于「重试/换密钥/换供应商全部失败」后收尾，保证一次客户端请求只计 1 次业务请求。
// 幂等：最后一条已是 final=1 时不做任何事。
func (d *DB) FinalizeAttempt(reqID string) {
	if reqID == "" {
		return
	}
	var id, ts, status int64
	var providerID, model string
	err := d.db.QueryRow(`SELECT id, ts, provider_id, model, status FROM request_logs
WHERE req_id=? ORDER BY id DESC LIMIT 1`, reqID).Scan(&id, &ts, &providerID, &model, &status)
	if err != nil {
		return
	}
	var fin int
	if err := d.db.QueryRow(`SELECT final FROM request_logs WHERE id=?`, id).Scan(&fin); err != nil || fin == 1 {
		return
	}
	if _, err := d.db.Exec(`UPDATE request_logs SET final=1 WHERE id=?`, id); err != nil {
		logWarn("[db] 标记业务请求收尾失败", "err", err)
		return
	}
	day := time.Unix(ts, 0).Format("2006-01-02")
	cfail := 0
	if status == 1 {
		cfail = 1
	}
	if _, err := d.db.Exec(`UPDATE daily_stats SET creq=creq+1, cfail=cfail+? WHERE day=? AND provider_id=? AND model=?`,
		cfail, day, providerID, model); err != nil {
		logWarn("[db] 更新业务请求计数失败", "err", err)
	}
}

// QueryStats 按日期范围（闭区间）取明细与汇总。
func (d *DB) QueryStats(from, to string) (rows []DailyStat, reqs, errs, ptok, ctok, cktok int64) {
	rows = []DailyStat{}
	rs, err := d.db.Query(`SELECT day,provider_id,model,requests,errors,prompt_tok,compl_tok,cached_tok,cost_micros,latency_sum,ttft_sum,ttft_n,creq,cfail
FROM daily_stats WHERE day BETWEEN ? AND ? ORDER BY day DESC`, from, to)
	if err != nil {
		logWarn("[db] 查统计失败", "err", err)
		return rows, 0, 0, 0, 0, 0
	}
	defer rs.Close()
	for rs.Next() {
		var s DailyStat
		if err := rs.Scan(&s.Day, &s.ProviderID, &s.Model, &s.Requests, &s.Errors, &s.PromptTok, &s.ComplTok, &s.CachedTok, &s.CostMicros, &s.LatencySum, &s.TTFTSum, &s.TTFTN, &s.CReq, &s.CFail); err == nil {
			rows = append(rows, s)
			reqs += s.Requests
			errs += s.Errors
			ptok += s.PromptTok
			ctok += s.ComplTok
			cktok += s.CachedTok
		}
	}
	return rows, reqs, errs, ptok, ctok, cktok
}

// QueryLogs 按时间范围取日志，时间升序返回，最多 limit 条（取最新）。
func (d *DB) QueryLogs(fromTs, toTs int64, limit int) []RequestLog {
	out := []RequestLog{}
	rs, err := d.db.Query(`SELECT ts,key_note,model,provider,up_model,up_key,status,http_status,latency_ms,stream,prompt_tokens,completion_tokens,cached_tokens,error,debug,ttft_ms,req_id,final,client_key,cost_micros
FROM request_logs WHERE ts BETWEEN ? AND ? ORDER BY ts DESC LIMIT ?`, fromTs, toTs, limit)
	if err != nil {
		logWarn("[db] 查日志失败", "err", err)
		return out
	}
	defer rs.Close()
	for rs.Next() {
		var r RequestLog
		var stream int
		var fin int
		if err := rs.Scan(&r.Time, &r.KeyNote, &r.Model, &r.Provider, &r.UpModel, &r.UpKey, &r.Status, &r.HTTPStatus, &r.Latency, &stream, &r.PromptTok, &r.ComplTok, &r.CachedTok, &r.Error, &r.Debug, &r.TTFT, &r.ReqID, &fin, &r.ClientKey, &r.CostMicros); err == nil {
			r.Stream = stream == 1
			r.Final = fin == 1
			out = append(out, r)
		}
	}
	// DESC 取最新 limit 条 → 反转成升序，保持与旧接口一致
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out
}

// QueryLogsRecent 取最新 limit 条日志（新→旧），供「日志」页使用。
func (d *DB) QueryLogsRecent(limit int) []RequestLog {
	return d.queryLogsOrdered(`SELECT ts,key_note,model,provider,up_model,up_key,status,http_status,latency_ms,stream,prompt_tokens,completion_tokens,cached_tokens,error,debug,ttft_ms,req_id,final,client_key,cost_micros
FROM request_logs ORDER BY ts DESC, id DESC LIMIT ?`, limit)
}

// QueryLogsPaged 分页取日志（新→旧）：limit 每页条数，offset 偏移。
func (d *DB) QueryLogsPaged(limit, offset int) []RequestLog {
	return d.queryLogsOrdered(`SELECT ts,key_note,model,provider,up_model,up_key,status,http_status,latency_ms,stream,prompt_tokens,completion_tokens,cached_tokens,error,debug,ttft_ms,req_id,final,client_key,cost_micros
FROM request_logs ORDER BY ts DESC, id DESC LIMIT ? OFFSET ?`, limit, offset)
}

// CountLogs 日志总条数（分页用）。
func (d *DB) CountLogs() int64 {
	var n int64
	if err := d.db.QueryRow(`SELECT COUNT(*) FROM request_logs`).Scan(&n); err != nil {
		return 0
	}
	return n
}

// LogFilter 日志查询筛选条件（零值 = 不过滤）。
type LogFilter struct {
	Model      string // 精确匹配平台模型名
	ProviderID string // 精确匹配供应商 ID
	Status     int    // -1=全部；0=成功、1=上游失败、2=客户端中断
	FromTs     int64  // 起始时间（含）
	ToTs       int64  // 结束时间（含）
	Keyword    string // 错误/密钥备注模糊匹配
	UpKey      string // 精确匹配上游密钥（按 key 统计用）
	ClientKey  string // 精确匹配客户端密钥（日志存掩码，完整密钥/掩码都可查）
}

// buildWhere 生成 WHERE 子句与参数。
func (f LogFilter) buildWhere() (string, []any) {
	var conds []string
	var args []any
	if f.Model != "" {
		conds = append(conds, "model = ?")
		args = append(args, f.Model)
	}
	if f.ProviderID != "" {
		conds = append(conds, "provider_id = ?")
		args = append(args, f.ProviderID)
	}
	if f.Status >= 0 {
		conds = append(conds, "status = ?")
		args = append(args, f.Status)
	}
	if f.FromTs > 0 {
		conds = append(conds, "ts >= ?")
		args = append(args, f.FromTs)
	}
	if f.ToTs > 0 {
		conds = append(conds, "ts <= ?")
		args = append(args, f.ToTs)
	}
	if f.Keyword != "" {
		conds = append(conds, "(error LIKE ? OR key_note LIKE ? OR model LIKE ?)")
		kw := "%" + f.Keyword + "%"
		args = append(args, kw, kw, kw)
	}
	if f.UpKey != "" {
		// 日志里存的是掩码（sk-xxxx...yyyy）；调用方可能传入完整密钥，
		// 这里统一归一化为掩码，两种写法都能查。
		conds = append(conds, "up_key = ?")
		args = append(args, MaskKey(f.UpKey))
	}
	if f.ClientKey != "" {
		// 同 up_key：日志存掩码，完整密钥与掩码均可查。
		conds = append(conds, "client_key = ?")
		args = append(args, MaskKey(f.ClientKey))
	}
	if len(conds) == 0 {
		return "", nil
	}
	return " WHERE " + strings.Join(conds, " AND "), args
}

// QueryLogsFiltered 按筛选条件分页取日志（新→旧）。
func (d *DB) QueryLogsFiltered(f LogFilter, limit, offset int) []RequestLog {
	where, args := f.buildWhere()
	q := `SELECT ts,key_note,model,provider,up_model,up_key,status,http_status,latency_ms,stream,prompt_tokens,completion_tokens,cached_tokens,error,debug,ttft_ms,req_id,final,client_key,cost_micros
FROM request_logs` + where + ` ORDER BY ts DESC, id DESC LIMIT ? OFFSET ?`
	args = append(args, limit, offset)
	return d.queryLogsOrdered(q, args...)
}

// CountLogsFiltered 按筛选条件统计总数（与 QueryLogsFiltered 同一条件）。
func (d *DB) CountLogsFiltered(f LogFilter) int64 {
	where, args := f.buildWhere()
	var n int64
	if err := d.db.QueryRow(`SELECT COUNT(*) FROM request_logs`+where, args...).Scan(&n); err != nil {
		logWarn("[db] 筛选计数失败", "err", err)
		return 0
	}
	return n
}

// LogCountsByUpKey 按上游密钥聚合近 sinceTs 的调用数（成功/失败/全部），供密钥池统计。
func (d *DB) LogCountsByUpKey(providerID string, sinceTs int64) map[string][3]int64 {
	out := map[string][3]int64{}
	rs, err := d.db.Query(`SELECT up_key,
  COUNT(*),
  SUM(CASE WHEN status=0 THEN 1 ELSE 0 END),
  SUM(CASE WHEN status=1 THEN 1 ELSE 0 END)
FROM request_logs WHERE provider_id = ? AND ts >= ? GROUP BY up_key`, providerID, sinceTs)
	if err != nil {
		logWarn("[db] 密钥统计失败", "err", err)
		return out
	}
	defer rs.Close()
	for rs.Next() {
		var k string
		var all, ok, bad int64
		if err := rs.Scan(&k, &all, &ok, &bad); err == nil {
			out[k] = [3]int64{all, ok, bad}
		}
	}
	return out
}

// MemberHits 按上游模型聚合近 sinceTs 的命中次数与失败数（成员级健康用）。
func (d *DB) MemberHits(providerID string, sinceTs int64) map[string][2]int64 {
	out := map[string][2]int64{}
	rs, err := d.db.Query(`SELECT up_model, COUNT(*), SUM(CASE WHEN status=1 THEN 1 ELSE 0 END)
FROM request_logs WHERE provider_id = ? AND ts >= ? GROUP BY up_model`, providerID, sinceTs)
	if err != nil {
		logWarn("[db] 成员统计失败", "err", err)
		return out
	}
	defer rs.Close()
	for rs.Next() {
		var m string
		var all, bad int64
		if err := rs.Scan(&m, &all, &bad); err == nil {
			out[m] = [2]int64{all, bad}
		}
	}
	return out
}

// KeyUsageAgg 客户端密钥用量聚合（业务请求口径 final=1）。
type KeyUsageAgg struct {
	Requests   int64 `json:"requests"`
	Tokens     int64 `json:"tokens"`
	CostMicros int64 `json:"cost_micros"`
}

// ClientKeyUsageSince 按客户端密钥（掩码）聚合 sinceTs 之后的业务请求用量。
func (d *DB) ClientKeyUsageSince(sinceTs int64) map[string]KeyUsageAgg {
	out := map[string]KeyUsageAgg{}
	rs, err := d.db.Query(`SELECT client_key, COUNT(*),
  COALESCE(SUM(prompt_tokens+completion_tokens),0),
  COALESCE(SUM(cost_micros),0)
FROM request_logs WHERE final=1 AND ts>=? AND client_key<>'' GROUP BY client_key`, sinceTs)
	if err != nil {
		logWarn("[db] 客户端密钥用量统计失败", "err", err)
		return out
	}
	defer rs.Close()
	for rs.Next() {
		var k string
		var a KeyUsageAgg
		if err := rs.Scan(&k, &a.Requests, &a.Tokens, &a.CostMicros); err == nil {
			out[k] = a
		}
	}
	return out
}

func (d *DB) queryLogsOrdered(query string, args ...any) []RequestLog {
	out := []RequestLog{}
	rs, err := d.db.Query(query, args...)
	if err != nil {
		logWarn("[db] 查日志失败", "err", err)
		return out
	}
	defer rs.Close()
	for rs.Next() {
		var r RequestLog
		var stream int
		var fin int
		if err := rs.Scan(&r.Time, &r.KeyNote, &r.Model, &r.Provider, &r.UpModel, &r.UpKey, &r.Status, &r.HTTPStatus, &r.Latency, &stream, &r.PromptTok, &r.ComplTok, &r.CachedTok, &r.Error, &r.Debug, &r.TTFT, &r.ReqID, &fin, &r.ClientKey, &r.CostMicros); err == nil {
			r.Stream = stream == 1
			r.Final = fin == 1
			out = append(out, r)
		}
	}
	return out
}

// Cleanup 清理过期数据：日志保留 logDays 天，统计保留 statDays 天。
func (d *DB) Cleanup(logDays, statDays int) {
	cutoff := time.Now().AddDate(0, 0, -logDays).Unix()
	if _, err := d.db.Exec(`DELETE FROM request_logs WHERE ts < ?`, cutoff); err != nil {
		logWarn("[db] 清理日志失败", "err", err)
	}
	dayCutoff := time.Now().AddDate(0, 0, -statDays).Format("2006-01-02")
	if _, err := d.db.Exec(`DELETE FROM daily_stats WHERE day < ?`, dayCutoff); err != nil {
		logWarn("[db] 清理统计失败", "err", err)
	}
}

// MigrateJSONL 一次性把旧 requests.jsonl 导入 SQLite（成功后改名 .imported）。
func (d *DB) MigrateJSONL(dataDir string) {
	path := filepath.Join(dataDir, "requests.jsonl")
	b, err := os.ReadFile(path)
	if err != nil {
		return
	}
	n := 0
	for _, ln := range strings.Split(string(b), "\n") {
		ln = strings.TrimSpace(ln)
		if ln == "" {
			continue
		}
		var r RequestLog
		if json.Unmarshal([]byte(ln), &r) == nil && r.Time > 0 {
			d.InsertLog(r)
			n++
		}
	}
	if err := os.Rename(path, path+".imported"); err == nil {
		logInfo("[db] 已迁移 requests.jsonl 入 SQLite", "rows", n)
	}
}

// ImportStats 用绝对值导入历史每日统计（配置迁移用，不做累加）。
func (d *DB) ImportStats(stats []DailyStat) {
	for _, s := range stats {
		_, err := d.db.Exec(`INSERT OR REPLACE INTO daily_stats
(day,provider_id,model,requests,errors,prompt_tok,compl_tok,cached_tok,latency_sum) VALUES(?,?,?,?,?,?,?,?,?)`,
			s.Day, s.ProviderID, s.Model, s.Requests, s.Errors, s.PromptTok, s.ComplTok, s.CachedTok, s.LatencySum)
		if err != nil {
			logWarn("[db] 导入历史统计失败", "err", err)
		}
	}
	if len(stats) > 0 {
		logInfo("[db] 已迁移配置内每日统计入 SQLite", "rows", len(stats))
	}
}

// MigrateConfigStats 把配置 JSON 里的历史每日统计迁入 SQLite，随后从配置中清空
// （此后统计只写 SQLite，配置不再携带 DailyStats）。
func (d *DB) MigrateConfigStats(store *Store) {
	var stats []DailyStat
	store.View(func(c *Config) { stats = append(stats, c.DailyStats...) })
	if len(stats) == 0 {
		return
	}
	d.ImportStats(stats)
	store.Update(func(c *Config) { c.DailyStats = nil })
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
