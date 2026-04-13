// Package yangfen 提供氧分系统的数据持久化功能
// 使用SQLite作为本地存储，支持用户余额管理和交易记录追踪
package yangfen

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	_ "github.com/mattn/go-sqlite3"
)

var (
	db   *sql.DB
	once sync.Once
	mu   sync.RWMutex
)

// InitDB 初始化SQLite数据库连接
// 数据库文件存储在 data/sqlite.db
func InitDB() error {
	var initErr error
	once.Do(func() {
		dataDir := "data"
		if err := os.MkdirAll(dataDir, 0755); err != nil {
			initErr = fmt.Errorf("创建数据目录失败: %w", err)
			return
		}

		dbPath := filepath.Join(dataDir, "sqlite.db")
		var err error
		db, err = sql.Open("sqlite3", dbPath+"?_journal_mode=WAL&_busy_timeout=5000")
		if err != nil {
			initErr = fmt.Errorf("打开数据库失败: %w", err)
			return
		}

		db.SetMaxOpenConns(1)
		db.SetMaxIdleConns(1)

		if err = createTables(); err != nil {
			initErr = fmt.Errorf("创建表失败: %w", err)
			return
		}
	})
	return initErr
}

// createTables 创建必要的数据表
func createTables() error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS yangfen_db_user_balance (
			uid TEXT PRIMARY KEY,
			balance INTEGER NOT NULL DEFAULT 0,
			expire_time INTEGER NOT NULL DEFAULT 0,
			updated_at INTEGER NOT NULL DEFAULT 0
		)`,
		`CREATE TABLE IF NOT EXISTS yangfen_db_transactions (
			id TEXT PRIMARY KEY,
			uid TEXT NOT NULL,
			type TEXT NOT NULL,
			amount INTEGER NOT NULL,
			balance INTEGER NOT NULL,
			description TEXT NOT NULL,
			created_at INTEGER NOT NULL
		)`,
		`CREATE INDEX IF NOT EXISTS idx_transactions_uid ON yangfen_db_transactions(uid)`,
		`CREATE INDEX IF NOT EXISTS idx_transactions_type ON yangfen_db_transactions(type)`,
		`CREATE INDEX IF NOT EXISTS idx_transactions_created_at ON yangfen_db_transactions(created_at)`,
		`CREATE INDEX IF NOT EXISTS idx_transactions_uid_type ON yangfen_db_transactions(uid, type)`,
		`CREATE INDEX IF NOT EXISTS idx_transactions_uid_created_at ON yangfen_db_transactions(uid, created_at)`,
	}

	for _, query := range queries {
		if _, err := db.Exec(query); err != nil {
			return fmt.Errorf("执行建表语句失败: %w", err)
		}
	}
	return nil
}

// GetDB 获取数据库连接实例
func GetDB() *sql.DB {
	return db
}

// GetMutex 获取读写锁，用于并发控制
func GetMutex() *sync.RWMutex {
	return &mu
}

// Close 关闭数据库连接
func Close() error {
	if db != nil {
		return db.Close()
	}
	return nil
}
