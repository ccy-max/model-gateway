// 前端纯函数测试（node --test，零外部依赖）
// 运行：node --test gateway/web/pure.test.js
const test = require('node:test');
const assert = require('node:assert');
const P = require('./pure.js');

test('esc 转义 HTML 特殊字符', () => {
  assert.strictEqual(P.esc('<script>alert("x")</script>'),
    '&lt;script&gt;alert(&quot;x&quot;)&lt;/script&gt;');
});

test('esc 处理 null/undefined/数字', () => {
  assert.strictEqual(P.esc(null), '');
  assert.strictEqual(P.esc(undefined), '');
  assert.strictEqual(P.esc(123), '123');
});

test('esc 转义单引号与与号', () => {
  assert.strictEqual(P.esc("a&b'c"), 'a&amp;b&#39;c');
});

test('fmtNum 万单位', () => {
  assert.strictEqual(P.fmtNum(12345), '1.2 万');
});

test('fmtNum 亿单位', () => {
  assert.strictEqual(P.fmtNum(183000000), '1.83 亿');
});

test('fmtNum 小数原样输出', () => {
  assert.strictEqual(P.fmtNum(999), '999');
  assert.strictEqual(P.fmtNum(0), '0');
  assert.strictEqual(P.fmtNum(null), '0');
});

test('fmtNum 负数按绝对值判断单位', () => {
  assert.strictEqual(P.fmtNum(-12345), '-1.2 万');
});

test('tokSpeed 正常计算', () => {
  assert.strictEqual(P.tokSpeed(100, 2000), '50.0');
});

test('tokSpeed 大于 100 取整', () => {
  assert.strictEqual(P.tokSpeed(1000, 1000), '1000');
});

test('tokSpeed 耗时 0 返回 -', () => {
  assert.strictEqual(P.tokSpeed(100, 0), '-');
});

test('decodeSpeed 扣除首字时间', () => {
  // 132 tokens / (26995-0)ms -> 4.9 ; 若首字 5000ms 则 132/(26995-5000)=6.0
  const v = P.decodeSpeed(132, 26995, 0);
  assert.strictEqual(v, '4.9');
  const v2 = P.decodeSpeed(120, 20000, 5000);
  assert.strictEqual(v2, '8.0');
});

test('decodeSpeed 无首字时退化为整体速度', () => {
  assert.strictEqual(P.decodeSpeed(50, 1000, 0), '50.0');
});

test('decodeSpeed 总耗时 0 返回 -', () => {
  assert.strictEqual(P.decodeSpeed(10, 0, 0), '-');
});

test('avgTTFT 正常平均', () => {
  assert.strictEqual(P.avgTTFT(10000, 4), '2500 ms');
});

test('avgTTFT 无样本返回 -', () => {
  assert.strictEqual(P.avgTTFT(0, 0), '-');
  assert.strictEqual(P.avgTTFT(100, 0), '-');
});

test('parseHeaders 正常解析多行', () => {
  const h = P.parseHeaders('X-Api-Key: abc\nAuthorization: Bearer xyz');
  assert.deepStrictEqual(h, { 'X-Api-Key': 'abc', 'Authorization': 'Bearer xyz' });
});

test('parseHeaders 忽略空行与无冒号行', () => {
  const h = P.parseHeaders('\n\nbadline\n  \nX-A: 1\n');
  assert.deepStrictEqual(h, { 'X-A': '1' });
});

test('parseHeaders 拒绝含空白的 Header 名', () => {
  const h = P.parseHeaders('Bad Name: v\nGood: v2');
  assert.deepStrictEqual(h, { 'Good': 'v2' });
});

test('parseHeaders 空输入返回空对象', () => {
  assert.deepStrictEqual(P.parseHeaders(''), {});
  assert.deepStrictEqual(P.parseHeaders(null), {});
});

test('parseHeaders 值为空时忽略', () => {
  assert.deepStrictEqual(P.parseHeaders('X-A:\nX-B: ok'), { 'X-B': 'ok' });
});

test('normalizeKeys 去重与去空', () => {
  const out = P.normalizeKeys([
    { key: 'k1', weight: 2 },
    { key: 'k1', weight: 9 },   // 重复，保留第一个
    { key: '  ' },               // 空 key 丢弃
    { key: ' k2 ' }              // 去空白
  ]);
  assert.strictEqual(out.length, 2);
  assert.strictEqual(out[0].key, 'k1');
  assert.strictEqual(out[0].weight, 2);
  assert.strictEqual(out[1].key, 'k2');
});

test('normalizeKeys 数值兜底与下限', () => {
  const out = P.normalizeKeys([{ key: 'k', weight: 0, priority: 'x', max_inflight: -5, rate_limit: null }]);
  assert.strictEqual(out[0].weight, 1);        // 权重最小 1
  assert.strictEqual(out[0].priority, 0);      // 非法数字 → 0
  assert.strictEqual(out[0].max_inflight, 0);  // 负值 → 0
  assert.strictEqual(out[0].rate_limit, 0);
});

test('normalizeKeys 保留完整字段', () => {
  const out = P.normalizeKeys([{ key: 'k', note: ' 主 ', weight: 5, priority: 1,
    max_inflight: 8, rate_limit: 10, rate_window_sec: 60, disabled: true }]);
  assert.deepStrictEqual(out[0], {
    key: 'k', note: '主', weight: 5, priority: 1,
    max_inflight: 8, rate_limit: 10, rate_window_sec: 60, disabled: true
  });
});

test('fmtDur 秒/分钟/小时', () => {
  assert.strictEqual(P.fmtDur(30), '30 秒');
  assert.strictEqual(P.fmtDur(300), '5 分钟');
  assert.strictEqual(P.fmtDur(7200), '2.0 小时');
});

test('buildLogDiagnostic 有 debug 报文时补 http_status', () => {
  const l = { debug: JSON.stringify({ upstream_response: { status: 429 } }), error: '429 too many',
    model: 'm', status: 1, latency_ms: 100 };
  const d = P.buildLogDiagnostic(l);
  assert.strictEqual(d.http_status, 429);
  assert.strictEqual(d.error, '429 too many');
  assert.strictEqual(d.log.model, 'm');
});

test('buildLogDiagnostic 无报文时从 error 提取状态码', () => {
  const d = P.buildLogDiagnostic({ error: '400 Bad request.', model: 'm', status: 1 });
  assert.strictEqual(d.http_status, 400);
  assert.strictEqual(d.error, '400 Bad request.');
  assert.ok(d.note.includes('未保存报文'));
});

test('buildLogDiagnostic 无状态码时为 null', () => {
  const d = P.buildLogDiagnostic({ error: 'network error', status: 1 });
  assert.strictEqual(d.http_status, null);
});

test('buildLogDiagnostic debug 为坏 JSON 时安全降级', () => {
  const d = P.buildLogDiagnostic({ debug: '{broken', error: '500 boom', status: 1 });
  assert.strictEqual(d.http_status, 500);
});

test('badgeKind 三态判定', () => {
  assert.strictEqual(P.badgeKind({ status: 0 }), 'ok');
  assert.strictEqual(P.badgeKind({ status: 1, error: 'x' }), 'err');
  assert.strictEqual(P.badgeKind({ status: 2 }), 'warn');
  assert.strictEqual(P.badgeKind({ status: 2, error: 'x' }), 'warn'); // 中断优先
});

test('resultCode 优先显示 HTTP 状态码', () => {
  assert.strictEqual(P.resultCode({ http_status: 200, status: 0 }), '200');
  assert.strictEqual(P.resultCode({ http_status: 400, status: 1, error: 'x' }), '400');
  assert.strictEqual(P.resultCode({ http_status: 429, status: 1, error: 'x' }), '429');
  assert.strictEqual(P.resultCode({ http_status: 502, status: 1, error: 'x' }), '502');
});

test('resultCode 无状态码时退回三态文案', () => {
  assert.strictEqual(P.resultCode({ http_status: 0, status: 0 }), '成功');
  assert.strictEqual(P.resultCode({ http_status: 0, status: 1, error: 'boom' }), '失败');
  assert.strictEqual(P.resultCode({ http_status: 0, status: 2 }), '中断');
  assert.strictEqual(P.resultCode({}), '成功');
});

test('resultBadgeClass 按状态码分色', () => {
  assert.strictEqual(P.resultBadgeClass({ http_status: 200 }), 'badge-ok');
  assert.strictEqual(P.resultBadgeClass({ http_status: 204 }), 'badge-ok');
  assert.strictEqual(P.resultBadgeClass({ http_status: 400 }), 'badge-err');
  assert.strictEqual(P.resultBadgeClass({ http_status: 429 }), 'badge-err');
  assert.strictEqual(P.resultBadgeClass({ http_status: 502 }), 'badge-warn');
  assert.strictEqual(P.resultBadgeClass({ http_status: 0, status: 0 }), 'badge-ok');
  assert.strictEqual(P.resultBadgeClass({ http_status: 0, status: 1, error: 'x' }), 'badge-err');
  assert.strictEqual(P.resultBadgeClass({ http_status: 0, status: 2 }), 'badge-warn');
});

test('fmtUSD 微美元转美元显示', () => {
  assert.strictEqual(P.fmtUSD(0), '$0.000000');
  assert.strictEqual(P.fmtUSD(2700000), '$2.700000');
  assert.strictEqual(P.fmtUSD(80, 6), '$0.000080');
  assert.strictEqual(P.fmtUSD(1234567, 2), '$1.23');
  assert.strictEqual(P.fmtUSD(null), '$0.000000');
});

test('priceToMicros / microsToPrice 往返', () => {
  assert.strictEqual(P.priceToMicros('2.5'), 2500000);
  assert.strictEqual(P.priceToMicros('0.0001'), 100);
  assert.strictEqual(P.priceToMicros(''), 0);
  assert.strictEqual(P.priceToMicros('-1'), 0);
  assert.strictEqual(P.priceToMicros('abc'), 0);
  assert.strictEqual(P.microsToPrice(2500000), '2.5');
  assert.strictEqual(P.microsToPrice(0), '');
});

test('quotaProgress 百分比与分级', () => {
  assert.deepStrictEqual(P.quotaProgress(100, 0), { pct: 0, cls: 'quota-none', text: '不限' });
  assert.strictEqual(P.quotaProgress(30, 100).cls, 'quota-ok');
  assert.strictEqual(P.quotaProgress(80, 100).cls, 'quota-warn');
  assert.strictEqual(P.quotaProgress(100, 100).cls, 'quota-full');
  assert.strictEqual(P.quotaProgress(150, 100).pct, 150);
  assert.strictEqual(P.quotaProgress(150, 100).text, '150%');
});
