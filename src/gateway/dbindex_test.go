package gateway

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// TestLogIndexesCreated 迁移后关键索引应存在，且重复迁移不报错。
func TestLogIndexesCreated(t *testing.T) {
	d, err := OpenDB(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer d.db.Close()

	want := []string{"idx_logs_ts", "idx_logs_model_ts", "idx_logs_provider_ts", "idx_logs_status_ts", "idx_logs_reqid", "idx_logs_upkey_ts"}
	rows, err := d.db.Query(`SELECT name FROM sqlite_master WHERE type='index' AND tbl_name='request_logs'`)
	if err != nil {
		t.Fatal(err)
	}
	have := map[string]bool{}
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err == nil {
			have[n] = true
		}
	}
	rows.Close()
	for _, w := range want {
		if !have[w] {
			t.Fatalf("缺少索引 %s（已有 %v）", w, have)
		}
	}

	// 重复迁移应幂等
	if err := d.migrate(); err != nil {
		t.Fatalf("重复迁移应幂等，实际报错: %v", err)
	}
}

// TestLogIndexUsedByModelFilter 按 model 查询应走 idx_logs_model_ts 索引。
func TestLogIndexUsedByModelFilter(t *testing.T) {
	dir := t.TempDir()
	d, err := OpenDB(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer d.db.Close()

	// 插入 5000 条混合数据，让优化器有选择索引的依据
	tx, err := d.db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	stmt, err := tx.Prepare(`INSERT INTO request_logs (ts,model,provider_id,status,error) VALUES (?,?,?,?,?)`)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 5000; i++ {
		model := "common-model"
		if i%50 == 0 {
			model = "rare-model"
		}
		status := 0
		if i%7 == 0 {
			status = 1
		}
		if _, err := stmt.Exec(1700000000+i, model, fmt.Sprintf("p%d", i%3), status, ""); err != nil {
			t.Fatal(err)
		}
	}
	stmt.Close()
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}

	// ANALYZE 让优化器掌握分布
	if _, err := d.db.Exec("ANALYZE"); err != nil {
		t.Fatal(err)
	}

	rows, err := d.db.Query(`EXPLAIN QUERY PLAN SELECT ts FROM request_logs WHERE model = ? AND ts >= ?`, "rare-model", 1700000000)
	if err != nil {
		t.Fatal(err)
	}
	var plan strings.Builder
	for rows.Next() {
		var id, parent, notused int
		var detail string
		if err := rows.Scan(&id, &parent, &notused, &detail); err == nil {
			plan.WriteString(detail + "\n")
		}
	}
	rows.Close()
	t.Logf("查询计划:\n%s", plan.String())
	if !strings.Contains(plan.String(), "idx_logs_model_ts") {
		t.Fatalf("按 model 过滤应使用 idx_logs_model_ts，实际计划:\n%s", plan.String())
	}
}

// TestOpenDBExistingFileMigration 既有库（无新索引）升级后应补上索引。
func TestOpenDBExistingFileMigration(t *testing.T) {
	dir := t.TempDir()
	d1, err := OpenDB(dir)
	if err != nil {
		t.Fatal(err)
	}
	// 模拟老库：删掉新索引
	for _, idx := range []string{"idx_logs_model_ts", "idx_logs_provider_ts", "idx_logs_status_ts", "idx_logs_reqid", "idx_logs_upkey_ts"} {
		if _, err := d1.db.Exec("DROP INDEX IF EXISTS " + idx); err != nil {
			t.Fatal(err)
		}
	}
	d1.db.Close()

	// 重新打开（走同一文件），应补回索引
	d2, err := OpenDB(dir)
	if err != nil {
		t.Fatalf("升级既有库失败: %v", err)
	}
	defer d2.db.Close()
	var n int
	if err := d2.db.QueryRow(`SELECT count(*) FROM sqlite_master WHERE type='index' AND name='idx_logs_model_ts'`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatal("升级既有库后未补上 idx_logs_model_ts")
	}
	_ = filepath.Base(dir)
}
