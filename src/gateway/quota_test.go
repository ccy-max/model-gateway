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

// TestClientKeyDailyTokenQuota 客户端密钥日 token 配额：超限 429 且带 Retry-After，不发起上游调用。
func TestClientKeyDailyTokenQuota(t *testing.T) {
	st := newTestStore(t)
	s := NewServer(st, "test")
	st.Update(func(c *Config) {
		c.Password = "test-pass"
		c.APIKeys = []APIKey{{Key: "sk-quota-tok-1234567890", DailyTokenLimit: 10}}
		c.PlatformModels = []PlatformModel{{ID: "pm1", Name: "m1", Enabled: true, Strategy: "sticky", Members: nil}}
	})
	ts := httptest.NewServer(s.Routes())
	t.Cleanup(ts.Close)
	cookie := loginCookie(t, ts.URL)

	// 写入一条今日 10 tokens 的 final 日志（模拟已用完配额）
	s.db.InsertLog(RequestLog{Time: time.Now().Unix(), Final: true, ClientKey: MaskKey("sk-quota-tok-1234567890"), PromptTok: 6, ComplTok: 4, Status: 0})
	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/v1/chat/completions", strings.NewReader(`{"model":"m1","messages":[{"role":"user","content":"hi"}]}`))
	req.Header.Set("Authorization", "Bearer sk-quota-tok-1234567890")
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("应 429，实际 %d: %s", resp.StatusCode, body)
	}
	if !strings.Contains(string(body), "daily_token_limit") {
		t.Fatalf("错误码应为 daily_token_limit: %s", body)
	}
	if resp.Header.Get("Retry-After") == "" {
		t.Fatal("应带 Retry-After 响应头")
	}
	_ = cookie
}

// TestClientKeyExpired 过期密钥返回 401 key_expired。
func TestClientKeyExpired(t *testing.T) {
	st := newTestStore(t)
	s := NewServer(st, "test")
	st.Update(func(c *Config) {
		c.APIKeys = []APIKey{{Key: "sk-expired-1234567890", ExpiresAt: time.Now().Unix() - 60}}
	})
	ts := httptest.NewServer(s.Routes())
	t.Cleanup(ts.Close)
	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/v1/chat/completions", strings.NewReader(`{"model":"m1","messages":[{"role":"user","content":"hi"}]}`))
	req.Header.Set("Authorization", "Bearer sk-expired-1234567890")
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusUnauthorized || !strings.Contains(string(body), "key_expired") {
		t.Fatalf("应 401 key_expired，实际 %d: %s", resp.StatusCode, body)
	}
}

// TestQuotaManagerDayRollover 日/月配额重置、速率滑动窗口。
func TestQuotaManagerDayRollover(t *testing.T) {
	st := newTestStore(t)
	s := NewServer(st, "test")
	key := APIKey{Key: "sk-quota-day-1234567890", DailyTokenLimit: 100}
	mask := MaskKey(key.Key)
	now := time.Date(2026, 12, 25, 10, 0, 0, 0, time.Local)
	// 当天已有 60+10=70 tokens 的历史日志（模拟重启前用量）
	s.db.InsertLog(RequestLog{Time: now.Add(-time.Hour).Unix(), Final: true, ClientKey: mask, PromptTok: 60, ComplTok: 10, Status: 0})

	q := NewQuotaManager(s.db)
	if d := q.Check(key, now); d != nil {
		t.Fatalf("70/100 应放行，实际被拒: %+v", d)
	}
	q.AddUsage(mask, 25, 6, now) // 101/100
	d := q.Check(key, now.Add(time.Minute))
	if d == nil || d.Code != "daily_token_limit" {
		t.Fatalf("应 daily_token_limit，实际 %+v", d)
	}
	if d.RetryAfter <= 0 {
		t.Fatalf("Retry-After 应 >0，实际 %d", d.RetryAfter)
	}
	// 跨日：重新从 DB 回填，今日用量归零 → 放行
	next := time.Date(2026, 12, 26, 0, 1, 0, 0, time.Local)
	if d := q.Check(key, next); d != nil {
		t.Fatalf("跨日应重置放行，实际 %+v", d)
	}

	// 月配额：月内累计超限后拦截，跨月放行
	mkey := APIKey{Key: "sk-quota-month-1234567890", MonthlyTokenLimit: 100}
	mmask := MaskKey(mkey.Key)
	mq := NewQuotaManager(s.db)
	day1 := time.Date(2026, 12, 25, 10, 0, 0, 0, time.Local)
	mq.AddUsage(mmask, 110, 0, day1)
	if d := mq.Check(mkey, day1); d == nil || d.Code != "monthly_token_limit" {
		t.Fatalf("应 monthly_token_limit，实际 %+v", d)
	}
	if d := mq.Check(mkey, time.Date(2027, 1, 1, 0, 0, 0, 0, time.Local)); d != nil {
		t.Fatalf("跨月应重置，实际 %+v", d)
	}

	// 速率限制：2 次 / 60 秒
	rkey := APIKey{Key: "sk-quota-rate-1234567890", RateLimit: 2, RateWindowSec: 60}
	rq := NewQuotaManager(s.db)
	t0 := time.Date(2026, 12, 25, 12, 0, 0, 0, time.Local)
	for i := 0; i < 2; i++ {
		if d := rq.Check(rkey, t0.Add(time.Duration(i)*time.Second)); d != nil {
			t.Fatalf("第 %d 次应放行，实际 %+v", i+1, d)
		}
		rq.RecordRequest(rkey, t0.Add(time.Duration(i)*time.Second))
	}
	d = rq.Check(rkey, t0.Add(2*time.Second))
	if d == nil || d.Code != "rate_limited" {
		t.Fatalf("第 3 次应 rate_limited，实际 %+v", d)
	}
	if d.RetryAfter <= 0 || d.RetryAfter > 60 {
		t.Fatalf("Retry-After 应在 1~60 秒，实际 %d", d.RetryAfter)
	}
	if d := rq.Check(rkey, t0.Add(61*time.Second)); d != nil {
		t.Fatalf("窗口滑过后应放行，实际 %+v", d)
	}
}

// TestKeyQuotaAPI 密钥接口：配额字段读写、负数清洗、速率窗口默认 60、用量字段返回。
func TestKeyQuotaAPI(t *testing.T) {
	st := newTestStore(t)
	s := NewServer(st, "test")
	st.Update(func(c *Config) {
		c.Password = "test-pass"
		c.APIKeys = []APIKey{{Key: "sk-quota-api-key-1234567890", Note: "旧", CreatedAt: 1}}
	})
	ts := httptest.NewServer(s.Routes())
	t.Cleanup(ts.Close)
	cookie := loginCookie(t, ts.URL)

	put := func(body string) *http.Response {
		req, _ := http.NewRequest(http.MethodPut, ts.URL+"/admin/api/keys/sk-quota-api-key-1234567890", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(&http.Cookie{Name: sessionCookie, Value: cookie})
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		return resp
	}
	resp := put(`{"daily_token_limit":1000,"monthly_token_limit":20000,"rate_limit":5,"expires_at":1893456000}`)
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("PUT 配额应 200，实际 %d", resp.StatusCode)
	}

	st.View(func(c *Config) {
		k := c.APIKeys[0]
		if k.DailyTokenLimit != 1000 || k.MonthlyTokenLimit != 20000 || k.RateLimit != 5 || k.RateWindowSec != 60 || k.ExpiresAt != 1893456000 {
			t.Fatalf("配额字段保存异常: %+v", k)
		}
	})

	// 只改备注不应清空配额
	resp = put(`{"note":"新备注"}`)
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	st.View(func(c *Config) {
		k := c.APIKeys[0]
		if k.Note != "新备注" || k.DailyTokenLimit != 1000 || k.RateLimit != 5 {
			t.Fatalf("只改备注不应影响配额: %+v", k)
		}
	})

	// 负数清洗
	resp = put(`{"daily_token_limit":-5,"rate_limit":-2}`)
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	st.View(func(c *Config) {
		if c.APIKeys[0].DailyTokenLimit != 0 || c.APIKeys[0].RateLimit != 0 {
			t.Fatalf("负数应归零: %+v", c.APIKeys[0])
		}
	})

	// GET 返回 usage_today / usage_month
	s.db.InsertLog(RequestLog{Time: time.Now().Unix(), Final: true, ClientKey: MaskKey("sk-quota-api-key-1234567890"), PromptTok: 10, ComplTok: 5, Status: 0})
	req, _ := http.NewRequest(http.MethodGet, ts.URL+"/admin/api/keys", nil)
	req.AddCookie(&http.Cookie{Name: sessionCookie, Value: cookie})
	gr, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer gr.Body.Close()
	var list []struct {
		Key        string      `json:"key"`
		UsageToday KeyUsageAgg `json:"usage_today"`
		UsageMonth KeyUsageAgg `json:"usage_month"`
	}
	if err := json.NewDecoder(gr.Body).Decode(&list); err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].UsageToday.Requests != 1 || list[0].UsageToday.Tokens != 15 {
		t.Fatalf("usage_today 异常: %+v", list)
	}
	if list[0].UsageMonth.Tokens != 15 {
		t.Fatalf("usage_month 异常: %+v", list[0].UsageMonth)
	}
}

// TestLogsFilterByClientKeyAndCSV 按客户端密钥筛选（完整 key / 掩码）与 CSV 导出。
func TestLogsFilterByClientKeyAndCSV(t *testing.T) {
	st := newTestStore(t)
	s := NewServer(st, "test")
	s.store.Update(func(c *Config) { c.Password = "test-pass" })
	now := time.Now().Unix()
	keyA := "sk-1111111111111111"
	keyB := "sk-2222222222222222"
	s.db.InsertLog(RequestLog{Time: now - 30, Model: "m1", ProviderID: "p1", Status: 0, Final: true, ClientKey: MaskKey(keyA)})
	s.db.InsertLog(RequestLog{Time: now - 20, Model: "m1", ProviderID: "p1", Status: 0, Final: true, ClientKey: MaskKey(keyA)})
	s.db.InsertLog(RequestLog{Time: now - 10, Model: "m1", ProviderID: "p1", Status: 0, Final: true, ClientKey: MaskKey(keyB)})
	ts := httptest.NewServer(s.Routes())
	t.Cleanup(ts.Close)
	cookie := loginCookie(t, ts.URL)

	for _, ck := range []string{keyA, MaskKey(keyA)} {
		req, _ := http.NewRequest(http.MethodGet, ts.URL+"/admin/api/logs?client_key="+ck, nil)
		req.AddCookie(&http.Cookie{Name: sessionCookie, Value: cookie})
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		var out struct {
			Total int64            `json:"total"`
			Logs  []map[string]any `json:"logs"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&out)
		resp.Body.Close()
		if out.Total != 2 || len(out.Logs) != 2 {
			t.Fatalf("client_key=%s 应命中 2 条，实际 total=%d len=%d", ck, out.Total, len(out.Logs))
		}
		for _, l := range out.Logs {
			if l["client_key"] != MaskKey(keyA) {
				t.Fatalf("返回了不匹配的密钥: %v", l["client_key"])
			}
		}
	}

	// CSV 导出：带客户端密钥列
	req, _ := http.NewRequest(http.MethodGet, ts.URL+"/admin/api/logs/export?client_key="+keyA, nil)
	req.AddCookie(&http.Cookie{Name: sessionCookie, Value: cookie})
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	text := string(b)
	if !strings.Contains(text, "错误,客户端密钥") {
		t.Fatalf("CSV 表头应含客户端密钥列，实际:\n%s", text)
	}
	lines := strings.Split(strings.TrimSpace(text), "\n")
	if len(lines) != 3 {
		t.Fatalf("应 1 表头 + 2 数据行，实际 %d 行:\n%s", len(lines), text)
	}
}
