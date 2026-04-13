// Package yangfen 氧分系统数据模型层
// 提供氧分相关的数据库操作，包括用户余额、交易记录等的增删改查
package yangfen

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	_ "github.com/mattn/go-sqlite3"
)

const (
	// 数据库文件路径
	dbPath = "./data/sqlite.db"
	// 表前缀
	tablePrefix = "yangfen_db_"
)

var (
	db     *sql.DB
	dbOnce sync.Once
	dbErr  error
)

// GetDB 获取数据库连接实例（单例模式）
func GetDB() (*sql.DB, error) {
	dbOnce.Do(func() {
		db, dbErr = initDB()
	})
	return db, dbErr
}

// initDB 初始化数据库连接
func initDB() (*sql.DB, error) {
	// 确保数据目录存在
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("创建数据目录失败: %w", err)
	}

	// 打开数据库连接
	db, err := sql.Open("sqlite3", dbPath+"?_journal_mode=WAL&_busy_timeout=5000")
	if err != nil {
		return nil, fmt.Errorf("打开数据库失败: %w", err)
	}

	// 设置连接池参数
	db.SetMaxOpenConns(1) // SQLite 单写多读，限制连接数
	db.SetMaxIdleConns(1)

	// 验证连接
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("连接数据库失败: %w", err)
	}

	// 初始化表结构
	if err := initTables(db); err != nil {
		return nil, fmt.Errorf("初始化表结构失败: %w", err)
	}

	return db, nil
}

// initTables 初始化数据库表结构
func initTables(db *sql.DB) error {
	// 用户余额表
	balanceTable := fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %sbalance (
			uid TEXT PRIMARY KEY,
			balance INTEGER NOT NULL DEFAULT 0,
			expire_at INTEGER DEFAULT 0,
			created_at INTEGER NOT NULL,
			updated_at INTEGER NOT NULL
		)
	`, tablePrefix)

	if _, err := db.Exec(balanceTable); err != nil {
		return fmt.Errorf("创建余额表失败: %w", err)
	}

	// 交易记录表
	transactionTable := fmt.Sprintf(`
		CREATE TABLE IF NOT EXISTS %stransaction (
			id TEXT PRIMARY KEY,
			uid TEXT NOT NULL,
			type TEXT NOT NULL,
			amount INTEGER NOT NULL,
			balance INTEGER NOT NULL,
			description TEXT,
			related_uid TEXT,
			created_at INTEGER NOT NULL
		)
	`, tablePrefix)

	if _, err := db.Exec(transactionTable); err != nil {
		return fmt.Errorf("创建交易记录表失败: %w", err)
	}

	// 创建索引
	indexes := []string{
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_%stransaction_uid ON %stransaction(uid)`, tablePrefix, tablePrefix),
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_%stransaction_type ON %stransaction(type)`, tablePrefix, tablePrefix),
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_%stransaction_created ON %stransaction(created_at)`, tablePrefix, tablePrefix),
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS idx_%stransaction_uid_created ON %stransaction(uid, created_at)`, tablePrefix, tablePrefix),
	}

	for _, idx := range indexes {
		if _, err := db.Exec(idx); err != nil {
			return fmt.Errorf("创建索引失败: %w", err)
		}
	}

	return nil
}

// CloseDB 关闭数据库连接
func CloseDB() error {
	if db != nil {
		return db.Close()
	}
	return nil
}

// GetTableName 获取带前缀的表名
func GetTableName(name string) string {
	return tablePrefix + name
}
