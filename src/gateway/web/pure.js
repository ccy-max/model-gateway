/* 纯函数模块：不依赖 DOM，浏览器与 node --test 共用。
   浏览器里先于 app.js 加载并挂到 window.PURE；node 下 module.exports 导出同一批函数。 */
(function (root) {
  'use strict';

  // HTML 转义（XSS 防护 + 属性值安全）
  function esc(s) {
    return String(s == null ? '' : s).replace(/[&<>"']/g, c => ({
      '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;'
    })[c]);
  }

  // 大数中文单位（万/亿）
  function fmtNum(n) {
    n = Number(n) || 0;
    const abs = Math.abs(n);
    if (abs >= 1e8) return (n / 1e8).toFixed(2) + ' 亿';
    if (abs >= 1e4) return (n / 1e4).toFixed(1) + ' 万';
    return String(n);
  }

  // 生成速度：输出 tokens ÷ 耗时（秒）
  function tokSpeed(completionTokens, ms) {
    ms = Number(ms) || 0;
    if (ms <= 0) return '-';
    const v = (Number(completionTokens) || 0) * 1000 / ms;
    if (!isFinite(v)) return '-';
    return v >= 100 ? String(Math.round(v)) : v.toFixed(1);
  }

  // 纯解码速度：输出 ÷ (总耗时 − 首字)；无首字时退化为整体速度
  function decodeSpeed(completionTokens, latencySum, ttftSum) {
    const lat = Number(latencySum) || 0, tt = Number(ttftSum) || 0;
    if (lat <= 0) return '-';
    const span = (tt > 0 && lat - tt > 0) ? lat - tt : lat;
    return tokSpeed(completionTokens, span);
  }

  // 平均首字时间（仅统计有首字记录的流式请求）
  function avgTTFT(ttftSum, ttftN) {
    const tt = Number(ttftSum) || 0, n = Number(ttftN) || 0;
    if (tt <= 0 || n <= 0) return '-';
    return Math.round(tt / n) + ' ms';
  }

  // 解析「Header: 值」文本为请求头对象；忽略空行/无冒号行/含空白的 Header 名
  function parseHeaders(txt) {
    const out = {};
    for (const line of (txt || '').split('\n')) {
      const i = line.indexOf(':');
      if (i < 1) continue;
      const k = line.slice(0, i).trim(), v = line.slice(i + 1).trim();
      if (k && v && !/\s/.test(k)) out[k] = v;
    }
    return out;
  }

  // 归一化密钥明细：去空行、按 key 去重、数值兜底
  function normalizeKeys(list) {
    const out = [], seen = new Set();
    for (const k of (list || [])) {
      const key = String((k && k.key) || '').trim();
      if (!key || seen.has(key)) continue;
      seen.add(key);
      out.push({
        key,
        note: String((k.note || '')).trim(),
        weight: Math.max(1, Number(k.weight) || 1),
        priority: Number(k.priority) || 0,
        max_inflight: Math.max(0, Number(k.max_inflight) || 0),
        rate_limit: Math.max(0, Number(k.rate_limit) || 0),
        rate_window_sec: Math.max(0, Number(k.rate_window_sec) || 0),
        disabled: !!k.disabled
      });
    }
    return out;
  }

  // 时长格式化
  function fmtDur(sec) {
    sec = Number(sec) || 0;
    if (sec < 60) return sec + ' 秒';
    if (sec < 3600) return Math.round(sec / 60) + ' 分钟';
    return (sec / 3600).toFixed(1) + ' 小时';
  }

  // 组装失败诊断 JSON：有 debug 报文用报文，无报文用 error/http_status 兜底
  function buildLogDiagnostic(l, parse) {
    l = l || {};
    let d = null;
    try {
      d = (parse || JSON.parse)(l.debug);
    } catch (e) { d = null; }
    const log = {
      time: l.time, model: l.model, provider: l.provider, upstream_model: l.upstream_model,
      status: l.status, latency_ms: l.latency_ms, ttft_ms: l.ttft_ms, req_id: l.req_id || ''
    };
    if (d && typeof d === 'object') {
      if (d.http_status == null && l.error) {
        const m = String(l.error).match(/^(\d{3})\s/);
        if (m) d.http_status = Number(m[1]);
      }
      if (d.error == null && l.error) d.error = l.error;
      d.log = log;
      return d;
    }
    const m = String(l.error || '').match(/^(\d{3})\s/);
    return {
      http_status: m ? Number(m[1]) : null,
      error: l.error || '',
      log,
      note: '该记录未保存报文（可在设置页开启调试模式以记录完整请求/响应）'
    };
  }

  // 结果徽章的类型判定：ok / err / warn
  function badgeKind(l) {
    l = l || {};
    if (l.status === 2) return 'warn';
    if (l.error) return 'err';
    return 'ok';
  }

  // 结果码：优先 http_status（200/400/429…），无则按三态返回文案
  function resultCode(l) {
    l = l || {};
    const c = Number(l.http_status) || 0;
    if (c > 0) return String(c);
    if (l.status === 2) return '中断';
    if (l.error) return '失败';
    return '成功';
  }

  // 结果码对应的徽章样式：2xx 绿、4xx 红、5xx 橙、其他按三态
  function resultBadgeClass(l) {
    l = l || {};
    const c = Number(l.http_status) || 0;
    if (c > 0) return c < 300 ? 'badge-ok' : (c < 500 ? 'badge-err' : 'badge-warn');
    return 'badge-' + (badgeKind(l) === 'ok' ? 'ok' : badgeKind(l) === 'err' ? 'err' : 'warn');
  }

  // 微美元整数 → 美元显示（$x.xxxxxx，最多 6 位小数；0 显示 $0.000000）
  function fmtUSD(micros, digits) {
    const d = digits == null ? 6 : digits;
    const v = (Number(micros) || 0) / 1e6;
    return '$' + v.toFixed(d);
  }

  // 面板「美元 / 百万 tokens」输入（最多 4 位小数）→ 微美元整数
  function priceToMicros(s) {
    const n = Number(String(s == null ? '' : s).trim());
    if (!isFinite(n) || n <= 0) return 0;
    return Math.round(n * 1e6);
  }

  // 微美元整数 → 面板价格输入框值（最多 4 位小数；0 显示空）
  function microsToPrice(v) {
    const n = (Number(v) || 0) / 1e6;
    return n > 0 ? String(Math.round(n * 1e4) / 1e4) : '';
  }

  // 配额进度百分比与样式等级（0 / 0 → 不限）
  function quotaProgress(used, limit) {
    const u = Number(used) || 0, l = Number(limit) || 0;
    if (l <= 0) return { pct: 0, cls: 'quota-none', text: '不限' };
    const pct = Math.round(u * 100 / l);
    const cls = pct >= 100 ? 'quota-full' : (pct >= 80 ? 'quota-warn' : 'quota-ok');
    return { pct, cls, text: pct + '%' };
  }

  const api = {
    esc, fmtNum, tokSpeed, decodeSpeed, avgTTFT,
    parseHeaders, normalizeKeys, fmtDur, buildLogDiagnostic, badgeKind,
    resultCode, resultBadgeClass, fmtUSD, priceToMicros, microsToPrice, quotaProgress
  };

  if (typeof module !== 'undefined' && module.exports) {
    module.exports = api;           // node --test
  }
  if (root) {
    root.PURE = api;                // 浏览器
  }
})(typeof window !== 'undefined' ? window : null);
