package gateway

import (
	"testing"
	"time"
)

// TestPruneStickyExpired 插入 100 条 2 小时前的 sticky，Prune 后应全部清空。
func TestPruneStickyExpired(t *testing.T) {
	r := NewRouter()
	now := time.Now()
	r.nowFunc = func() time.Time { return now }

	r.mu.Lock()
	for i := 0; i < 100; i++ {
		r.sticky[string(rune('a'+i%26))+string(rune('0'+i%10))+string(rune(i))] = &stickyEntry{
			key: "k", used: 1, seen: now.Add(-2 * time.Hour),
		}
	}
	r.mu.Unlock()
	if got := r.StickyCount(); got == 0 {
		t.Fatal("准备数据失败")
	}

	n := r.PruneOlderThan(time.Hour)
	if n < 100 {
		t.Fatalf("应清理 ≥100 条，实际 %d", n)
	}
	if got := r.StickyCount(); got != 0 {
		t.Fatalf("过期 sticky 应全部清空，剩余 %d", got)
	}
}

// TestPruneKeepsFresh 未过期条目不应被误删。
func TestPruneKeepsFresh(t *testing.T) {
	r := NewRouter()
	now := time.Now()
	r.nowFunc = func() time.Time { return now }

	r.mu.Lock()
	r.sticky["fresh"] = &stickyEntry{key: "m", used: 1, seen: now.Add(-10 * time.Minute)}
	r.sticky["old"] = &stickyEntry{key: "m", used: 1, seen: now.Add(-2 * time.Hour)}
	r.mu.Unlock()

	r.PruneOlderThan(time.Hour)
	if got := r.StickyCount(); got != 1 {
		t.Fatalf("只应保留 1 条未过期，实际 %d", got)
	}
	r.mu.Lock()
	_, ok := r.sticky["fresh"]
	r.mu.Unlock()
	if !ok {
		t.Fatal("未过期条目被误删")
	}
}

// TestPruneKeepsInflight 有并发在途的成员状态不得被清理。
func TestPruneKeepsInflight(t *testing.T) {
	r := NewRouter()
	now := time.Now()
	r.nowFunc = func() time.Time { return now }

	r.mu.Lock()
	st := r.state("busy")
	st.inflight = 3
	st.cooldownUntil = now.Add(-time.Minute)
	r.mu.Unlock()

	r.PruneOlderThan(time.Hour)
	r.mu.Lock()
	_, ok := r.states["busy"]
	r.mu.Unlock()
	if !ok {
		t.Fatal("有在途请求的成员状态不应被清理")
	}
}

// TestStickyMaxLimit sticky 超过上限时触发收缩。
func TestStickyMaxLimit(t *testing.T) {
	r := NewRouter()
	now := time.Now()
	r.nowFunc = func() time.Time { return now }
	r.SetStickyMax(10)

	// 插入 12 条都是过期的，触发上限收缩时会被清掉
	for i := 0; i < 12; i++ {
		r.RecordSticky(string(rune('A'+i)), "member")
	}
	// 把它们的 seen 改成过期，再插一条触发检查
	r.mu.Lock()
	for _, e := range r.sticky {
		e.seen = now.Add(-2 * time.Hour)
	}
	r.mu.Unlock()
	r.RecordSticky("trigger", "member")

	if got := r.StickyCount(); got > 11 {
		t.Fatalf("超上限后应被收缩到 ≤11，实际 %d", got)
	}
}

// TestStickyMaxFromSettings 设置项应能应用并归一化。
func TestStickyMaxFromSettings(t *testing.T) {
	c := &Config{}
	c.Normalize()
	if c.Settings.StickyMaxEntries != defaultStickyMax {
		t.Fatalf("默认应为 %d，实际 %d", defaultStickyMax, c.Settings.StickyMaxEntries)
	}
	if c.Settings.HealthWindowMinutes != 60 {
		t.Fatalf("健康窗口默认应为 60，实际 %d", c.Settings.HealthWindowMinutes)
	}
	c2 := &Config{Settings: Settings{StickyMaxEntries: 500, HealthWindowMinutes: 30}}
	c2.Normalize()
	if c2.Settings.StickyMaxEntries != 500 || c2.Settings.HealthWindowMinutes != 30 {
		t.Fatalf("自定义值应保留，实际 %d / %d", c2.Settings.StickyMaxEntries, c2.Settings.HealthWindowMinutes)
	}
}
