// Package yangfen 氧分系统数据模型层 - 余额相关操作
package yangfen

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// Balance 用户余额模型
type Balance struct {
	Uid       string `json:"uid"`
	Balance   int    `json:"balance"`
	ExpireAt  int64  `json:"expireAt"`
	CreatedAt int64  `json:"createdAt"`
	UpdatedAt int64  `json:"updatedAt"`
}

// BalanceModel 余额数据操作层
type BalanceModel struct{}

// NewBalanceModel 创建余额模型实例
func NewBalanceModel() *BalanceModel {
	return &BalanceModel{}
}

// GetByUid 根据用户ID获取余额
func (m *BalanceModel) GetByUid(ctx context.Context, uid string) (*Balance, error) {
	db, err := GetDB()
	if err != nil {
		return nil, err
	}

	query := fmt.Sprintf(`
		SELECT uid, balance, expire_at, created_at, updated_at 
		FROM %s 
		WHERE uid = ?
	`, GetTableName("balance"))

	row := db.QueryRowContext(ctx, query, uid)

	var balance Balance
	err = row.Scan(&balance.Uid, &balance.Balance, &balance.ExpireAt, &balance.CreatedAt, &balance.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("查询余额失败: %w", err)
	}

	return &balance, nil
}

// GetOrCreate 获取或创建用户余额记录
func (m *BalanceModel) GetOrCreate(ctx context.Context, uid string) (*Balance, error) {
	balance, err := m.GetByUid(ctx, uid)
	if err != nil {
		return nil, err
	}
	if balance != nil {
		return balance, nil
	}

	// 创建新记录
	now := time.Now().Unix()
	balance = &Balance{
		Uid:       uid,
		Balance:   0,
		ExpireAt:  0,
		CreatedAt: now,
		UpdatedAt: now,
	}

	db, err := GetDB()
	if err != nil {
		return nil, err
	}

	query := fmt.Sprintf(`
		INSERT INTO %s (uid, balance, expire_at, created_at, updated_at) 
		VALUES (?, ?, ?, ?, ?)
	`, GetTableName("balance"))

	_, err = db.ExecContext(ctx, query, balance.Uid, balance.Balance, balance.ExpireAt, balance.CreatedAt, balance.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("创建余额记录失败: %w", err)
	}

	return balance, nil
}

// UpdateBalance 更新用户余额（原子操作）
func (m *BalanceModel) UpdateBalance(ctx context.Context, uid string, newBalance int, expireAt int64) error {
	db, err := GetDB()
	if err != nil {
		return err
	}

	now := time.Now().Unix()
	query := fmt.Sprintf(`
		INSERT INTO %s (uid, balance, expire_at, created_at, updated_at) 
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(uid) DO UPDATE SET 
			balance = excluded.balance,
			expire_at = excluded.expire_at,
			updated_at = excluded.updated_at
	`, GetTableName("balance"))

	_, err = db.ExecContext(ctx, query, uid, newBalance, expireAt, now, now)
	if err != nil {
		return fmt.Errorf("更新余额失败: %w", err)
	}

	return nil
}

// UpdateBalanceWithCheck 带余额检查的更新（用于消费操作）
func (m *BalanceModel) UpdateBalanceWithCheck(ctx context.Context, uid string, amount int) (int, error) {
	db, err := GetDB()
	if err != nil {
		return 0, err
	}

	// 开启事务
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("开启事务失败: %w", err)
	}
	defer tx.Rollback()

	// 查询当前余额
	query := fmt.Sprintf(`
		SELECT balance FROM %s WHERE uid = ?
	`, GetTableName("balance"))

	var currentBalance int
	err = tx.QueryRowContext(ctx, query, uid).Scan(&currentBalance)
	if err == sql.ErrNoRows {
		return 0, fmt.Errorf("余额不足")
	}
	if err != nil {
		return 0, fmt.Errorf("查询余额失败: %w", err)
	}

	// 检查余额是否足够
	if currentBalance < amount {
		return 0, fmt.Errorf("余额不足")
	}

	newBalance := currentBalance - amount
	now := time.Now().Unix()

	// 更新余额
	updateQuery := fmt.Sprintf(`
		UPDATE %s SET balance = ?, updated_at = ? WHERE uid = ?
	`, GetTableName("balance"))

	_, err = tx.ExecContext(ctx, updateQuery, newBalance, now, uid)
	if err != nil {
		return 0, fmt.Errorf("更新余额失败: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("提交事务失败: %w", err)
	}

	return newBalance, nil
}

// Transfer 转账操作（原子操作）
func (m *BalanceModel) Transfer(ctx context.Context, fromUid, toUid string, amount int) (fromBalance, toBalance int, err error) {
	db, err := GetDB()
	if err != nil {
		return 0, 0, err
	}

	// 开启事务
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return 0, 0, fmt.Errorf("开启事务失败: %w", err)
	}
	defer tx.Rollback()

	// 查询转出账户余额
	query := fmt.Sprintf(`
		SELECT balance FROM %s WHERE uid = ?
	`, GetTableName("balance"))

	var fromCurrentBalance int
	err = tx.QueryRowContext(ctx, query, fromUid).Scan(&fromCurrentBalance)
	if err == sql.ErrNoRows {
		return 0, 0, fmt.Errorf("余额不足")
	}
	if err != nil {
		return 0, 0, fmt.Errorf("查询转出账户余额失败: %w", err)
	}

	// 检查余额是否足够
	if fromCurrentBalance < amount {
		return 0, 0, fmt.Errorf("余额不足")
	}

	// 查询转入账户余额
	var toCurrentBalance int
	err = tx.QueryRowContext(ctx, query, toUid).Scan(&toCurrentBalance)
	if err != nil && err != sql.ErrNoRows {
		return 0, 0, fmt.Errorf("查询转入账户余额失败: %w", err)
	}

	fromNewBalance := fromCurrentBalance - amount
	toNewBalance := toCurrentBalance + amount
	now := time.Now().Unix()

	// 更新转出账户
	updateQuery := fmt.Sprintf(`
		UPDATE %s SET balance = ?, updated_at = ? WHERE uid = ?
	`, GetTableName("balance"))

	_, err = tx.ExecContext(ctx, updateQuery, fromNewBalance, now, fromUid)
	if err != nil {
		return 0, 0, fmt.Errorf("更新转出账户余额失败: %w", err)
	}

	// 更新或创建转入账户
	upsertQuery := fmt.Sprintf(`
		INSERT INTO %s (uid, balance, expire_at, created_at, updated_at) 
		VALUES (?, ?, 0, ?, ?)
		ON CONFLICT(uid) DO UPDATE SET 
			balance = excluded.balance,
			updated_at = excluded.updated_at
	`, GetTableName("balance"))

	_, err = tx.ExecContext(ctx, upsertQuery, toUid, toNewBalance, now, now)
	if err != nil {
		return 0, 0, fmt.Errorf("更新转入账户余额失败: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return 0, 0, fmt.Errorf("提交事务失败: %w", err)
	}

	return fromNewBalance, toNewBalance, nil
}

// DeleteByUid 删除用户余额记录
func (m *BalanceModel) DeleteByUid(ctx context.Context, uid string) error {
	db, err := GetDB()
	if err != nil {
		return err
	}

	query := fmt.Sprintf(`
		DELETE FROM %s WHERE uid = ?
	`, GetTableName("balance"))

	_, err = db.ExecContext(ctx, query, uid)
	if err != nil {
		return fmt.Errorf("删除余额记录失败: %w", err)
	}

	return nil
}

// CheckAndClearExpired 检查并清除过期余额
func (m *BalanceModel) CheckAndClearExpired(ctx context.Context, uid string) error {
	db, err := GetDB()
	if err != nil {
		return err
	}

	now := time.Now().Unix()
	query := fmt.Sprintf(`
		UPDATE %s 
		SET balance = 0, expire_at = 0, updated_at = ?
		WHERE uid = ? AND expire_at > 0 AND expire_at < ?
	`, GetTableName("balance"))

	_, err = db.ExecContext(ctx, query, now, uid, now)
	if err != nil {
		return fmt.Errorf("清除过期余额失败: %w", err)
	}

	return nil
}
