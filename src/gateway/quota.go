package gateway

import (
	"fmt"
	"math"
	"net/http"
	"sync"
	"time"
)

// QuotaManager 客户端 API 密钥的配额与限流运行态（v0.17）。
//
// 口径：
//   - token 配额 = 输入 tokens + 输出 tokens（业务请求口径，仅统计 final=1 的日志）
//   - 费用配额 = cost_micros（微美元）
//   - 日/月边界按进程本地时区（容器已设 TZ=Asia/Shanghai）
//   - 用量首次使用或跨日/跨月时从 SQLite request_logs（final=1）回填，
//     因此重启不丢；请求完成时累加到内存
//   - 速率限制为每密钥独立的滑动窗口
type QuotaManager struct {
	mu    sync.Mutex
	db    *DB
	usage map[string]*keyUsageState
	hits  map[string][]time.Time
}

type keyUsageState struct {
	day, month         string
	dayTok, monthTok   int64
	dayCost, monthCost int64
}

// quotaDenial 配额/限流校验未通过时的拒绝信息。
type quotaDenial struct {
	Status     int    // HTTP 状态码：401（过期）/ 429（超配额或限流）
	Code       string // 错误类型：key_expired / daily_token_limit / ...
	Message    string
	RetryAfter int // 建议重试等待秒数（0=不设置该响应头）
}

// NewQuotaManager 创建配额管理器。
func NewQuotaManager(db *DB) *QuotaManager {
	return &QuotaManager{
		db:    db,
		usage: map[string]*keyUsageState{},
		hits:  map[string][]time.Time{},
	}
}

func startOfDay(now time.Time) time.Time {
	y, m, d := now.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, now.Location())
}

func nextDayStart(now time.Time) time.Time {
	y, m, d := now.Date()
	return time.Date(y, m, d+1, 0, 0, 0, 0, now.Location())
}

func startOfMonth(now time.Time) time.Time {
	y, m, _ := now.Date()
	return time.Date(y, m, 1, 0, 0, 0, 0, now.Location())
}

func nextMonthStart(now time.Time) time.Time {
	y, m, _ := now.Date()
	return time.Date(y, m+1, 1, 0, 0, 0, 0, now.Location())
}

// loadUsage 从 request_logs 聚合某密钥当月/当日用量（final=1 业务请求口径）。
func (q *QuotaManager) loadUsage(mask, day, month string, now time.Time) *keyUsageState {
	st := &keyUsageState{day: day, month: month}
	if q.db == nil || mask == "" {
		return st
	}
	dayStart := startOfDay(now).Unix()
	monthStart := startOfMonth(now).Unix()
	row := q.db.db.QueryRow(`SELECT
  COALESCE(SUM(CASE WHEN ts>=? THEN prompt_tokens+completion_tokens ELSE 0 END),0),
  COALESCE(SUM(prompt_tokens+completion_tokens),0),
  COALESCE(SUM(CASE WHEN ts>=? THEN cost_micros ELSE 0 END),0),
  COALESCE(SUM(cost_micros),0)
FROM request_logs WHERE final=1 AND client_key=? AND ts>=?`,
		dayStart, dayStart, mask, monthStart)
	_ = row.Scan(&st.dayTok, &st.monthTok, &st.dayCost, &st.monthCost)
	return st
}

func retryAfterSeconds(until, now time.Time) int {
	d := int(math.Ceil(until.Sub(now).Seconds()))
	if d < 1 {
		return 1
	}
	return d
}

// Check 校验密钥是否过期、是否超出日/月配额与速率限制。
// 通过返回 nil（不修改用量）；限速时间戳由 RecordRequest 记录。
func (q *QuotaManager) Check(k APIKey, now time.Time) *quotaDenial {
	if k.ExpiresAt > 0 && now.Unix() >= k.ExpiresAt {
		return &quotaDenial{Status: http.StatusUnauthorized, Code: "key_expired", Message: "该 API Key 已过期，请更换密钥"}
	}
	// 无任何配额/限流配置的密钥：不需要查库或占用内存
	hasQuota := k.DailyTokenLimit > 0 || k.MonthlyTokenLimit > 0 ||
		k.DailyCostMicros > 0 || k.MonthlyCostMicros > 0 ||
		(k.RateLimit > 0 && k.RateWindowSec > 0)
	if !hasQuota {
		return nil
	}

	day, month := now.Format("2006-01-02"), now.Format("2006-01")
	mask := MaskKey(k.Key) // 日志/用量统一按掩码标识密钥
	q.mu.Lock()
	st := q.usage[mask]
	if st == nil || st.day != day || st.month != month {
		st = q.loadUsage(mask, day, month, now)
		q.usage[mask] = st
	}
	dayTok, monthTok := st.dayTok, st.monthTok
	dayCost, monthCost := st.dayCost, st.monthCost
	// 速率限制：滑动窗口清理 + 判定
	if k.RateLimit > 0 && k.RateWindowSec > 0 {
		cutoff := now.Add(-time.Duration(k.RateWindowSec) * time.Second)
		hits := q.hits[mask]
		kept := hits[:0]
		for _, t := range hits {
			if t.After(cutoff) {
				kept = append(kept, t)
			}
		}
		q.hits[mask] = kept
		if len(kept) >= k.RateLimit {
			oldest := kept[0]
			wait := retryAfterSeconds(oldest.Add(time.Duration(k.RateWindowSec)*time.Second), now)
			q.mu.Unlock()
			return &quotaDenial{
				Status: http.StatusTooManyRequests, Code: "rate_limited", RetryAfter: wait,
				Message: fmt.Sprintf("请求过于频繁：限制 %d 次/%d 秒，请 %d 秒后重试", k.RateLimit, k.RateWindowSec, wait),
			}
		}
	}
	q.mu.Unlock()

	if k.DailyTokenLimit > 0 && dayTok >= k.DailyTokenLimit {
		until := nextDayStart(now)
		wait := retryAfterSeconds(until, now)
		return &quotaDenial{
			Status: http.StatusTooManyRequests, Code: "daily_token_limit", RetryAfter: wait,
			Message: fmt.Sprintf("今日 token 配额已用完（%d/%d），%s 重置（约 %d 秒后）",
				dayTok, k.DailyTokenLimit, until.Format("2006-01-02 15:04:05"), wait),
		}
	}
	if k.MonthlyTokenLimit > 0 && monthTok >= k.MonthlyTokenLimit {
		until := nextMonthStart(now)
		wait := retryAfterSeconds(until, now)
		return &quotaDenial{
			Status: http.StatusTooManyRequests, Code: "monthly_token_limit", RetryAfter: wait,
			Message: fmt.Sprintf("本月 token 配额已用完（%d/%d），%s 重置（约 %d 秒后）",
				monthTok, k.MonthlyTokenLimit, until.Format("2006-01-02 15:04:05"), wait),
		}
	}
	if k.DailyCostMicros > 0 && dayCost >= k.DailyCostMicros {
		until := nextDayStart(now)
		wait := retryAfterSeconds(until, now)
		return &quotaDenial{
			Status: http.StatusTooManyRequests, Code: "daily_cost_limit", RetryAfter: wait,
			Message: fmt.Sprintf("今日费用配额已用完（$%.6f/$%.6f），%s 重置（约 %d 秒后）",
				float64(dayCost)/1e6, float64(k.DailyCostMicros)/1e6, until.Format("2006-01-02 15:04:05"), wait),
		}
	}
	if k.MonthlyCostMicros > 0 && monthCost >= k.MonthlyCostMicros {
		until := nextMonthStart(now)
		wait := retryAfterSeconds(until, now)
		return &quotaDenial{
			Status: http.StatusTooManyRequests, Code: "monthly_cost_limit", RetryAfter: wait,
			Message: fmt.Sprintf("本月费用配额已用完（$%.6f/$%.6f），%s 重置（约 %d 秒后）",
				float64(monthCost)/1e6, float64(k.MonthlyCostMicros)/1e6, until.Format("2006-01-02 15:04:05"), wait),
		}
	}
	return nil
}

// RecordRequest 记录一次已放行的请求时间戳（速率限制用）。
func (q *QuotaManager) RecordRequest(k APIKey, now time.Time) {
	if k.RateLimit <= 0 || k.RateWindowSec <= 0 {
		return
	}
	q.mu.Lock()
	q.hits[MaskKey(k.Key)] = append(q.hits[MaskKey(k.Key)], now)
	q.mu.Unlock()
}

// AddUsage 业务请求完成时累加用量（仅 final=1 的成功/收尾请求调用）。
// key 为客户端密钥掩码（与日志 client_key 一致）。
func (q *QuotaManager) AddUsage(key string, prompt, compl, cost int64, now time.Time) {
	if key == "" {
		return
	}
	day, month := now.Format("2006-01-02"), now.Format("2006-01")
	q.mu.Lock()
	defer q.mu.Unlock()
	st := q.usage[key]
	if st == nil || st.day != day || st.month != month {
		st = q.loadUsage(key, day, month, now)
		q.usage[key] = st
	}
	if prompt < 0 {
		prompt = 0
	}
	if compl < 0 {
		compl = 0
	}
	if cost < 0 {
		cost = 0
	}
	st.dayTok += prompt + compl
	st.monthTok += prompt + compl
	st.dayCost += cost
	st.monthCost += cost
}
