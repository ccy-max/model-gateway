package gateway

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// TestConfigBackupCreated 连续两次保存后应存在 .bak，且内容为上一版。
func TestConfigBackupCreated(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "data.json")

	st := NewStore(path)
	if err := st.Load(); err != nil {
		t.Fatal(err)
	}
	// 第一次保存：此前无文件，不应产生 .bak（或产生也可接受）
	st.Update(func(c *Config) { c.Password = "v1" })
	if err := st.Flush(); err != nil {
		t.Fatal(err)
	}
	// 第二次保存：此时应备份 v1
	st.Update(func(c *Config) { c.Password = "v2" })
	if err := st.Flush(); err != nil {
		t.Fatal(err)
	}

	bak, err := os.ReadFile(path + ".bak")
	if err != nil {
		t.Fatalf(".bak 应存在: %v", err)
	}
	var bcfg Config
	if err := json.Unmarshal(bak, &bcfg); err != nil {
		t.Fatalf(".bak 应为合法 JSON: %v", err)
	}
	if bcfg.Password != "v1" {
		t.Fatalf(".bak 应为上一版(v1)，实际 %q", bcfg.Password)
	}

	// 主文件应为最新版
	cur, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var ccfg Config
	json.Unmarshal(cur, &ccfg)
	if ccfg.Password != "v2" {
		t.Fatalf("主文件应为 v2，实际 %q", ccfg.Password)
	}

	// 磁盘占用：备份应不大于主文件的合理倍数
	if len(bak) > len(cur)*3+1024 {
		t.Fatalf("备份异常大: bak=%d cur=%d", len(bak), len(cur))
	}
}

// TestConfigLoadFallsBackToBackup 主文件损坏时应回退 .bak 并可用。
func TestConfigLoadFallsBackToBackup(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "data.json")

	st := NewStore(path)
	if err := st.Load(); err != nil {
		t.Fatal(err)
	}
	st.Update(func(c *Config) { c.Password = "good" })
	if err := st.Flush(); err != nil {
		t.Fatal(err)
	}
	st.Update(func(c *Config) { c.Password = "newer" })
	if err := st.Flush(); err != nil {
		t.Fatal(err)
	}

	// 把主文件写坏
	if err := os.WriteFile(path, []byte("{ this is not json"), 0o600); err != nil {
		t.Fatal(err)
	}

	st2 := NewStore(path)
	if err := st2.Load(); err != nil {
		t.Fatalf("应从 .bak 回退成功，实际报错: %v", err)
	}
	var got string
	st2.View(func(c *Config) { got = c.Password })
	if got != "good" {
		t.Fatalf("应从 .bak 读到 good，实际 %q", got)
	}
}

// TestConfigLoadNoBackupStillErrors 无备份且主文件损坏时应报错（不静默吞掉）。
func TestConfigLoadNoBackupStillErrors(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "data.json")
	if err := os.WriteFile(path, []byte("{ broken"), 0o600); err != nil {
		t.Fatal(err)
	}
	st := NewStore(path)
	if err := st.Load(); err == nil {
		t.Fatal("主文件损坏且无备份时应返回错误")
	}
}
