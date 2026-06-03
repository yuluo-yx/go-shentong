//go:build e2e
// +build e2e

package shentong_test

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	shentong "github.com/Mystery00/go-shentong"
)

var initDriverOnce sync.Once

func openE2EDatabase(t *testing.T) *sql.DB {
	t.Helper()

	dsn := os.Getenv("SHENTONG_E2E_DSN")
	if dsn == "" {
		t.Skip("设置 SHENTONG_E2E_DSN 后才运行神通数据库 E2E 测试")
	}

	initDriverOnce.Do(shentong.Init)

	db, err := sql.Open("aci", dsn)
	if err != nil {
		t.Fatalf("打开神通数据库连接失败: %v", err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("关闭数据库连接失败: %v", err)
		}
	})

	db.SetMaxOpenConns(2)
	db.SetMaxIdleConns(1)
	db.SetConnMaxLifetime(time.Minute)
	return db
}

func waitForDatabase(t *testing.T, db *sql.DB) {
	t.Helper()

	deadline := time.Now().Add(5 * time.Minute)
	var lastErr error
	for time.Now().Before(deadline) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		lastErr = db.PingContext(ctx)
		cancel()
		if lastErr == nil {
			return
		}
		t.Logf("等待神通数据库就绪: %v", lastErr)
		time.Sleep(5 * time.Second)
	}

	t.Fatalf("等待神通数据库 5 分钟后仍未就绪: %v", lastErr)
}

func TestShenTongE2E(t *testing.T) {
	db := openE2EDatabase(t)
	waitForDatabase(t, db)

	t.Run("Ping", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := db.PingContext(ctx); err != nil {
			t.Fatalf("Ping 神通数据库失败: %v", err)
		}
	})

	tableName := e2eTableName()
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		_, _ = db.ExecContext(ctx, "DROP TABLE "+tableName)
	})

	t.Run("DDL DML Query", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()

		if _, err := db.ExecContext(ctx, "CREATE TABLE "+tableName+" (id INT PRIMARY KEY, name VARCHAR(64))"); err != nil {
			t.Fatalf("创建 E2E 测试表失败: %v", err)
		}

		result, err := db.ExecContext(ctx, "INSERT INTO "+tableName+" (id, name) VALUES (?, ?)", 1, "go-shentong")
		if err != nil {
			t.Fatalf("插入 E2E 测试数据失败: %v", err)
		}
		if affected, err := result.RowsAffected(); err != nil {
			t.Fatalf("读取 RowsAffected 失败: %v", err)
		} else if affected != 1 {
			t.Fatalf("RowsAffected = %d, want 1", affected)
		}

		var (
			id   int64
			name string
		)
		if err := db.QueryRowContext(ctx, "SELECT id, name FROM "+tableName+" WHERE id = ?", 1).Scan(&id, &name); err != nil {
			t.Fatalf("查询 E2E 测试数据失败: %v", err)
		}
		if id != 1 || name != "go-shentong" {
			t.Fatalf("查询结果 = (%d, %q), want (1, %q)", id, name, "go-shentong")
		}
	})

	t.Run("TransactionRollback", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()

		tx, err := db.BeginTx(ctx, nil)
		if err != nil {
			t.Fatalf("开始事务失败: %v", err)
		}
		if _, err := tx.ExecContext(ctx, "INSERT INTO "+tableName+" (id, name) VALUES (?, ?)", 2, "rollback"); err != nil {
			_ = tx.Rollback()
			t.Fatalf("事务内插入数据失败: %v", err)
		}
		if err := tx.Rollback(); err != nil {
			t.Fatalf("回滚事务失败: %v", err)
		}

		var count float64
		if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM "+tableName+" WHERE id = ?", 2).Scan(&count); err != nil {
			t.Fatalf("查询回滚后数据数量失败: %v", err)
		}
		if count != 0 {
			t.Fatalf("回滚后 id=2 的数量 = %v, want 0", count)
		}
	})
}

func e2eTableName() string {
	suffix := time.Now().UnixNano() % 1_000_000_000_000
	name := fmt.Sprintf("GO_ST_E2E_%012d", suffix)
	return strings.ToUpper(name)
}
