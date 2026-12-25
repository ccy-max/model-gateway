package gateway

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestExtractHTTPStatusFromDebug 优先取 debug 里的 upstream_response.status。
func TestExtractHTTPStatusFromDebug(t *testing.T) {
	dbg := `{"http_status":400,"upstream_response":{"status":400,"body":"{}"}}`
	if got := extractHTTPStatus(dbg, "", 1); got != 400 {
		t.Fatalf("应从 debug 取 400，实际 %d", got)
	}
	dbg2 := `{"http_status":429}`
	if got := extractHTTPStatus(dbg2, "", 1); got != 429 {
		t.Fatalf("应回退 http_status=429，实际 %d", got)
	}
}

// TestExtractHTTPStatusFromError 无 debug 时从错误文案提取状态码。
func TestExtractHTTPStatusFromError(t *testing.T) {
	cases := []struct {
		err  string
		want int
	}{
		{"400 Bad request.", 400},
		{"429 Too many requests. Please try again later.", 429},
		{"502 Bad Gateway", 502},
		{"401 Unauthorized", 401},
		{"network error", 0},
		{"timeout waiting for headers", 0},
		{"", 0},
	}
	for _, c := range cases {
		if got := extractHTTPStatus("", c.err, 1); got != c.want {
			t.Fatalf("error=%q 应提取 %d，实际 %d", c.err, c.want, got)
		}
	}
}

// TestExtractHTTPStatusSuccessNoDebug 成功但调试关闭时按 200 处理。
func TestExtractHTTPStatusSuccessNoDebug(t *testing.T) {
	if got := extractHTTPStatus("", "", 0); got != 200 {
		t.Fatalf("成功无报文应记 200，实际 %d", got)
	}
	// 客户端中断无报文 → 0（展示为「中断」）
	if got := extractHTTPStatus("", "客户端已断开", 2); got != 0 {
		t.Fatalf("中断无响应应记 0，实际 %d", got)
	}
}

// TestLogHTTPStatusPersisted 落库后 http_status 应可读出。
func TestLogHTTPStatusPersisted(t *testing.T) {
	st := newTestStore(t)
	s := NewServer(st, "test")
	prov := Provider{ID: "p1", Name: "上游"}
	s.recordAttemptHTTP(prov, "m1", "up-m", "", "", "sk-xxxx...yyyy", false, 100, 0, 1, 1, 0,
		true, "429 Too many requests.", "", "r1", false, http.StatusTooManyRequests)

	logs := s.db.QueryLogsRecent(1)
	if len(logs) != 1 {
		t.Fatalf("应写入 1 条，实际 %d", len(logs))
	}
	if logs[0].HTTPStatus != 429 {
		t.Fatalf("落库 http_status 应为 429，实际 %d", logs[0].HTTPStatus)
	}

	// 成功记录
	s.recordAttemptHTTP(prov, "m1", "up-m", "", "", "sk-xxxx...yyyy", false, 50, 0, 1, 1, 0,
		false, "", "", "r2", true, http.StatusOK)
	logs = s.db.QueryLogsRecent(1)
	if logs[0].HTTPStatus != 200 {
		t.Fatalf("成功应记 200，实际 %d", logs[0].HTTPStatus)
	}
}

// TestLogHTTPStatusInAPI 管理接口返回的日志应含 http_status 字段且值正确。
func TestLogHTTPStatusInAPI(t *testing.T) {
	st := newTestStore(t)
	s := NewServer(st, "test")
	st.Update(func(c *Config) { c.Password = "test-pass" })
	s.recordAttemptHTTP(Provider{ID: "p1", Name: "上游"}, "m1", "up-m", "", "", "sk-x...y",
		false, 80, 0, 1, 1, 0, true, "429 Too many", "", "r1", false, http.StatusTooManyRequests)

	ts := httptest.NewServer(s.Routes())
	t.Cleanup(ts.Close)
	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/admin/api/login", strings.NewReader(`{"password":"test-pass"}`))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := ts.Client().Do(req)
	cookie := resp.Cookies()[0].Value
	resp.Body.Close()

	_, b := adminGet(t, ts.URL, cookie, "/admin/api/logs?page_size=1")
	if !strings.Contains(string(b), `"http_status"`) {
		t.Fatalf("日志接口应返回 http_status 字段，实际 %s", string(b))
	}
	var out struct {
		Logs []struct {
			HTTPStatus int `json:"http_status"`
		} `json:"logs"`
	}
	if err := json.Unmarshal(b, &out); err != nil || len(out.Logs) != 1 {
		t.Fatalf("解析失败或条数不对: %v / %s", err, b)
	}
	if out.Logs[0].HTTPStatus != 429 {
		t.Fatalf("http_status 应为 429，实际 %d", out.Logs[0].HTTPStatus)
	}
}

// TestHTTPStatusMigration 旧库升级后应补上 http_status 列。
func TestHTTPStatusMigration(t *testing.T) {
	dir := t.TempDir()
	d1, err := OpenDB(dir)
	if err != nil {
		t.Fatal(err)
	}
	// 模拟老库：删列（SQLite 3.35+ 支持 DROP COLUMN）
	_, _ = d1.db.Exec("ALTER TABLE request_logs DROP COLUMN http_status")
	d1.db.Close()

	d2, err := OpenDB(dir)
	if err != nil {
		t.Fatalf("升级应成功: %v", err)
	}
	defer d2.db.Close()
	if _, err := d2.db.Exec(`INSERT INTO request_logs (ts,model,http_status) VALUES (1,'m',418)`); err != nil {
		t.Fatalf("http_status 列应存在: %v", err)
	}
	var got int
	if err := d2.db.QueryRow(`SELECT http_status FROM request_logs WHERE model='m'`).Scan(&got); err != nil {
		t.Fatal(err)
	}
	if got != 418 {
		t.Fatalf("读回应为 418，实际 %d", got)
	}
}

// TestLogsFilterByStatusStillWorks 新增列不影响 status 筛选。
func TestLogsFilterByStatusStillWorks(t *testing.T) {
	base, cookie := adminFixture(t, nil)
	code, b := adminGet(t, base, cookie, "/admin/api/logs?status=1&page_size=5")
	if code != http.StatusOK {
		t.Fatalf("应 200，实际 %d", code)
	}
	var out map[string]any
	json.Unmarshal(b, &out)
	if _, ok := out["total"]; !ok {
		t.Fatalf("应含 total，实际 %s", string(b)[:min(200, len(b))])
	}
}

var _ = httptest.NewServer

// TestBackfillHTTPStatus 历史记录应被回填状态码，且重复执行幂等。
func TestBackfillHTTPStatus(t *testing.T) {
	d, err := OpenDB(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer d.db.Close()
	tx, _ := d.db.Begin()
	stmt, _ := tx.Prepare(`INSERT INTO request_logs (ts,model,status,http_status,error) VALUES (?,?,?,?,?)`)
	stmt.Exec(1, "m", 0, 0, "")                 // 成功 → 200
	stmt.Exec(2, "m", 1, 0, "400 Bad request.") // → 400
	stmt.Exec(3, "m", 1, 0, "429 Too many")     // → 429
	stmt.Exec(4, "m", 1, 0, "network error")    // → 保持 0
	stmt.Exec(5, "m", 2, 0, "客户端已断开")        // 中断 → 保持 0
	stmt.Exec(6, "m", 1, 0, "502 Bad Gateway")  // → 502
	stmt.Close()
	tx.Commit()

	d.BackfillHTTPStatus()
	want := map[int64]int{1: 200, 2: 400, 3: 429, 4: 0, 5: 0, 6: 502}
	for id, w := range want {
		var got int
		if err := d.db.QueryRow(`SELECT http_status FROM request_logs WHERE id=?`, id).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != w {
			t.Fatalf("id=%d 应为 %d，实际 %d", id, w, got)
		}
	}
	// 幂等：再跑一次不改变结果
	d.BackfillHTTPStatus()
	var n int
	d.db.QueryRow(`SELECT count(*) FROM request_logs WHERE status=0 AND http_status=200`).Scan(&n)
	if n != 1 {
		t.Fatalf("重复执行后成功行应仍为 1，实际 %d", n)
	}
}

// TestStatusFromErrText 状态码文案解析。
func TestStatusFromErrText(t *testing.T) {
	cases := map[string]int{
		"400 Bad request.": 400,
		"429 Too many":     429,
		"502 x":            502,
		"400":              400,
		"network error":    0,
		"12 x":             0,
		"999 x":            0,
		"600 x":            0,
		"":                 0,
	}
	for e, w := range cases {
		if got := statusFromErrText(e); got != w {
			t.Fatalf("%q 应为 %d，实际 %d", e, w, got)
		}
	}
}
