// Package yangfen 提供用户余额管理功能
// 包括余额查询、充值、消费、转账等操作
package yangfen

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// UserBalance 用户余额模型
type UserBalance struct {
	Uid       string
	Balance   int
	ExpireTime int64
	UpdatedAt int64
}

// BalanceModel 余额数据访问对象
type BalanceModel struct{}

var Balance = &BalanceModel{}

// GetBalance 查询用户余额
func (m *BalanceModel) GetBalance(ctx context.Context, uid string) (int, error) {
	mu.RLock()
	defer mu.RUnlock()

	if err := m.checkAndClearExpired(ctx, uid); err != nil {
		return 0, err
	}

	var balance int
	query := `SELECT balance FROM yangfen_db_user_balance WHERE uid = ?`
	err := db.QueryRowContext(ctx, query, uid).Scan(&balance)
	if err == sql.ErrNoRows {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("查询余额失败: %w", err)
	}
	return balance, nil
}

// GetBalanceInfo 获取用户余额完整信息
func (m *BalanceModel) GetBalanceInfo(ctx context.Context, uid string) (*UserBalance, error) {
	mu.RLock()
	defer mu.RUnlock()

	if err := m.checkAndClearExpired(ctx, uid); err != nil {
		return nil, err
	}

	query := `SELECT uid, balance, expire_time, updated_at FROM yangfen_db_user_balance WHERE uid = ?`
	row := db.QueryRowContext(ctx, query, uid)

	var ub UserBalance
	err := row.Scan(&ub.Uid, &ub.Balance, &ub.ExpireTime, &ub.UpdatedAt)
	if err == sql.ErrNoRows {
		return &UserBalance{Uid: uid, Balance: 0}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("查询余额信息失败: %w", err)
	}
	return &ub, nil
}

// checkAndClearExpired 检查并清理过期余额
func (m *BalanceModel) checkAndClearExpired(ctx context.Context, uid string) error {
	var expireTime int64
	query := `SELECT expire_time FROM yangfen_db_user_balance WHERE uid = ?`
	err := db.QueryRowContext(ctx, query, uid).Scan(&expireTime)
	if err == sql.ErrNoRows {
		return nil
	}
	if err != nil {
		return fmt.Errorf("查询过期时间失败: %w", err)
	}

	if time.Now().Unix() > expireTime && expireTime > 0 {
		updateQuery := `UPDATE yangfen_db_user_balance SET balance = 0, expire_time = 0, updated_at = ? WHERE uid = ?`
		_, err = db.ExecContext(ctx, updateQuery, time.Now().Unix(), uid)
		if err != nil {
			return fmt.Errorf("清理过期余额失败: %w", err)
		}
	}
	return nil
}

// Recharge 充值
func (m *BalanceModel) Recharge(ctx context.Context, uid string, amount int, expireSec int64) error {
	if amount <= 0 {
		return fmt.Errorf("充值金额必须大于0")
	}

	mu.Lock()
	defer mu.Unlock()

	if err := m.checkAndClearExpired(ctx, uid); err != nil {
		return err
	}

	var currentBalance int
	query := `SELECT balance FROM yangfen_db_user_balance WHERE uid = ?`
	err := db.QueryRowContext(ctx, query, uid).Scan(&currentBalance)
	if err == sql.ErrNoRows {
		currentBalance = 0
	} else if err != nil {
		return fmt.Errorf("查询当前余额失败: %w", err)
	}

	newBalance := currentBalance + amount
	expireTime := time.Now().Add(time.Duration(expireSec) * time.Second).Unix()
	now := time.Now().Unix()

	upsertQuery := `
		INSERT INTO yangfen_db_user_balance (uid, balance, expire_time, updated_at)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(uid) DO UPDATE SET balance = ?, expire_time = ?, updated_at = ?
	`
	_, err = db.ExecContext(ctx, upsertQuery, uid, newBalance, expireTime, now, newBalance, expireTime, now)
	if err != nil {
		return fmt.Errorf("充值失败: %w", err)
	}

	return nil
}

// Consume 消费
func (m *BalanceModel) Consume(ctx context.Context, uid string, amount int) (int, error) {
	if amount <= 0 {
		return 0, fmt.Errorf("消费金额必须大于0")
	}

	mu.Lock()
	defer mu.Unlock()

	if err := m.checkAndClearExpired(ctx, uid); err != nil {
		return 0, err
	}

	var currentBalance int
	query := `SELECT balance FROM yangfen_db_user_balance WHERE uid = ?`
	err := db.QueryRowContext(ctx, query, uid).Scan(&currentBalance)
	if err == sql.ErrNoRows {
		currentBalance = 0
	} else if err != nil {
		return 0, fmt.Errorf("查询当前余额失败: %w", err)
	}

	if currentBalance < amount {
		return 0, fmt.Errorf("余额不足")
	}

	newBalance := currentBalance - amount
	now := time.Now().Unix()

	updateQuery := `
		INSERT INTO yangfen_db_user_balance (uid, balance, expire_time, updated_at)
		VALUES (?, ?, 0, ?)
		ON CONFLICT(uid) DO UPDATE SET balance = ?, updated_at = ?
	`
	_, err = db.ExecContext(ctx, updateQuery, uid, newBalance, now, newBalance, now)
	if err != nil {
		return 0, fmt.Errorf("消费失败: %w", err)
	}

	return newBalance, nil
}

// Transfer 转账
func (m *BalanceModel) Transfer(ctx context.Context, fromUid, toUid string, amount int) (int, int, error) {
	if amount <= 0 {
		return 0, 0, fmt.Errorf("转账金额必须大于0")
	}
	if fromUid == toUid {
		return 0, 0, fmt.Errorf("不能转给自己")
	}

	mu.Lock()
	defer mu.Unlock()

	if err := m.checkAndClearExpired(ctx, fromUid); err != nil {
		return 0, 0, err
	}
	if err := m.checkAndClearExpired(ctx, toUid); err != nil {
		return 0, 0, err
	}

	var fromBalance int
	query := `SELECT balance FROM yangfen_db_user_balance WHERE uid = ?`
	err := db.QueryRowContext(ctx, query, fromUid).Scan(&fromBalance)
	if err == sql.ErrNoRows {
		fromBalance = 0
	} else if err != nil {
		return 0, 0, fmt.Errorf("查询转出账户余额失败: %w", err)
	}

	if fromBalance < amount {
		return 0, 0, fmt.Errorf("余额不足")
	}

	var toBalance int
	err = db.QueryRowContext(ctx, query, toUid).Scan(&toBalance)
	if err == sql.ErrNoRows {
		toBalance = 0
	} else if err != nil {
		return 0, 0, fmt.Errorf("查询转入账户余额失败: %w", err)
	}

	newFromBalance := fromBalance - amount
	newToBalance := toBalance + amount
	now := time.Now().Unix()

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return 0, 0, fmt.Errorf("开启事务失败: %w", err)
	}
	defer tx.Rollback()

	upsertQuery := `
		INSERT INTO yangfen_db_user_balance (uid, balance, expire_time, updated_at)
		VALUES (?, ?, 0, ?)
		ON CONFLICT(uid) DO UPDATE SET balance = ?, updated_at = ?
	`

	_, err = tx.ExecContext(ctx, upsertQuery, fromUid, newFromBalance, now, newFromBalance, now)
	if err != nil {
		return 0, 0, fmt.Errorf("更新转出账户失败: %w", err)
	}

	_, err = tx.ExecContext(ctx, upsertQuery, toUid, newToBalance, now, newToBalance, now)
	if err != nil {
		return 0, 0, fmt.Errorf("更新转入账户失败: %w", err)
	}

	if err = tx.Commit(); err != nil {
		return 0, 0, fmt.Errorf("提交事务失败: %w", err)
	}

	return newFromBalance, newToBalance, nil
}

// AddBalance 增加余额（用于退款）
func (m *BalanceModel) AddBalance(ctx context.Context, uid string, amount int) error {
	mu.Lock()
	defer mu.Unlock()

	var currentBalance int
	query := `SELECT balance FROM yangfen_db_user_balance WHERE uid = ?`
	err := db.QueryRowContext(ctx, query, uid).Scan(&currentBalance)
	if err == sql.ErrNoRows {
		currentBalance = 0
	} else if err != nil {
		return fmt.Errorf("查询当前余额失败: %w", err)
	}

	newBalance := currentBalance + amount
	now := time.Now().Unix()

	updateQuery := `
		INSERT INTO yangfen_db_user_balance (uid, balance, expire_time, updated_at)
		VALUES (?, ?, 0, ?)
		ON CONFLICT(uid) DO UPDATE SET balance = ?, updated_at = ?
	`
	_, err = db.ExecContext(ctx, updateQuery, uid, newBalance, now, newBalance, now)
	if err != nil {
		return fmt.Errorf("增加余额失败: %w", err)
	}

	return nil
}

// ClearData 清除用户数据
func (m *BalanceModel) ClearData(ctx context.Context, uid string) error {
	mu.Lock()
	defer mu.Unlock()

	_, err := db.ExecContext(ctx, `DELETE FROM yangfen_db_user_balance WHERE uid = ?`, uid)
	if err != nil {
		return fmt.Errorf("清除余额数据失败: %w", err)
	}
	return nil
}
