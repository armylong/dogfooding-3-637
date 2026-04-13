// Package yangfen 氧分系统数据访问层
// 提供SQLite数据库的初始化、连接管理和并发控制
package yangfen

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	_ "modernc.org/sqlite"
)

const (
	DBPath = "data/sqlite.db"
)

var (
	db     *sql.DB
	dbOnce sync.Once
	dbMu   sync.RWMutex
)

// InitDB 初始化SQLite数据库连接
// 启用WAL模式提升并发读写性能，自动创建目录和表结构
func InitDB() error {
	var initErr error
	dbOnce.Do(func() {
		dir := filepath.Dir(DBPath)
		if err := os.MkdirAll(dir, 0755); err != nil {
			initErr = fmt.Errorf("创建数据库目录失败: %w", err)
			return
		}

		dsn := fmt.Sprintf("%s?_journal=WAL&_timeout=5000&_fk=true", DBPath)
		conn, err := sql.Open("sqlite", dsn)
		if err != nil {
			initErr = fmt.Errorf("打开数据库失败: %w", err)
			return
		}

		conn.SetMaxOpenConns(10)
		conn.SetMaxIdleConns(5)
		conn.SetConnMaxLifetime(0)

		if _, err := conn.Exec("PRAGMA journal_mode=WAL"); err != nil {
			_ = conn.Close()
			initErr = fmt.Errorf("启用WAL模式失败: %w", err)
			return
		}

		db = conn

		if err := createTables(); err != nil {
			initErr = fmt.Errorf("创建表失败: %w", err)
			return
		}
	})
	return initErr
}

func createTables() error {
	balanceTableSQL := `
	CREATE TABLE IF NOT EXISTS yangfen_db_balance (
		uid TEXT PRIMARY KEY,
		balance INTEGER NOT NULL DEFAULT 0,
		expire_at INTEGER NOT NULL DEFAULT 0,
		created_at INTEGER NOT NULL,
		updated_at INTEGER NOT NULL
	);`

	transactionTableSQL := `
	CREATE TABLE IF NOT EXISTS yangfen_db_transaction (
		id TEXT PRIMARY KEY,
		uid TEXT NOT NULL,
		type TEXT NOT NULL,
		amount INTEGER NOT NULL,
		balance INTEGER NOT NULL,
		description TEXT NOT NULL,
		created_at INTEGER NOT NULL,
		FOREIGN KEY (uid) REFERENCES yangfen_db_balance(uid)
	);
	CREATE INDEX IF NOT EXISTS idx_yangfen_transaction_uid ON yangfen_db_transaction(uid);
	CREATE INDEX IF NOT EXISTS idx_yangfen_transaction_type ON yangfen_db_transaction(type);
	CREATE INDEX IF NOT EXISTS idx_yangfen_transaction_created_at ON yangfen_db_transaction(created_at);`

	_, err := db.Exec(balanceTableSQL)
	if err != nil {
		return err
	}

	_, err = db.Exec(transactionTableSQL)
	if err != nil {
		return err
	}

	return nil
}

// GetDB 获取数据库连接实例
func GetDB() *sql.DB {
	return db
}

// RLock 读锁，用于并发查询操作
func RLock() {
	dbMu.RLock()
}

// RUnlock 释放读锁
func RUnlock() {
	dbMu.RUnlock()
}

// Lock 写锁，用于更新和写入操作
func Lock() {
	dbMu.Lock()
}

// Unlock 释放写锁
func Unlock() {
	dbMu.Unlock()
}
