package gateway

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// keyPoolFixture 构造单供应商多 key 的测试环境，并记录上游实际收到的 key。
func keyPoolFixture(t *testing.T, keys []ProviderKey, provPatch func(*Provider)) (*httptest.Server, *[]string, *sync.Mutex) {
	t.Helper()
	var mu sync.Mutex
	got := []string{}
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		k := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		mu.Lock()
		got = append(got, k)
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"id":"1","object":"chat.completion","choices":[{"message":{"role":"assistant","content":"ok"}}],"usage":{"prompt_tokens":1,"completion_tokens":1}}`)
	}))
	t.Cleanup(up.Close)

	st := newTestStore(t)
	s := NewServer(st, "test")
	s.store.Update(func(c *Config) {
		c.Password = "test-pass"
		c.APIKeys = []APIKey{{Key: "sk-test", Note: "t", CreatedAt: 1}}
		p := Provider{ID: "p1", Name: "上游", Kind: "openai-compat", BaseURL: up.URL, Enabled: true, Keys: keys}
		if provPatch != nil {
			provPatch(&p)
		}
		c.Providers = []Provider{p}
		c.ProviderModels = []ProviderModel{{ID: "prm1", ProviderID: "p1", Model: "model-a", Enabled: true}}
		c.PlatformModels = []PlatformModel{{ID: "plat1", Name: "smart", Strategy: "round-robin", Enabled: true, MaxRetry: 3,
			Members: []Member{{ProviderModelID: "prm1", Weight: 1, Priority: 0, Enabled: true}}}}
	})
	ts := httptest.NewServer(s.Routes())
	t.Cleanup(ts.Close)
	return ts, &got, &mu
}

// chatWithSession 带 X-Session-Id 发起一次非流式对话。
func chatWithSession(t *testing.T, url, session string) int {
	t.Helper()
	req, _ := http.NewRequest(http.MethodPost, url+"/v1/chat/completions",
		strings.NewReader(`{"model":"smart","messages":[{"role":"user","content":"hi"}],"max_tokens":8}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer sk-test")
	req.Header.Set("X-Session-Id", session)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, resp.Body)
	return resp.StatusCode
}

// TestKeyPoolStickyStrategy：sticky 下同一会话连续请求应命中同一把 key。
func TestKeyPoolStickyStrategy(t *testing.T) {
	ts, got, mu := keyPoolFixture(t, []ProviderKey{{Key: "K1", Weight: 1}, {Key: "K2", Weight: 1}}, func(p *Provider) {
		p.KeyStrategy = "sticky"
	})
	for i := 0; i < 4; i++ {
		if code := chatWithSession(t, ts.URL, "sess-A"); code != 200 {
			t.Fatalf("第 %d 次请求应 200，实际 %d", i, code)
		}
	}
	mu.Lock()
	if len(*got) != 4 {
		mu.Unlock()
		t.Fatalf("应尝试 4 次，实际 %d", len(*got))
	}
	first := (*got)[0]
	snapshot := append([]string(nil), (*got)...)
	mu.Unlock()
	for i, k := range snapshot {
		if k != first {
			t.Fatalf("sticky 会话应命中同一把 key：第0次=%s 第%d次=%s（全部 %v）", first, i, k, snapshot)
		}
	}
}

// TestKeyPoolRoundRobinDefault：未配置策略时保持原有加权轮询（等权 key 会轮转）。
func TestKeyPoolRoundRobinDefault(t *testing.T) {
	ts, got, mu := keyPoolFixture(t, []ProviderKey{{Key: "K1", Weight: 1}, {Key: "K2", Weight: 1}}, nil)
	for i := 0; i < 4; i++ {
		if code := chatWithSession(t, ts.URL, "sess-B"); code != 200 {
			t.Fatalf("第 %d 次请求应 200，实际 %d", i, code)
		}
	}
	mu.Lock()
	defer mu.Unlock()
	seen := map[string]bool{}
	for _, k := range *got {
		seen[k] = true
	}
	if len(seen) < 2 {
		t.Fatalf("round-robin 应轮转使用两把 key，实际 %v", *got)
	}
}

// TestKeyPoolLeastInflight：least-inflight 下新请求应避开正忙的 key。
func TestKeyPoolLeastInflight(t *testing.T) {
	release := make(chan struct{})
	var mu sync.Mutex
	got := []string{}
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		k := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		mu.Lock()
		got = append(got, k)
		mu.Unlock()
		if k == "K1" {
			<-release // 占住 K1
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"id":"1","object":"chat.completion","choices":[{"message":{"role":"assistant","content":"ok"}}],"usage":{"prompt_tokens":1,"completion_tokens":1}}`)
	}))
	t.Cleanup(up.Close)

	st := newTestStore(t)
	s := NewServer(st, "test")
	s.store.Update(func(c *Config) {
		c.Password = "test-pass"
		c.APIKeys = []APIKey{{Key: "sk-test", CreatedAt: 1}}
		c.Providers = []Provider{{
			ID: "p1", Name: "上游", Kind: "openai-compat", BaseURL: up.URL, Enabled: true,
			KeyStrategy: "least-inflight",
			Keys:        []ProviderKey{{Key: "K1", Weight: 1}, {Key: "K2", Weight: 1}},
		}}
		c.ProviderModels = []ProviderModel{{ID: "prm1", ProviderID: "p1", Model: "model-a", Enabled: true}}
		c.PlatformModels = []PlatformModel{{ID: "plat1", Name: "smart", Strategy: "round-robin", Enabled: true, MaxRetry: 3,
			Members: []Member{{ProviderModelID: "prm1", Weight: 1, Priority: 0, Enabled: true}}}}
	})
	ts := httptest.NewServer(s.Routes())
	t.Cleanup(ts.Close)

	go func() { _ = chatWithSession(t, ts.URL, "s1") }() // 占住 K1
	time.Sleep(400 * time.Millisecond)

	if code := chatWithSession(t, ts.URL, "s2"); code != 200 {
		t.Fatalf("第二个请求应成功，实际 %d", code)
	}
	close(release)

	mu.Lock()
	defer mu.Unlock()
	if len(got) < 2 {
		t.Fatalf("应至少有 2 次上游调用，实际 %v", got)
	}
	if got[0] != "K1" {
		t.Fatalf("首个请求应命中 K1，实际 %v", got)
	}
	if got[1] != "K2" {
		t.Fatalf("least-inflight 下第二个请求应命中空闲的 K2，实际 %v", got)
	}
}

// TestKeyPoolMaxRetry：最大尝试密钥数限制生效。
func TestKeyPoolMaxRetry(t *testing.T) {
	var calls int32
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.WriteHeader(http.StatusInternalServerError)
		io.WriteString(w, `{"error":{"message":"boom"}}`)
	}))
	t.Cleanup(up.Close)

	st := newTestStore(t)
	s := NewServer(st, "test")
	s.store.Update(func(c *Config) {
		c.Password = "test-pass"
		c.Settings.TimeoutRetries = -1 // 关闭同 key 重试，隔离变量
		c.APIKeys = []APIKey{{Key: "sk-test", CreatedAt: 1}}
		c.Providers = []Provider{{
			ID: "p1", Name: "坏上游", Kind: "openai-compat", BaseURL: up.URL, Enabled: true,
			KeyMaxRetry: 1,
			Keys:        []ProviderKey{{Key: "K1", Weight: 1}, {Key: "K2", Weight: 1}},
		}}
		c.ProviderModels = []ProviderModel{{ID: "prm1", ProviderID: "p1", Model: "model-a", Enabled: true}}
		c.PlatformModels = []PlatformModel{{ID: "plat1", Name: "smart", Strategy: "round-robin", Enabled: true, MaxRetry: 3,
			Members: []Member{{ProviderModelID: "prm1", Weight: 1, Priority: 0, Enabled: true}}}}
	})
	ts := httptest.NewServer(s.Routes())
	t.Cleanup(ts.Close)

	if code := chatWithSession(t, ts.URL, "s"); code != http.StatusBadGateway {
		t.Fatalf("上游全失败应 502，实际 %d", code)
	}
	if n := atomic.LoadInt32(&calls); n != 1 {
		t.Fatalf("KeyMaxRetry=1 应只尝试 1 把 key，实际上游收到 %d 次", n)
	}
}

// TestKeyPoolNormalizeDefaults：旧配置零值归一到原行为（round-robin / 最多 5 把）。
func TestKeyPoolNormalizeDefaults(t *testing.T) {
	c := &Config{Providers: []Provider{{ID: "p1", Keys: []ProviderKey{{Key: "K1"}}}}}
	c.Normalize()
	p := c.Providers[0]
	if p.KeyStrategy != "round-robin" {
		t.Fatalf("KeyStrategy 默认应为 round-robin，实际 %q", p.KeyStrategy)
	}
	if p.KeyMaxRetry != 5 {
		t.Fatalf("KeyMaxRetry 默认应为 5，实际 %d", p.KeyMaxRetry)
	}
	// 非法策略回落
	c2 := &Config{Providers: []Provider{{ID: "p2", KeyStrategy: "bogus", Keys: []ProviderKey{{Key: "K1"}}}}}
	c2.Normalize()
	if c2.Providers[0].KeyStrategy != "round-robin" {
		t.Fatalf("非法策略应回落 round-robin，实际 %q", c2.Providers[0].KeyStrategy)
	}
}
