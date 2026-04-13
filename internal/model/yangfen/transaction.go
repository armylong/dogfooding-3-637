// Package yangfen 提供交易记录管理功能
// 支持分页查询、类型筛选、时间排序
package yangfen

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// Transaction 交易记录模型
type Transaction struct {
	Id          string
	Uid         string
	Type        string
	Amount      int
	Balance     int
	Description string
	CreatedAt   int64
}

// TransactionQueryParams 交易记录查询参数
type TransactionQueryParams struct {
	Uid      string
	Type     string
	Page     int
	PageSize int
	OrderBy  string
	Order    string
}

// TransactionListResult 交易记录查询结果
type TransactionListResult struct {
	List       []Transaction
	Total      int
	Page       int
	PageSize   int
	TotalPages int
}

// TransactionModel 交易记录数据访问对象
type TransactionModel struct{}

var TransactionModelIns = &TransactionModel{}

// AddTransaction 添加交易记录
func (m *TransactionModel) AddTransaction(ctx context.Context, tx *sql.Tx, t *Transaction) error {
	query := `
		INSERT INTO yangfen_db_transactions (id, uid, type, amount, balance, description, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`

	var err error
	if tx != nil {
		_, err = tx.ExecContext(ctx, query, t.Id, t.Uid, t.Type, t.Amount, t.Balance, t.Description, t.CreatedAt)
	} else {
		_, err = db.ExecContext(ctx, query, t.Id, t.Uid, t.Type, t.Amount, t.Balance, t.Description, t.CreatedAt)
	}

	if err != nil {
		return fmt.Errorf("添加交易记录失败: %w", err)
	}
	return nil
}

// GetTransaction 根据ID获取交易记录
func (m *TransactionModel) GetTransaction(ctx context.Context, uid string, transactionId string) (*Transaction, error) {
	mu.RLock()
	defer mu.RUnlock()

	query := `
		SELECT id, uid, type, amount, balance, description, created_at
		FROM yangfen_db_transactions
		WHERE id = ? AND uid = ?
	`

	var t Transaction
	err := db.QueryRowContext(ctx, query, transactionId, uid).Scan(
		&t.Id, &t.Uid, &t.Type, &t.Amount, &t.Balance, &t.Description, &t.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("交易记录不存在")
	}
	if err != nil {
		return nil, fmt.Errorf("查询交易记录失败: %w", err)
	}

	return &t, nil
}

// GetTransactions 分页查询交易记录
func (m *TransactionModel) GetTransactions(ctx context.Context, params *TransactionQueryParams) (*TransactionListResult, error) {
	mu.RLock()
	defer mu.RUnlock()

	if params.Page <= 0 {
		params.Page = 1
	}
	if params.PageSize <= 0 {
		params.PageSize = 10
	}
	if params.PageSize > 100 {
		params.PageSize = 100
	}

	validOrderBy := map[string]bool{
		"createdAt": true,
		"amount":    true,
		"type":      true,
	}
	if !validOrderBy[params.OrderBy] {
		params.OrderBy = "createdAt"
	}

	if params.Order != "asc" && params.Order != "desc" {
		params.Order = "desc"
	}

	countQuery := `SELECT COUNT(*) FROM yangfen_db_transactions WHERE uid = ?`
	countArgs := []interface{}{params.Uid}

	if params.Type != "" {
		countQuery += ` AND type = ?`
		countArgs = append(countArgs, params.Type)
	}

	var total int
	err := db.QueryRowContext(ctx, countQuery, countArgs...).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("查询总数失败: %w", err)
	}

	totalPages := total / params.PageSize
	if total%params.PageSize > 0 {
		totalPages++
	}

	offset := (params.Page - 1) * params.PageSize

	orderColumn := "created_at"
	if params.OrderBy == "amount" {
		orderColumn = "amount"
	} else if params.OrderBy == "type" {
		orderColumn = "type"
	}

	query := fmt.Sprintf(`
		SELECT id, uid, type, amount, balance, description, created_at
		FROM yangfen_db_transactions
		WHERE uid = ?
	`)

	queryArgs := []interface{}{params.Uid}

	if params.Type != "" {
		query += ` AND type = ?`
		queryArgs = append(queryArgs, params.Type)
	}

	query += fmt.Sprintf(` ORDER BY %s %s LIMIT ? OFFSET ?`, orderColumn, params.Order)
	queryArgs = append(queryArgs, params.PageSize, offset)

	rows, err := db.QueryContext(ctx, query, queryArgs...)
	if err != nil {
		return nil, fmt.Errorf("查询交易记录失败: %w", err)
	}
	defer rows.Close()

	list := make([]Transaction, 0, params.PageSize)
	for rows.Next() {
		var t Transaction
		if err := rows.Scan(&t.Id, &t.Uid, &t.Type, &t.Amount, &t.Balance, &t.Description, &t.CreatedAt); err != nil {
			return nil, fmt.Errorf("扫描交易记录失败: %w", err)
		}
		list = append(list, t)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历交易记录失败: %w", err)
	}

	return &TransactionListResult{
		List:       list,
		Total:      total,
		Page:       params.Page,
		PageSize:   params.PageSize,
		TotalPages: totalPages,
	}, nil
}

// GetAllTransactions 获取用户所有交易记录（不分页）
func (m *TransactionModel) GetAllTransactions(ctx context.Context, uid string) ([]Transaction, error) {
	mu.RLock()
	defer mu.RUnlock()

	query := `
		SELECT id, uid, type, amount, balance, description, created_at
		FROM yangfen_db_transactions
		WHERE uid = ?
		ORDER BY created_at DESC
	`

	rows, err := db.QueryContext(ctx, query, uid)
	if err != nil {
		return nil, fmt.Errorf("查询交易记录失败: %w", err)
	}
	defer rows.Close()

	list := make([]Transaction, 0)
	for rows.Next() {
		var t Transaction
		if err := rows.Scan(&t.Id, &t.Uid, &t.Type, &t.Amount, &t.Balance, &t.Description, &t.CreatedAt); err != nil {
			return nil, fmt.Errorf("扫描交易记录失败: %w", err)
		}
		list = append(list, t)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历交易记录失败: %w", err)
	}

	return list, nil
}

// ClearTransactions 清除用户所有交易记录
func (m *TransactionModel) ClearTransactions(ctx context.Context, uid string) error {
	mu.Lock()
	defer mu.Unlock()

	_, err := db.ExecContext(ctx, `DELETE FROM yangfen_db_transactions WHERE uid = ?`, uid)
	if err != nil {
		return fmt.Errorf("清除交易记录失败: %w", err)
	}
	return nil
}

// CreateTransactionID 创建交易ID
func CreateTransactionID() string {
	return fmt.Sprintf("TX%d", time.Now().UnixNano())
}
