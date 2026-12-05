package gateway

import (
	"bytes"
	"compress/gzip"
	"crypto/sha1"
	"encoding/hex"
	"net/http"
	"strconv"
	"strings"
	"sync"
	_ "embed"
)

//go:embed web/index.html
var indexHTML []byte

//go:embed web/app.css
var appCSS []byte

//go:embed web/app.js
var appJS []byte

//go:embed web/pure.js
var pureJS []byte

// asset 一个内嵌静态资源及其预压缩结果。
type asset struct {
	raw   []byte
	gz    []byte
	etag  string
	ctype string
}

var (
	panelOnce sync.Once
	panelHTML asset
	panelCSS  asset
	panelJS   asset
	panelPure asset
)

// makeAsset 计算 ETag 并做 gzip 预压缩（一次性）。
func makeAsset(raw []byte, ctype string) asset {
	sum := sha1.Sum(raw)
	a := asset{raw: raw, ctype: ctype, etag: `"` + hex.EncodeToString(sum[:8]) + `"`}
	var buf bytes.Buffer
	gz, err := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	if err == nil {
		if _, err := gz.Write(raw); err == nil {
			if err := gz.Close(); err == nil {
				a.gz = buf.Bytes()
			}
		}
	}
	return a
}

// initPanelAssets 预压缩面板资源（一次性，之后只读）。
func initPanelAssets() {
	panelOnce.Do(func() {
		panelHTML = makeAsset(indexHTML, "text/html; charset=utf-8")
		panelCSS = makeAsset(appCSS, "text/css; charset=utf-8")
		panelJS = makeAsset(appJS, "application/javascript; charset=utf-8")
		panelPure = makeAsset(pureJS, "application/javascript; charset=utf-8")
	})
}

// serveAsset 带 gzip 与 ETag/304 的资源输出。
func serveAsset(w http.ResponseWriter, r *http.Request, a asset) {
	w.Header().Set("Content-Type", a.ctype)
	w.Header().Set("Cache-Control", "no-cache") // 可缓存但每次需校验：ETag 不变即 304
	w.Header().Set("ETag", a.etag)
	w.Header().Add("Vary", "Accept-Encoding")
	if match := r.Header.Get("If-None-Match"); match != "" && strings.Contains(match, a.etag) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	body := a.raw
	if len(a.gz) > 0 && acceptsGzip(r.Header.Get("Accept-Encoding")) {
		w.Header().Set("Content-Encoding", "gzip")
		w.Header().Set("Content-Length", strconv.Itoa(len(a.gz)))
		body = a.gz
	} else {
		w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	}
	_, _ = w.Write(body)
}

// panelHandler 内嵌中文管理面板（单页应用，无外部依赖）。
// index.html 只含结构；样式与脚本分别由 /admin/app.css、/admin/app.js 提供，
// 三者都走 gzip + ETag/304。
func (s *Server) panelHandler(w http.ResponseWriter, r *http.Request) {
	initPanelAssets()
	serveAsset(w, r, panelHTML)
}

// panelCSSHandler 提供面板样式。
func (s *Server) panelCSSHandler(w http.ResponseWriter, r *http.Request) {
	initPanelAssets()
	serveAsset(w, r, panelCSS)
}

// panelJSHandler 提供面板脚本。
func (s *Server) panelJSHandler(w http.ResponseWriter, r *http.Request) {
	initPanelAssets()
	serveAsset(w, r, panelJS)
}

// panelPureJSHandler 提供纯函数模块（浏览器与 Node 测试共用）。
func (s *Server) panelPureJSHandler(w http.ResponseWriter, r *http.Request) {
	initPanelAssets()
	serveAsset(w, r, panelPure)
}

// acceptsGzip 简易 Accept-Encoding 判定。
func acceptsGzip(ae string) bool {
	for _, part := range strings.Split(ae, ",") {
		p := strings.TrimSpace(part)
		if p == "" {
			continue
		}
		if strings.HasPrefix(p, "gzip") {
			return !strings.Contains(p, "q=0")
		}
	}
	return false
}
