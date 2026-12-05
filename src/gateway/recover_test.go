package gateway

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

// TestRecoverMiddlewareReturns500 handler panic 后客户端应收到 500 与 internal_error。
func TestRecoverMiddlewareReturns500(t *testing.T) {
	s := NewServer(newTestStore(t), "test")
	h := s.recoverMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("boom")
	}))
	ts := httptest.NewServer(h)
	t.Cleanup(ts.Close)

	resp, err := http.Get(ts.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("应返回 500，实际 %d", resp.StatusCode)
	}
	b, _ := io.ReadAll(resp.Body)
	var body map[string]any
	if err := json.Unmarshal(b, &body); err != nil {
		t.Fatalf("响应应为 JSON: %v / %s", err, b)
	}
	e, _ := body["error"].(map[string]any)
	if e["type"] != "internal_error" {
		t.Fatalf("应含 type=internal_error，实际 %s", b)
	}
	if !strings.Contains(string(b), "服务内部错误") {
		t.Fatalf("应含中文错误说明，实际 %s", b)
	}
}

// TestRecoverMiddlewareConcurrentIsolation 并发中个别 panic 不应影响其他请求。
func TestRecoverMiddlewareConcurrentIsolation(t *testing.T) {
	s := NewServer(newTestStore(t), "test")
	var n int32
	h := s.recoverMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if atomic.AddInt32(&n, 1) == 1 {
			panic("boom")
		}
		w.WriteHeader(http.StatusOK)
		io.WriteString(w, "ok")
	}))
	ts := httptest.NewServer(h)
	t.Cleanup(ts.Close)

	const total = 50
	var wg sync.WaitGroup
	var okCount, errCount int32
	for i := 0; i < total; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			resp, err := http.Get(ts.URL)
			if err != nil {
				atomic.AddInt32(&errCount, 1)
				return
			}
			defer resp.Body.Close()
			io.Copy(io.Discard, resp.Body)
			if resp.StatusCode == http.StatusOK {
				atomic.AddInt32(&okCount, 1)
			} else {
				atomic.AddInt32(&errCount, 1)
			}
		}()
	}
	wg.Wait()
	if got := atomic.LoadInt32(&errCount); got != 1 {
		t.Fatalf("应恰好 1 个 500，实际 %d 个非 200", got)
	}
	if got := atomic.LoadInt32(&okCount); got != total-1 {
		t.Fatalf("其余 %d 个应为 200，实际 %d", total-1, got)
	}
}

// TestRecoverMiddlewareAfterWriteHeader 已写出响应头后的 panic 不应再写 500（避免双重写）。
func TestRecoverMiddlewareAfterWriteHeader(t *testing.T) {
	s := NewServer(newTestStore(t), "test")
	h := s.recoverMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		io.WriteString(w, "partial")
		panic("late boom")
	}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("已写出后不应改状态码，实际 %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "partial") {
		t.Fatalf("已写出的内容应保留，实际 %q", rec.Body.String())
	}
}
