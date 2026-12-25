package gateway

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// TestCalcCostMicros 定价换算：美元/百万 tokens → 微美元整数。
func TestCalcCostMicros(t *testing.T) {
	p := &Pricing{InputPrice: 2_000_000, OutputPrice: 10_000_000, CachedInputPrice: 500_000}
	// 1M 输入(含 20 万缓存) + 10 万输出 = 0.8M*$2 + 0.2M*$0.5 + 0.1M*$10 = $2.7
	if got := CalcCostMicros(p, 1_000_000, 100_000, 200_000); got != 2_700_000 {
		t.Fatalf("应 2_700_000 micro USD，实际 %d", got)
	}
	// 缓存单价未配置(0) → 按输入单价计，避免缓存部分免费
	if got := CalcCostMicros(&Pricing{InputPrice: 2_000_000}, 1_000_000, 0, 200_000); got != 2_000_000 {
		t.Fatalf("缓存价缺省应按输入价计，实际 %d", got)
	}
	// 未定价 / 零 tokens
	if got := CalcCostMicros(nil, 100, 100, 0); got != 0 {
		t.Fatalf("nil 定价应 0，实际 %d", got)
	}
	if got := CalcCostMicros(&Pricing{}, 100, 100, 0); got != 0 {
		t.Fatalf("零定价应 0，实际 %d", got)
	}
	// cached > prompt 时截断，不产生负费用
	if got := CalcCostMicros(p, 100, 0, 200); got != 100*500_000/1_000_000 {
		t.Fatalf("cached>prompt 应截断，实际 %d", got)
	}
	// normalizePricing：负值归零；全 0 返回 nil
	if got := normalizePricing(&Pricing{InputPrice: -1}); got != nil {
		t.Fatalf("全 0 应归一化为 nil，实际 %+v", got)
	}
	if got := normalizePricing(&Pricing{InputPrice: 1_000_000, OutputPrice: -5}); got == nil || got.OutputPrice != 0 {
		t.Fatalf("负值应归零，实际 %+v", got)
	}
}

// TestCostRecordedAndStats 成功请求应按成员定价落成本、记录客户端密钥掩码，并进入统计汇总。
func TestCostRecordedAndStats(t *testing.T) {
	up := fakeUpstream(t, 200, "") // prompt 5 / completion 7
	st := newTestStore(t)
	s := NewServer(st, "test")
	seedOne(t, s, up.URL)
	s.store.Update(func(c *Config) {
		c.ProviderModels[0].Pricing = &Pricing{InputPrice: 2_000_000, OutputPrice: 10_000_000}
	})
	ts := httptest.NewServer(s.Routes())
	t.Cleanup(ts.Close)

	resp := chatRequest(t, ts.URL, "sk-test", `{"model":"smart","messages":[]}`)
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("请求应 200，实际 %d", resp.StatusCode)
	}
	// 5*2 + 7*10 = 80 micro USD
	const wantCost = int64(80)

	logs := s.db.QueryLogsRecent(5)
	if len(logs) != 1 {
		t.Fatalf("应 1 条日志，实际 %d", len(logs))
	}
	if logs[0].CostMicros != wantCost {
		t.Fatalf("日志费用应 %d，实际 %d", wantCost, logs[0].CostMicros)
	}
	if logs[0].ClientKey != MaskKey("sk-test") {
		t.Fatalf("日志应记录客户端密钥掩码，实际 %q", logs[0].ClientKey)
	}

	day := time.Now().Format("2006-01-02")
	s.store.Update(func(c *Config) { c.Password = "test-pass" })
	req, _ := http.NewRequest(http.MethodGet, ts.URL+"/admin/api/stats?from="+day+"&to="+day, nil)
	req.AddCookie(&http.Cookie{Name: sessionCookie, Value: loginCookie(t, ts.URL)})
	r2, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer r2.Body.Close()
	var out struct {
		Totals map[string]any   `json:"totals"`
		Rows   []map[string]any `json:"rows"`
	}
	if err := json.NewDecoder(r2.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	if v, _ := out.Totals["cost_micros"].(float64); int64(v) != wantCost {
		t.Fatalf("totals.cost_micros 应 %d，实际 %v", wantCost, out.Totals["cost_micros"])
	}
	if len(out.Rows) != 1 {
		t.Fatalf("应 1 行明细，实际 %d", len(out.Rows))
	}
	if v, _ := out.Rows[0]["cost_micros"].(float64); int64(v) != wantCost {
		t.Fatalf("明细 cost_micros 应 %d，实际 %v", wantCost, out.Rows[0]["cost_micros"])
	}
}

// TestClientKeyDailyTokenQuota 日 token 配额：首条超限后第二条 429，且不再打上游。
func TestClientKeyDailyTokenQuota(t *testing.T) {
	var hits int64
	up := countingUpstream(t, 200, &hits) // usage 5+7=12
	st := newTestStore(t)
	s := NewServer(st, "test")
	seedOne(t, s, up.URL)
	s.store.Update(func(c *Config) { c.APIKeys[0].DailyTokenLimit = 10 })
	ts := httptest.NewServer(s.Routes())
	t.Cleanup(ts.Close)

	resp := chatRequest(t, ts.URL, "sk-test", `{"model":"smart","messages":[]}`)
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("首条应 200，实际 %d", resp.StatusCode)
	}

	resp2 := chatRequest(t, ts.URL, "sk-test", `{"model":"smart","messages":[]}`)
	body, _ := io.ReadAll(resp2.Body)
	resp2.Body.Close()
	if resp2.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("超额应 429，实际 %d: %s", resp2.StatusCode, body)
	}
	if resp2.Header.Get("Retry-After") == "" {
		t.Fatalf("429 应带 Retry-After 响应头")
	}
	var e struct {
		Error struct {
			Type    string `json:"type"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &e); err != nil {
		t.Fatalf("错误响应不是 JSON: %s", body)
	}
	if e.Error.Type != "daily_token_limit" {
		t.Fatalf("错误类型应 daily_token_limit，实际 %q (%s)", e.Error.Type, body)
	}
	if !strings.Contains(e.Error.Message, "重置") {
		t.Fatalf("错误信息应包含重置时间，实际 %q", e.Error.Message)
	}
	if got := atomic.LoadInt64(&hits); got != 1 {
		t.Fatalf("被配额拒绝的请求不应打上游，上游命中 %d", got)
	}
}

// TestClientKeyExpired 过期密钥：chat 与 /v1/models 均返回 401 key_expired。
func TestClientKeyExpired(t *testing.T) {
	up := fakeUpstream(t, 200, "")
	st := newTestStore(t)
	s := NewServer(st, "test")
	seedOne(t, s, up.URL)
	s.store.Update(func(c *Config) { c.APIKeys[0].ExpiresAt = time.Now().Unix() - 1 })
	ts := httptest.NewServer(s.Routes())
	t.Cleanup(ts.Close)

	resp := chatRequest(t, ts.URL, "sk-test", `{"model":"smart","messages":[]}`)
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized || !strings.Contains(string(body), "key_expired") {
		t.Fatalf("过期密钥应 401 key_expired，实际 %d: %s", resp.StatusCode, body)
	}

	req, _ := http.NewRequest(http.MethodGet, ts.URL+"/v1/models", nil)
	req.Header.Set("Authorization", "Bearer sk-test")
	mr, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	mbody, _ := io.ReadAll(mr.Body)
	mr.Body.Close()
	if mr.StatusCode != http.StatusUnauthorized || !strings.Contains(string(mbody), "key_expired") {
		t.Fatalf("/v1/models 过期密钥应 401 key_expired，实际 %d: %s", mr.StatusCode, mbody)
	}
}

// TestQuotaManagerDayRollover 直接验证 QuotaManager：DB 回填、日配额、跨日刷新与速率限制。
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
	q.AddUsage(mask, 25, 6, 0, now) // 101/100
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
	mq.AddUsage(mmask, 110, 0, 0, day1)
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

	// 费用配额：日费用上限
	ckey := APIKey{Key: "sk-quota-cost-1234567890", DailyCostMicros: 1000}
	cmask := MaskKey(ckey.Key)
	cq := NewQuotaManager(s.db)
	cnow := time.Date(2026, 12, 25, 15, 0, 0, 0, time.Local)
	s.db.InsertLog(RequestLog{Time: cnow.Unix(), Final: true, ClientKey: cmask, CostMicros: 600, Status: 0})
	if d := cq.Check(ckey, cnow); d != nil {
		t.Fatalf("600/1000 应放行，实际 %+v", d)
	}
	cq.AddUsage(cmask, 0, 0, 500, cnow) // 1100/1000
	if d := cq.Check(ckey, cnow); d == nil || d.Code != "daily_cost_limit" {
		t.Fatalf("应 daily_cost_limit，实际 %+v", d)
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
	resp := put(`{"daily_token_limit":1000,"monthly_token_limit":20000,"daily_cost_micros":5000000,"monthly_cost_micros":90000000,"rate_limit":5,"expires_at":1893456000}`)
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("PUT 配额应 200，实际 %d", resp.StatusCode)
	}

	st.View(func(c *Config) {
		k := c.APIKeys[0]
		if k.DailyTokenLimit != 1000 || k.MonthlyTokenLimit != 20000 || k.DailyCostMicros != 5000000 || k.MonthlyCostMicros != 90000000 || k.RateLimit != 5 || k.RateWindowSec != 60 || k.ExpiresAt != 1893456000 {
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
	s.db.InsertLog(RequestLog{Time: time.Now().Unix(), Final: true, ClientKey: MaskKey("sk-quota-api-key-1234567890"), PromptTok: 10, ComplTok: 5, CostMicros: 123, Status: 0})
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
	if len(list) != 1 || list[0].UsageToday.Requests != 1 || list[0].UsageToday.Tokens != 15 || list[0].UsageToday.CostMicros != 123 {
		t.Fatalf("usage_today 异常: %+v", list)
	}
	if list[0].UsageMonth.Tokens != 15 {
		t.Fatalf("usage_month 异常: %+v", list[0].UsageMonth)
	}

	// 新建密钥带配额
	req2, _ := http.NewRequest(http.MethodPost, ts.URL+"/admin/api/keys", strings.NewReader(`{"note":"c","daily_token_limit":50,"rate_limit":3}`))
	req2.Header.Set("Content-Type", "application/json")
	req2.AddCookie(&http.Cookie{Name: sessionCookie, Value: cookie})
	cr, err := http.DefaultClient.Do(req2)
	if err != nil {
		t.Fatal(err)
	}
	cr.Body.Close()
	if cr.StatusCode != http.StatusOK {
		t.Fatalf("新建密钥应 200，实际 %d", cr.StatusCode)
	}
	st.View(func(c *Config) {
		found := false
		for _, k := range c.APIKeys {
			if k.Note == "c" {
				found = true
				if k.DailyTokenLimit != 50 || k.RateLimit != 3 || k.RateWindowSec != 60 {
					t.Fatalf("新建密钥配额异常: %+v", k)
				}
			}
		}
		if !found {
			t.Fatal("未找到新建密钥")
		}
	})
}

// TestProviderModelPricingAPI 供应商模型定价更新：只传 pricing 不清 enabled/其他字段；全 0 清除。
func TestProviderModelPricingAPI(t *testing.T) {
	st := newTestStore(t)
	s := NewServer(st, "test")
	seedTwoProviders(s, "http://127.0.0.1:1", "http://127.0.0.1:1")
	ts := httptest.NewServer(s.Routes())
	t.Cleanup(ts.Close)
	cookie := loginCookie(t, ts.URL)

	req, _ := http.NewRequest(http.MethodPut, ts.URL+"/admin/api/provider-models/prm1",
		strings.NewReader(`{"pricing":{"input_price":2000000,"output_price":10000000,"cached_input_price":500000}}`))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(&http.Cookie{Name: sessionCookie, Value: cookie})
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("PUT pricing 应 200，实际 %d", resp.StatusCode)
	}
	st.View(func(c *Config) {
		m, _ := c.FindProviderModel("prm1")
		if !m.Enabled {
			t.Fatal("只改 pricing 不应改动 enabled")
		}
		if m.Pricing == nil || m.Pricing.InputPrice != 2_000_000 || m.Pricing.OutputPrice != 10_000_000 || m.Pricing.CachedInputPrice != 500_000 {
			t.Fatalf("定价保存异常: %+v", m.Pricing)
		}
	})

	// 只改 enabled 不应丢定价
	req2, _ := http.NewRequest(http.MethodPut, ts.URL+"/admin/api/provider-models/prm1", strings.NewReader(`{"enabled":false}`))
	req2.Header.Set("Content-Type", "application/json")
	req2.AddCookie(&http.Cookie{Name: sessionCookie, Value: cookie})
	resp2, err := http.DefaultClient.Do(req2)
	if err != nil {
		t.Fatal(err)
	}
	resp2.Body.Close()
	st.View(func(c *Config) {
		m, _ := c.FindProviderModel("prm1")
		if m.Enabled || m.Pricing == nil || m.Pricing.InputPrice != 2_000_000 {
			t.Fatalf("只改 enabled 不应丢定价: %+v", m)
		}
	})

	// 全 0 清除定价
	req3, _ := http.NewRequest(http.MethodPut, ts.URL+"/admin/api/provider-models/prm1",
		strings.NewReader(`{"pricing":{"input_price":0,"output_price":0,"cached_input_price":0}}`))
	req3.Header.Set("Content-Type", "application/json")
	req3.AddCookie(&http.Cookie{Name: sessionCookie, Value: cookie})
	resp3, err := http.DefaultClient.Do(req3)
	if err != nil {
		t.Fatal(err)
	}
	resp3.Body.Close()
	st.View(func(c *Config) {
		m, _ := c.FindProviderModel("prm1")
		if m.Pricing != nil {
			t.Fatalf("全 0 应清除定价，实际 %+v", m.Pricing)
		}
	})
}

// TestLogsFilterByClientKeyAndCSV 按客户端密钥筛选（完整密钥/掩码均可）+ CSV 含费用与客户端密钥。
func TestLogsFilterByClientKeyAndCSV(t *testing.T) {
	st := newTestStore(t)
	s := NewServer(st, "test")
	s.store.Update(func(c *Config) { c.Password = "test-pass" })
	now := time.Now().Unix()
	keyA := "sk-1111111111111111"
	keyB := "sk-2222222222222222"
	s.db.InsertLog(RequestLog{Time: now - 30, Model: "m1", ProviderID: "p1", Status: 0, Final: true, ClientKey: MaskKey(keyA), CostMicros: 123})
	s.db.InsertLog(RequestLog{Time: now - 20, Model: "m1", ProviderID: "p1", Status: 0, Final: true, ClientKey: MaskKey(keyA), CostMicros: 200})
	s.db.InsertLog(RequestLog{Time: now - 10, Model: "m1", ProviderID: "p1", Status: 0, Final: true, ClientKey: MaskKey(keyB), CostMicros: 50})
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

	// CSV 导出：带客户端密钥与费用列，费用格式为 6 位小数
	req, _ := http.NewRequest(http.MethodGet, ts.URL+"/admin/api/logs/export?client_key="+keyA, nil)
	req.AddCookie(&http.Cookie{Name: sessionCookie, Value: cookie})
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	text := string(b)
	if !strings.Contains(text, "客户端密钥,费用USD") {
		t.Fatalf("CSV 表头应含客户端密钥与费用列，实际:\n%s", text)
	}
	lines := strings.Split(strings.TrimSpace(text), "\n")
	if len(lines) != 3 {
		t.Fatalf("应 1 表头 + 2 数据行，实际 %d 行:\n%s", len(lines), text)
	}
	if !strings.Contains(text, "0.000123") || !strings.Contains(text, "0.000200") {
		t.Fatalf("CSV 应包含费用值，实际:\n%s", text)
	}
}

// TestRebuildStatsKeepsCost 从日志重算每日统计时，费用也应保留/恢复。
func TestRebuildStatsKeepsCost(t *testing.T) {
	st := newTestStore(t)
	s := NewServer(st, "test")
	day := time.Now().Format("2006-01-02")
	s.db.InsertLog(RequestLog{Time: time.Now().Unix(), Model: "smart", ProviderID: "p1", Status: 0, Final: true, PromptTok: 10, ComplTok: 20, CostMicros: 500})
	s.db.RebuildStatsFromLogs()
	rows, _, _, ptok, ctok, _ := s.db.QueryStats(day, day)
	if len(rows) != 1 {
		t.Fatalf("应 1 行统计，实际 %d", len(rows))
	}
	if rows[0].CostMicros != 500 {
		t.Fatalf("重算后 cost 应 500，实际 %d", rows[0].CostMicros)
	}
	if ptok != 10 || ctok != 20 {
		t.Fatalf("tokens 异常: %d/%d", ptok, ctok)
	}
}
