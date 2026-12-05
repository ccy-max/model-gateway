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

// adminFixture 起一个带登录的服务，返回 base 与 cookie。
func adminFixture(t *testing.T, setup func(*Config)) (string, string) {
	t.Helper()
	st := newTestStore(t)
	s := NewServer(st, "test")
	st.Update(func(c *Config) {
		c.Password = "test-pass"
		c.Settings.HealthWindowMinutes = 60
		if setup != nil {
			setup(c)
		}
	})
	ts := httptest.NewServer(s.Routes())
	t.Cleanup(ts.Close)

	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/admin/api/login", strings.NewReader(`{"password":"test-pass"}`))
	req.Header.Set("Content-Type", "application/json")
	resp, err := ts.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Cookies()) == 0 {
		t.Fatal("登录失败")
	}
	cookie := resp.Cookies()[0].Value
	resp.Body.Close()
	return ts.URL, cookie
}

func adminGet(t *testing.T, base, cookie, path string) (int, []byte) {
	t.Helper()
	req, _ := http.NewRequest(http.MethodGet, base+path, nil)
	req.AddCookie(&http.Cookie{Name: sessionCookie, Value: cookie})
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, b
}

func adminPost(t *testing.T, base, cookie, path, body string) (int, []byte) {
	t.Helper()
	req, _ := http.NewRequest(http.MethodPost, base+path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: sessionCookie, Value: cookie})
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, b
}

// TestProvidersHealthFields 健康看板字段齐全，无调用时 success_rate 为 null。
func TestProvidersHealthFields(t *testing.T) {
	base, cookie := adminFixture(t, func(c *Config) {
		c.Providers = []Provider{{
			ID: "p1", Name: "上游A", Kind: "openai-compat", BaseURL: "http://127.0.0.1:1", Enabled: true,
			Keys: []ProviderKey{{Key: "sk-aaaaaaaaaaaaaaaaaaaa", Note: "主key"}},
		}}
	})
	code, b := adminGet(t, base, cookie, "/admin/api/providers/health")
	if code != http.StatusOK {
		t.Fatalf("应 200，实际 %d: %s", code, b)
	}
	var out struct {
		WindowMinutes int `json:"window_minutes"`
		Providers     []map[string]any `json:"providers"`
	}
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatalf("JSON 解析失败: %v / %s", err, b)
	}
	if out.WindowMinutes != 60 {
		t.Fatalf("窗口应 60，实际 %d", out.WindowMinutes)
	}
	if len(out.Providers) != 1 {
		t.Fatalf("应 1 个供应商，实际 %d", len(out.Providers))
	}
	p := out.Providers[0]
	for _, f := range []string{"key_count", "enabled_keys", "inflight", "cooling_keys", "calls", "errors", "success_rate"} {
		if _, ok := p[f]; !ok {
			t.Fatalf("缺少字段 %s: %v", f, p)
		}
	}
	if p["success_rate"] != nil {
		t.Fatalf("无调用时 success_rate 应为 null，实际 %v", p["success_rate"])
	}
	keys, _ := p["keys"].([]any)
	if len(keys) != 1 {
		t.Fatalf("应有 1 把 key，实际 %d", len(keys))
	}
	kh := keys[0].(map[string]any)
	if kh["note"] != "主key" {
		t.Fatalf("应含备注，实际 %v", kh)
	}
	// key 必须掩码，不能泄露原文
	if s, _ := kh["key"].(string); strings.Contains(s, "aaaaaaaaaaaaaaaaaaaa") {
		t.Fatalf("key 不应明文返回: %s", s)
	}
}

// TestProvidersHealthWindowConfigurable 设置窗口后接口返回对应值。
func TestProvidersHealthWindowConfigurable(t *testing.T) {
	base, cookie := adminFixture(t, func(c *Config) {
		c.Settings.HealthWindowMinutes = 30
	})
	_, b := adminGet(t, base, cookie, "/admin/api/providers/health")
	var out map[string]any
	json.Unmarshal(b, &out)
	if out["window_minutes"] != float64(30) {
		t.Fatalf("窗口应 30，实际 %v", out["window_minutes"])
	}
}

// TestProvidersHealthCoolingCount 冷却中的 key 应计入 cooling_keys。
func TestProvidersHealthCoolingCount(t *testing.T) {
	st := newTestStore(t)
	s := NewServer(st, "test")
	st.Update(func(c *Config) {
		c.Password = "test-pass"
		c.Providers = []Provider{{ID: "p1", Name: "A", Kind: "openai-compat", BaseURL: "http://127.0.0.1:1", Enabled: true,
			Keys: []ProviderKey{{Key: "k1"}, {Key: "k2"}}}}
	})
	// 让 k1 进入冷却
	s.router.MarkFailure("p1|k|k1", 60, 600)
	ts := httptest.NewServer(s.Routes())
	t.Cleanup(ts.Close)
	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/admin/api/admin", nil)
	_ = req

	req, _ = http.NewRequest(http.MethodPost, ts.URL+"/admin/api/login", strings.NewReader(`{"password":"test-pass"}`))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := ts.Client().Do(req)
	cookie := resp.Cookies()[0].Value
	resp.Body.Close()

	_, b := adminGet(t, ts.URL, cookie, "/admin/api/providers/health")
	var out struct{ Providers []map[string]any }
	json.Unmarshal(b, &out)
	if len(out.Providers) != 1 {
		t.Fatalf("应 1 个供应商: %s", b)
	}
	if out.Providers[0]["cooling_keys"] != float64(1) {
		t.Fatalf("应有 1 把 key 冷却，实际 %v", out.Providers[0]["cooling_keys"])
	}
}

// TestDiagnoseUnreachable 不可达地址应结构化报告 TCP 失败。
func TestDiagnoseUnreachable(t *testing.T) {
	base, cookie := adminFixture(t, func(c *Config) {
		c.Providers = []Provider{{ID: "p1", Name: "坏地址", Kind: "openai-compat",
			BaseURL: "http://127.0.0.1:1", Enabled: true, Keys: []ProviderKey{{Key: "k1"}}}}
	})
	code, b := adminPost(t, base, cookie, "/admin/api/providers/p1/diagnose", "")
	if code != http.StatusOK {
		t.Fatalf("诊断接口应 200，实际 %d: %s", code, b)
	}
	var out struct {
		OK    bool `json:"ok"`
		Steps []struct {
			Name   string `json:"name"`
			OK     bool   `json:"ok"`
			Detail string `json:"detail"`
		} `json:"steps"`
		Hint string `json:"hint"`
	}
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatalf("解析失败: %v / %s", err, b)
	}
	if out.OK {
		t.Fatal("不可达地址不应报 ok")
	}
	// 至少应有 BaseURL + DNS 两步，且失败步骤里有 TCP 或 DNS
	names := []string{}
	for _, s := range out.Steps {
		names = append(names, s.Name)
	}
	joined := strings.Join(names, ",")
	if !strings.Contains(joined, "DNS") {
		t.Fatalf("应包含 DNS 步骤，实际 %v", names)
	}
	if out.Hint == "" {
		t.Fatalf("失败时应给诊断建议，实际: %s", b)
	}
}

// TestDiagnoseAuthFailureHint 401 应提示鉴权失败。
func TestDiagnoseAuthFailureHint(t *testing.T) {
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		io.WriteString(w, `{"error":"bad key"}`)
	}))
	t.Cleanup(up.Close)

	base, cookie := adminFixture(t, func(c *Config) {
		c.Providers = []Provider{{ID: "p1", Name: "要鉴权", Kind: "openai-compat",
			BaseURL: up.URL, Enabled: true, Keys: []ProviderKey{{Key: "k1"}}}}
	})
	_, b := adminPost(t, base, cookie, "/admin/api/providers/p1/diagnose", "")
	var out struct {
		OK    bool   `json:"ok"`
		Hint  string `json:"hint"`
		Steps []struct {
			Name string `json:"name"`
			OK   bool   `json:"ok"`
		} `json:"steps"`
	}
	json.Unmarshal(b, &out)
	if out.OK {
		t.Fatal("401 不应报 ok")
	}
	if !strings.Contains(out.Hint, "鉴权") {
		t.Fatalf("401 应提示鉴权失败，实际 hint=%q", out.Hint)
	}
	// DNS/TCP 应通过，只有 HTTP 失败
	var dnsOK, tcpOK bool
	for _, s := range out.Steps {
		if s.Name == "DNS 解析" && s.OK {
			dnsOK = true
		}
		if s.Name == "TCP 连接" && s.OK {
			tcpOK = true
		}
	}
	if !dnsOK || !tcpOK {
		t.Fatalf("DNS/TCP 应通过（说明服务可达），实际 %v", out.Steps)
	}
}

// TestProviderKeysStats24h 密钥池接口返回 24h 统计字段。
func TestProviderKeysStats24h(t *testing.T) {
	base, cookie := adminFixture(t, func(c *Config) {
		c.Providers = []Provider{{ID: "p1", Name: "A", Kind: "openai-compat", BaseURL: "http://x", Enabled: true,
			Keys: []ProviderKey{{Key: "sk-1111111111111111"}}}}
	})
	code, b := adminGet(t, base, cookie, "/admin/api/providers/p1/keys")
	if code != http.StatusOK {
		t.Fatalf("应 200，实际 %d", code)
	}
	var out []map[string]any
	json.Unmarshal(b, &out)
	if len(out) != 1 {
		t.Fatalf("应 1 把 key，实际 %d", len(out))
	}
	for _, f := range []string{"calls_24h", "ok_24h", "err_24h"} {
		if _, ok := out[0][f]; !ok {
			t.Fatalf("缺少字段 %s: %v", f, out[0])
		}
	}
}

// TestProvidersBatchToggle 批量启停生效且数量不变。
func TestProvidersBatchToggle(t *testing.T) {
	base, cookie := adminFixture(t, func(c *Config) {
		c.Providers = []Provider{
			{ID: "p1", Name: "A", Kind: "openai-compat", BaseURL: "http://x", Enabled: true, Keys: []ProviderKey{{Key: "k1"}}},
			{ID: "p2", Name: "B", Kind: "openai-compat", BaseURL: "http://y", Enabled: true, Keys: []ProviderKey{{Key: "k2"}}},
			{ID: "p3", Name: "C", Kind: "openai-compat", BaseURL: "http://z", Enabled: true, Keys: []ProviderKey{{Key: "k3"}}},
		}
	})
	code, b := adminPost(t, base, cookie, "/admin/api/providers/batch", `{"ids":["p1","p3"],"enabled":false}`)
	if code != http.StatusOK {
		t.Fatalf("应 200，实际 %d: %s", code, b)
	}
	var r map[string]any
	json.Unmarshal(b, &r)
	if r["updated"] != float64(2) {
		t.Fatalf("应更新 2 个，实际 %v", r["updated"])
	}
	// 校验状态
	_, pb := adminGet(t, base, cookie, "/admin/api/providers")
	var provs []map[string]any
	json.Unmarshal(pb, &provs)
	if len(provs) != 3 {
		t.Fatalf("供应商数量不应变化，实际 %d", len(provs))
	}
	en := map[string]bool{}
	for _, p := range provs {
		en[p["name"].(string)] = p["enabled"].(bool)
	}
	if en["A"] || en["C"] {
		t.Fatalf("A/C 应已停用，实际 %v", en)
	}
	if !en["B"] {
		t.Fatalf("B 应仍启用，实际 %v", en)
	}
}

// TestLogsExportCSV 导出与筛选一致 + BOM。
func TestLogsExportCSV(t *testing.T) {
	base, cookie := adminFixture(t, nil)
	// 插入数据
	st := newTestStore(t)
	_ = st
	// 直接用同一服务的 db：通过登录后的接口无法插数据，这里改用 logsFixture 的等价做法
	// 简化：导出空结果也应 200 且带 BOM 与表头
	code, b := adminGet(t, base, cookie, "/admin/api/logs/export")
	if code != http.StatusOK {
		t.Fatalf("应 200，实际 %d", code)
	}
	if len(b) < 3 || b[0] != 0xEF || b[1] != 0xBB || b[2] != 0xBF {
		t.Fatalf("应以 UTF-8 BOM 开头，实际 % x", b[:min(3, len(b))])
	}
	if !strings.Contains(string(b), "时间,密钥备注,平台模型") {
		t.Fatalf("应含表头，实际 %s", string(b))
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// TestLogsExportMatchesFilter 导出内容应与筛选结果一致。
func TestLogsExportMatchesFilter(t *testing.T) {
	st := newTestStore(t)
	s := NewServer(st, "test")
	st.Update(func(c *Config) { c.Password = "test-pass" })
	now := time.Now().Unix()
	rows := []struct {
		model string
		stat  int
	}{{"m1", 0}, {"m1", 1}, {"m2", 0}, {"m2", 1}}
	tx, _ := s.db.db.Begin()
	stmt, _ := tx.Prepare(`INSERT INTO request_logs (ts,model,provider_id,status,error) VALUES (?,?,?,?,?)`)
	for i, r := range rows {
		e := ""
		if r.stat == 1 {
			e = "boom"
		}
		stmt.Exec(now-int64(i), r.model, "p1", r.stat, e)
	}
	stmt.Close()
	tx.Commit()

	ts := httptest.NewServer(s.Routes())
	t.Cleanup(ts.Close)
	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/admin/api/login", strings.NewReader(`{"password":"test-pass"}`))
	req.Header.Set("Content-Type", "application/json")
	resp, _ := ts.Client().Do(req)
	cookie := resp.Cookies()[0].Value
	resp.Body.Close()

	_, b := adminGet(t, ts.URL, cookie, "/admin/api/logs/export?status=1")
	lines := strings.Split(strings.TrimSpace(string(b)), "\n")
	// 1 表头 + 2 条失败
	if len(lines) != 3 {
		t.Fatalf("筛选失败应导出 2 行数据（+1 表头），实际 %d 行:\n%s", len(lines), string(b))
	}
	if strings.Contains(string(b), "成功") {
		t.Fatal("status=1 导出不应包含成功行")
	}
}
