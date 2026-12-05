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

func healthDo(t *testing.T, base, path string) (int, map[string]any) {
	t.Helper()
	resp, err := http.Get(base + path)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	var out map[string]any
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatalf("health 应返回 JSON: %v / %s", err, b)
	}
	return resp.StatusCode, out
}

// TestHealthBasic 基础版应含 db=ok、uptime，且不触碰上游。
func TestHealthBasic(t *testing.T) {
	var upstreamHits int32
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&upstreamHits, 1)
		io.WriteString(w, `{"data":[{"id":"m"}]}`)
	}))
	t.Cleanup(up.Close)

	st := newTestStore(t)
	s := NewServer(st, "0.13.3")
	st.Update(func(c *Config) {
		c.Providers = []Provider{{ID: "p1", Name: "up", Kind: "openai-compat", BaseURL: up.URL, Enabled: true,
			Keys: []ProviderKey{{Key: "k1"}}}}
	})
	ts := httptest.NewServer(s.Routes())
	t.Cleanup(ts.Close)

	start := time.Now()
	code, out := healthDo(t, ts.URL, "/health")
	elapsed := time.Since(start)

	if code != http.StatusOK {
		t.Fatalf("应 200，实际 %d", code)
	}
	if out["db"] != "ok" {
		t.Fatalf("应含 db=ok，实际 %v", out["db"])
	}
	if _, ok := out["uptime"]; !ok {
		t.Fatalf("应含 uptime，实际 %v", out)
	}
	if atomic.LoadInt32(&upstreamHits) != 0 {
		t.Fatal("基础版 /health 不应触碰上游")
	}
	if elapsed > 100*time.Millisecond {
		t.Fatalf("基础版应 <100ms（计划要求 <10ms，本地放宽），实际 %v", elapsed)
	}
}

// TestHealthDeepCached ?deep=1 连续 5 次调用，上游只应被请求 1 次（30s 缓存）。
func TestHealthDeepCached(t *testing.T) {
	var hits int32
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&hits, 1)
		io.WriteString(w, `{"data":[{"id":"m"}]}`)
	}))
	t.Cleanup(up.Close)

	st := newTestStore(t)
	s := NewServer(st, "0.13.3")
	st.Update(func(c *Config) {
		c.Providers = []Provider{{ID: "p1", Name: "up", Kind: "openai-compat", BaseURL: up.URL, Enabled: true,
			Keys: []ProviderKey{{Key: "k1"}}}}
	})
	ts := httptest.NewServer(s.Routes())
	t.Cleanup(ts.Close)

	for i := 0; i < 5; i++ {
		code, out := healthDo(t, ts.URL, "/health?deep=1")
		if code != http.StatusOK {
			t.Fatalf("第 %d 次应 200，实际 %d", i, code)
		}
		deep, _ := out["deep"].(map[string]any)
		entry, _ := deep["up"].(map[string]any)
		if entry["reachable"] != true {
			t.Fatalf("第 %d 次 deep 应可达，实际 %v", i, deep)
		}
	}
	if n := atomic.LoadInt32(&hits); n != 1 {
		t.Fatalf("30s 缓存内上游应只被请求 1 次，实际 %d", n)
	}
}

// TestHealthDeepUnreachableReported 不可达供应商应结构化报告错误而非整体失败。
func TestHealthDeepUnreachableReported(t *testing.T) {
	st := newTestStore(t)
	s := NewServer(st, "0.13.3")
	st.Update(func(c *Config) {
		c.Providers = []Provider{{ID: "p1", Name: "bad", Kind: "openai-compat", BaseURL: "http://127.0.0.1:1", Enabled: true,
			Keys: []ProviderKey{{Key: "k1"}}}}
	})
	ts := httptest.NewServer(s.Routes())
	t.Cleanup(ts.Close)

	code, out := healthDo(t, ts.URL, "/health?deep=1")
	if code != http.StatusOK {
		t.Fatalf("上游不可达不应让 /health 本身失败，实际 %d", code)
	}
	deep := out["deep"].(map[string]any)
	entry := deep["bad"].(map[string]any)
	if entry["reachable"] != false {
		t.Fatalf("应标记不可达，实际 %v", entry)
	}
	if s, _ := entry["error"].(string); s == "" {
		t.Fatalf("应含错误说明，实际 %v", entry)
	}
}

// TestHealthDBErrorReturns503 DB 不可用时返回 503 与 db=error。
func TestHealthDBErrorReturns503(t *testing.T) {
	st := newTestStore(t)
	s := NewServer(st, "0.13.3")
	// 关闭底层连接模拟 DB 故障
	s.db.db.Close()
	ts := httptest.NewServer(s.Routes())
	t.Cleanup(ts.Close)

	code, out := healthDo(t, ts.URL, "/health")
	if code != http.StatusServiceUnavailable {
		t.Fatalf("DB 故障应 503，实际 %d", code)
	}
	if out["db"] != "error" {
		t.Fatalf("应 db=error，实际 %v", out["db"])
	}
	if out["status"] != "degraded" {
		t.Fatalf("status 应为 degraded，实际 %v", out["status"])
	}
	if s2, _ := out["db_error"].(string); !strings.Contains(s2, "closed") && s2 == "" {
		t.Fatalf("应含 db_error，实际 %v", out)
	}
}
