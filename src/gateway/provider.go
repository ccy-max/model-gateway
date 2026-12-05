package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// upstream OpenAI-compatible 上游客户端。
// 现有 Qoder 服务(:2323)本身就是兼容端点，因此它也走本客户端。
// 密钥不固定在客户端上：每次调用按供应商密钥池轮询选出后传入。
type upstream struct {
	id            string
	name          string
	baseURL       string
	tr            *http.Transport
	http          *http.Client
	modelsHeaders map[string]string // 拉取 /models 时的自定义请求头
}

// newProxyTransport 克隆 DefaultTransport；proxy 非空且合法时挂 Proxy 函数，
// 非法地址（无法解析或无 host）记日志并降级直连。
func newProxyTransport(proxy string) *http.Transport {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	px := strings.TrimSpace(proxy)
	if px != "" {
		pu, err := url.Parse(px)
		if err == nil && pu.Scheme != "" && pu.Host != "" {
			tr.Proxy = http.ProxyURL(pu)
		} else {
			logWarn("[upstream] 代理地址无效，降级直连", "proxy", px)
		}
	}
	return tr
}

// newUpstream 规范化 BaseURL（自动补 /v1）并构建客户端；按 p.Proxy 决定经代理或直连。
func newUpstream(p Provider, chatTimeout, modelsTimeout time.Duration) *upstream {
	base := strings.TrimRight(strings.TrimSpace(p.BaseURL), "/")
	if base != "" && !strings.HasSuffix(base, "/v1") {
		base += "/v1"
	}
	tr := newProxyTransport(p.Proxy)
	return &upstream{
		id:            p.ID,
		name:          p.Name,
		baseURL:       base,
		tr:            tr,
		modelsHeaders: p.ModelsHeaders,
		http: &http.Client{
			Timeout:  chatTimeout,
			Transport: tr,
		},
	}
}

// Chat 调用上游 chat/completions。body 为客户端原始请求体（map 形式），
// 仅覆写 model 与 stream，其余参数（temperature/tools/reasoning_effort 等）原样透传。
// 流式时默认注入 stream_options.include_usage 以便统计 token。
// key 由调用方按密钥池轮询选出。
// 可变参数 capture 传入非 nil 的 *[]byte 时，会把实际发往上游的请求体原样带回（调试用）。
func (u *upstream) Chat(ctx context.Context, model string, body map[string]any, stream bool, key string, capture ...*[]byte) (*http.Response, error) {
	payload := make(map[string]any, len(body)+2)
	for k, v := range body {
		payload[k] = v
	}
	payload["model"] = model
	payload["stream"] = stream
	if stream {
		if _, ok := payload["stream_options"]; !ok {
			payload["stream_options"] = map[string]any{"include_usage": true}
		}
	}
	b, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	if len(capture) > 0 && capture[0] != nil {
		*capture[0] = b
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u.baseURL+"/chat/completions", bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	return u.http.Do(req)
}

// remoteModel 上游目录条目。
type remoteModel struct {
	ID   string `json:"id"`
	Caps []string
}

// Models 拉取上游模型目录 GET /models（用指定 key）。
func (u *upstream) Models(ctx context.Context, key string) ([]remoteModel, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.baseURL+"/models", nil)
	if err != nil {
		return nil, err
	}
	if key != "" {
		req.Header.Set("Authorization", "Bearer "+key)
	}
	// 自定义请求头（用于某些上游 /models 需额外鉴权；可覆盖上面的 Authorization）
	for k, v := range u.modelsHeaders {
		if h := strings.TrimSpace(k); h != "" {
			req.Header.Set(h, v)
		}
	}
	client := &http.Client{Timeout: modelsClientTimeout, Transport: u.tr}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, modelsRespLimit))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("上游返回 %d: %s", resp.StatusCode, truncate(string(body), 200))
	}
	var parsed struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
		Models []struct {
			ID string `json:"id"`
		} `json:"models"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, fmt.Errorf("目录解析失败: %w", err)
	}
	seen := map[string]bool{}
	out := make([]remoteModel, 0, len(parsed.Data)+len(parsed.Models))
	for _, m := range parsed.Data {
		if m.ID != "" && !seen[m.ID] {
			seen[m.ID] = true
			out = append(out, remoteModel{ID: m.ID, Caps: guessCaps(m.ID)})
		}
	}
	for _, m := range parsed.Models {
		if m.ID != "" && !seen[m.ID] {
			seen[m.ID] = true
			out = append(out, remoteModel{ID: m.ID, Caps: guessCaps(m.ID)})
		}
	}
	return out, nil
}

// guessCaps 按模型名启发式推断能力（仅供面板参考，最终以人工勾选为准）。
// 非对话模型（embed/tts/图像/审核等）标注 "other"，面板默认不勾选。
func guessCaps(name string) []string {
	n := strings.ToLower(name)
	caps := []string{"chat", "tools"}
	switch {
	case containsAny(n, "embed", "embedding", "whisper", "tts", "dall-e", "dalle",
		"moderation", "rerank", "ocr", "asr", "speech", "image-gen", "stable-diffusion", "sdxl"):
		return []string{"other"}
	}
	if containsAny(n, "o1", "o3", "o4", "reasoning", "thinking", "-r1", "qwq") {
		caps = append(caps, "reasoning")
	}
	if containsAny(n, "4o", "vision", "-vl", "omni", "multimodal", "gemini", "claude") {
		caps = append(caps, "vision")
	}
	return caps
}

func containsAny(s string, subs ...string) bool {
	for _, sub := range subs {
		if strings.Contains(s, sub) {
			return true
		}
	}
	return false
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

// upstreamError 从上游响应体提取可读错误信息。
func upstreamError(status int, body []byte) string {
	var parsed struct {
		Error struct {
			Message string `json:"message"`
			Type    string `json:"type"`
		} `json:"error"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(body, &parsed); err == nil {
		if parsed.Error.Message != "" {
			return parsed.Error.Message
		}
		if parsed.Message != "" {
			return parsed.Message
		}
	}
	return truncate(string(body), 300)
}
