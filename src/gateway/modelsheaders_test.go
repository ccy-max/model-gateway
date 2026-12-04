package gateway

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestRemoteModelsCustomHeaders 模型目录拉取应带上供应商配置的自定义请求头，
// 且自定义 Authorization 能覆盖默认的 Bearer key。
func TestRemoteModelsCustomHeaders(t *testing.T) {
	var gotHeader http.Header
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotHeader = r.Header.Clone()
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"data":[{"id":"custom-model"}]}`)
	}))
	t.Cleanup(up.Close)

	st := newTestStore(t)
	s := NewServer(st, "test")
	s.store.Update(func(c *Config) {
		c.Password = "test-pass"
		c.Providers = []Provider{{
			ID: "p1", Name: "需鉴权上游", Kind: "openai-compat", BaseURL: up.URL, Enabled: true,
			Keys:          []ProviderKey{{Key: "sk-key1"}},
			ModelsHeaders: map[string]string{"X-Api-Key": "secret-xyz", "Authorization": "Token override-123"},
		}}
	})

	// 管理接口登录（带 cookie）
	ts := httptest.NewServer(s.Routes())
	t.Cleanup(ts.Close)
	client := ts.Client()
	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/admin/api/login", strings.NewReader(`{"password":"test-pass"}`))
	req.Header.Set("Content-Type", "application/json")
	loginResp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if len(loginResp.Cookies()) == 0 {
		t.Fatal("登录未拿到 cookie")
	}
	cookie := loginResp.Cookies()[0]
	loginResp.Body.Close()

	req, _ = http.NewRequest(http.MethodGet, ts.URL+"/admin/api/providers/p1/models/remote", nil)
	req.AddCookie(cookie)
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		t.Fatalf("拉取模型目录应 200，实际 %d: %s", resp.StatusCode, b)
	}
	if gotHeader.Get("X-Api-Key") != "secret-xyz" {
		t.Fatalf("自定义 X-Api-Key 未注入，实际 %q（全部头 %v）", gotHeader.Get("X-Api-Key"), gotHeader)
	}
	if gotHeader.Get("Authorization") != "Token override-123" {
		t.Fatalf("自定义 Authorization 应覆盖默认 Bearer，实际 %q", gotHeader.Get("Authorization"))
	}
	var out []map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil || len(out) != 1 {
		t.Fatalf("目录解析异常: %v / %v", err, out)
	}
}

// TestRemoteModelsDefaultAuth 未配自定义头时应使用密钥池第一把 key 的 Bearer。
func TestRemoteModelsDefaultAuth(t *testing.T) {
	var gotAuth string
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"data":[{"id":"m"}]}`)
	}))
	t.Cleanup(up.Close)

	st := newTestStore(t)
	s := NewServer(st, "test")
	s.store.Update(func(c *Config) {
		c.Password = "test-pass"
		c.Providers = []Provider{{
			ID: "p1", Name: "上游", Kind: "openai-compat", BaseURL: up.URL, Enabled: true,
			Keys: []ProviderKey{{Key: "sk-key1"}},
		}}
	})
	ts := httptest.NewServer(s.Routes())
	t.Cleanup(ts.Close)
	client := ts.Client()
	req, _ := http.NewRequest(http.MethodPost, ts.URL+"/admin/api/login", strings.NewReader(`{"password":"test-pass"}`))
	req.Header.Set("Content-Type", "application/json")
	loginResp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	cookie := loginResp.Cookies()[0]
	loginResp.Body.Close()

	req, _ = http.NewRequest(http.MethodGet, ts.URL+"/admin/api/providers/p1/models/remote", nil)
	req.AddCookie(cookie)
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if gotAuth != "Bearer sk-key1" {
		t.Fatalf("默认应使用 Bearer key，实际 %q", gotAuth)
	}
}
