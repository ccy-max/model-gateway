package gateway

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// seedLogs 插入混合日志用于筛选测试。
func seedLogs(t *testing.T, d *DB) {
	t.Helper()
	// 用当前时间：避免被 Cleanup 的保留期（默认 30 天）当成过期日志删掉
	now := time.Now().Unix()
	rows := []struct {
		model, prov, upkey, err string
		status                  int
		ts                      int64
	}{
		{"m1", "p1", "k1", "", 0, now - 500},
		{"m1", "p1", "k2", "boom", 1, now - 400},
		{"m1", "p2", "k3", "", 0, now - 300},
		{"m2", "p1", "k1", "timeout", 1, now - 200},
		{"m2", "p2", "k3", "", 2, now - 100},
		{"m3", "p1", "k2", "429 too many", 1, now - 50},
	}
	tx, _ := d.db.Begin()
	stmt, err := tx.Prepare(`INSERT INTO request_logs (ts,model,provider_id,up_key,status,error) VALUES (?,?,?,?,?,?)`)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		if _, err := stmt.Exec(r.ts, r.model, r.prov, r.upkey, r.status, r.err); err != nil {
			t.Fatal(err)
		}
	}
	stmt.Close()
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
}

func logsAPI(t *testing.T, base, cookie, query string) (int, map[string]any) {
	t.Helper()
	req, _ := http.NewRequest(http.MethodGet, base+"/admin/api/logs"+query, nil)
	if cookie != "" {
		req.AddCookie(&http.Cookie{Name: sessionCookie, Value: cookie})
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	var out map[string]any
	json.Unmarshal(b, &out)
	return resp.StatusCode, out
}

func logsFixture(t *testing.T) (string, string) {
	t.Helper()
	st := newTestStore(t)
	s := NewServer(st, "test")
	st.Update(func(c *Config) { c.Password = "test-pass" })
	seedLogs(t, s.db)
	ts := httptest.NewServer(s.Routes())
	t.Cleanup(ts.Close)

	client := ts.Client()
	login, _ := http.NewRequest(http.MethodPost, ts.URL+"/admin/api/login", jsonReader(`{"password":"test-pass"}`))
	login.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(login)
	if err != nil {
		t.Fatal(err)
	}
	cookie := resp.Cookies()[0].Value
	resp.Body.Close()
	return ts.URL, cookie
}

func jsonReader(s string) io.Reader { return &strReader{s: s} }

type strReader struct {
	s string
	i int
}

func (r *strReader) Read(p []byte) (int, error) {
	if r.i >= len(r.s) {
		return 0, io.EOF
	}
	n := copy(p, r.s[r.i:])
	r.i += n
	return n, nil
}

// TestLogsFilterByModelAndStatus 同时按 model + status 筛选，结果 100% 满足条件。
func TestLogsFilterByModelAndStatus(t *testing.T) {
	base, cookie := logsFixture(t)
	code, out := logsAPI(t, base, cookie, "?model=m1&status=1")
	if code != http.StatusOK {
		t.Fatalf("应 200，实际 %d", code)
	}
	logs, _ := out["logs"].([]any)
	if len(logs) != 1 {
		t.Fatalf("m1+失败 应有 1 条，实际 %d（total=%v）", len(logs), out["total"])
	}
	row := logs[0].(map[string]any)
	if row["model"] != "m1" || row["status"] != float64(1) {
		t.Fatalf("返回条目不满足条件: %v", row)
	}
}

// TestLogsFilterTotalIsFilteredCount total 必须是筛选后总数而非全表。
func TestLogsFilterTotalIsFilteredCount(t *testing.T) {
	base, cookie := logsFixture(t)

	_, all := logsAPI(t, base, cookie, "")
	if all["total"] != float64(6) {
		t.Fatalf("全量应为 6，实际 %v", all["total"])
	}
	_, filtered := logsAPI(t, base, cookie, "?status=1")
	if filtered["total"] != float64(3) {
		t.Fatalf("失败应为 3（筛选后总数），实际 %v", filtered["total"])
	}
	logs, _ := filtered["logs"].([]any)
	if len(logs) != 3 {
		t.Fatalf("失败条目应为 3，实际 %d", len(logs))
	}
}

// TestLogsFilterKeyword 关键词应匹配错误文案。
func TestLogsFilterKeyword(t *testing.T) {
	base, cookie := logsFixture(t)
	_, out := logsAPI(t, base, cookie, "?q=timeout")
	if out["total"] != float64(1) {
		t.Fatalf("关键词 timeout 应命中 1 条，实际 %v", out["total"])
	}
	_, out2 := logsAPI(t, base, cookie, "?q=429")
	if out2["total"] != float64(1) {
		t.Fatalf("关键词 429 应命中 1 条，实际 %v", out2["total"])
	}
}

// TestLogsFilterProviderAndUpKey 供应商与上游密钥筛选。
func TestLogsFilterProviderAndUpKey(t *testing.T) {
	base, cookie := logsFixture(t)
	_, byProv := logsAPI(t, base, cookie, "?provider_id=p1")
	if byProv["total"] != float64(4) {
		t.Fatalf("p1 应有 4 条，实际 %v", byProv["total"])
	}
	_, byKey := logsAPI(t, base, cookie, "?up_key=k1")
	if byKey["total"] != float64(2) {
		t.Fatalf("k1 应有 2 条，实际 %v", byKey["total"])
	}
}

// TestLogsFilterUpKeyAcceptsFullKey 传入完整密钥也应命中（自动归一化为掩码）。
func TestLogsFilterUpKeyAcceptsFullKey(t *testing.T) {
	st := newTestStore(t)
	s := NewServer(st, "test")
	st.Update(func(c *Config) { c.Password = "test-pass" })

	full := "sk-abcdefghijklmnopqrst-wxyz"
	mask := MaskKey(full)
	now := time.Now().Unix()
	tx, _ := s.db.db.Begin()
	stmt, _ := tx.Prepare(`INSERT INTO request_logs (ts,model,provider_id,up_key,status,error) VALUES (?,?,?,?,?,?)`)
	stmt.Exec(now-10, "m1", "p1", mask, 0, "")
	stmt.Exec(now-20, "m1", "p1", mask, 1, "boom")
	stmt.Exec(now-30, "m1", "p1", "sk-other...9999", 0, "")
	stmt.Close()
	tx.Commit()

	ts := httptest.NewServer(s.Routes())
	t.Cleanup(ts.Close)
	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/admin/api/login", strings.NewReader(`{"password":"test-pass"}`))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := ts.Client().Do(req)
	cookie := resp.Cookies()[0].Value
	resp.Body.Close()

	_, byMask := logsAPI(t, ts.URL, cookie, "?up_key="+mask)
	if byMask["total"] != float64(2) {
		t.Fatalf("按掩码应命中 2 条，实际 %v", byMask["total"])
	}
	_, byFull := logsAPI(t, ts.URL, cookie, "?up_key="+full)
	if byFull["total"] != float64(2) {
		t.Fatalf("按完整密钥应命中同样 2 条，实际 %v", byFull["total"])
	}
}

// TestMaskKeyNormalization MaskKey 归一化规则。
func TestMaskKeyNormalization(t *testing.T) {
	if got := MaskKey("short"); got != "short" {
		t.Fatalf("短密钥应原样返回，实际 %q", got)
	}
	full := "sk-1234567890abcdefghij"
	if got := MaskKey(full); got != full[:8]+"..."+full[len(full)-4:] {
		t.Fatalf("长密钥应掩码，实际 %q", got)
	}
	// 重复掩码应幂等（掩码后的值再掩一次结果不变或长度不足原样）
	m := MaskKey(full)
	if MaskKey(m) != m {
		t.Fatalf("掩码应幂等，实际 %q", MaskKey(m))
	}
}

// TestLogsFilterClearRestoresAll 清空筛选（空参数）恢复全量。
func TestLogsFilterClearRestoresAll(t *testing.T) {
	base, cookie := logsFixture(t)
	_, out := logsAPI(t, base, cookie, "?model=&provider_id=&status=&q=")
	if out["total"] != float64(6) {
		t.Fatalf("空参数应恢复全量 6，实际 %v", out["total"])
	}
}

// TestLogsFilterPaginationConsistentWithTotal 分页与 total 一致（不会出现空页）。
func TestLogsFilterPaginationConsistentWithTotal(t *testing.T) {
	base, cookie := logsFixture(t)
	_, out := logsAPI(t, base, cookie, "?status=1&page_size=2&page=1")
	if out["total"] != float64(3) {
		t.Fatalf("total 应为 3，实际 %v", out["total"])
	}
	logs, _ := out["logs"].([]any)
	if len(logs) != 2 {
		t.Fatalf("第 1 页应 2 条，实际 %d", len(logs))
	}
	_, p2 := logsAPI(t, base, cookie, "?status=1&page_size=2&page=2")
	l2, _ := p2["logs"].([]any)
	if len(l2) != 1 {
		t.Fatalf("第 2 页应 1 条，实际 %d", len(l2))
	}
	// 越界页应收敛到最后一页而非空页
	_, p9 := logsAPI(t, base, cookie, "?status=1&page_size=2&page=9")
	if p9["page"] != float64(2) {
		t.Fatalf("越界页应收敛到 2，实际 %v", p9["page"])
	}
}
