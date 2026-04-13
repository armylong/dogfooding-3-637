// Package yangfen 氧分系统数据模型层 - 交易记录相关操作
package yangfen

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"
)

// Transaction 交易记录模型
type Transaction struct {
	Id          string `json:"id"`
	Uid         string `json:"uid"`
	Type        string `json:"type"`
	Amount      int    `json:"amount"`
	Balance     int    `json:"balance"`
	Description string `json:"description"`
	RelatedUid  string `json:"relatedUid"`
	CreatedAt   int64  `json:"createdAt"`
}

// TransactionQuery 交易记录查询参数
type TransactionQuery struct {
	Uid      string   // 用户ID（必填）
	Types    []string // 交易类型筛选（可选）
	OrderBy  string   // 排序字段（默认createdAt）
	Order    string   // 排序方向（asc/desc，默认desc）
	Page     int      // 页码（从1开始）
	PageSize int      // 每页条数（默认10）
}

// TransactionListResult 交易记录列表查询结果
type TransactionListResult struct {
	List       []*Transaction `json:"list"`
	Total      int            `json:"total"`
	Page       int            `json:"page"`
	PageSize   int            `json:"pageSize"`
	TotalPages int            `json:"totalPages"`
}

// TransactionModel 交易记录数据操作层
type TransactionModel struct{}

// NewTransactionModel 创建交易记录模型实例
func NewTransactionModel() *TransactionModel {
	return &TransactionModel{}
}

// Create 创建交易记录
func (m *TransactionModel) Create(ctx context.Context, tx *Transaction) error {
	db, err := GetDB()
	if err != nil {
		return err
	}

	query := fmt.Sprintf(`
		INSERT INTO %s (id, uid, type, amount, balance, description, related_uid, created_at) 
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`, GetTableName("transaction"))

	_, err = db.ExecContext(ctx, query,
		tx.Id, tx.Uid, tx.Type, tx.Amount, tx.Balance,
		tx.Description, tx.RelatedUid, tx.CreatedAt)
	if err != nil {
		return fmt.Errorf("创建交易记录失败: %w", err)
	}

	return nil
}

// GetById 根据ID获取交易记录
func (m *TransactionModel) GetById(ctx context.Context, uid, id string) (*Transaction, error) {
	db, err := GetDB()
	if err != nil {
		return nil, err
	}

	query := fmt.Sprintf(`
		SELECT id, uid, type, amount, balance, description, related_uid, created_at 
		FROM %s 
		WHERE uid = ? AND id = ?
	`, GetTableName("transaction"))

	row := db.QueryRowContext(ctx, query, uid, id)

	var tx Transaction
	var relatedUid sql.NullString
	err = row.Scan(&tx.Id, &tx.Uid, &tx.Type, &tx.Amount, &tx.Balance,
		&tx.Description, &relatedUid, &tx.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("查询交易记录失败: %w", err)
	}

	tx.RelatedUid = relatedUid.String
	return &tx, nil
}

// List 查询交易记录列表（支持分页、筛选、排序）
func (m *TransactionModel) List(ctx context.Context, query *TransactionQuery) (*TransactionListResult, error) {
	db, err := GetDB()
	if err != nil {
		return nil, err
	}

	// 设置默认值
	if query.Page <= 0 {
		query.Page = 1
	}
	if query.PageSize <= 0 {
		query.PageSize = 10
	}
	if query.OrderBy == "" {
		query.OrderBy = "created_at"
	}
	if query.Order == "" {
		query.Order = "desc"
	}

	// 白名单校验排序字段
	allowedOrderBy := map[string]bool{
		"created_at": true,
		"amount":     true,
		"type":       true,
	}
	if !allowedOrderBy[query.OrderBy] {
		query.OrderBy = "created_at"
	}

	// 校验排序方向
	query.Order = strings.ToLower(query.Order)
	if query.Order != "asc" && query.Order != "desc" {
		query.Order = "desc"
	}

	// 构建查询条件
	whereClause := "WHERE uid = ?"
	args := []interface{}{query.Uid}

	// 类型筛选
	if len(query.Types) > 0 {
		placeholders := make([]string, len(query.Types))
		for i, t := range query.Types {
			placeholders[i] = "?"
			args = append(args, t)
		}
		whereClause += fmt.Sprintf(" AND type IN (%s)", strings.Join(placeholders, ","))
	}

	// 查询总数
	countQuery := fmt.Sprintf(`
		SELECT COUNT(*) FROM %s %s
	`, GetTableName("transaction"), whereClause)

	var total int
	err = db.QueryRowContext(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("查询总数失败: %w", err)
	}

	// 计算分页
	totalPages := (total + query.PageSize - 1) / query.PageSize
	if totalPages < 1 {
		totalPages = 1
	}

	// 查询列表数据
	listQuery := fmt.Sprintf(`
		SELECT id, uid, type, amount, balance, description, related_uid, created_at 
		FROM %s %s
		ORDER BY %s %s
		LIMIT ? OFFSET ?
	`, GetTableName("transaction"), whereClause, query.OrderBy, query.Order)

	// 添加分页参数
	listArgs := append([]interface{}{}, args...)
	listArgs = append(listArgs, query.PageSize, (query.Page-1)*query.PageSize)

	rows, err := db.QueryContext(ctx, listQuery, listArgs...)
	if err != nil {
		return nil, fmt.Errorf("查询交易记录列表失败: %w", err)
	}
	defer rows.Close()

	var list []*Transaction
	for rows.Next() {
		var tx Transaction
		var relatedUid sql.NullString
		err := rows.Scan(&tx.Id, &tx.Uid, &tx.Type, &tx.Amount, &tx.Balance,
			&tx.Description, &relatedUid, &tx.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("扫描交易记录失败: %w", err)
		}
		tx.RelatedUid = relatedUid.String
		list = append(list, &tx)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历交易记录失败: %w", err)
	}

	return &TransactionListResult{
		List:       list,
		Total:      total,
		Page:       query.Page,
		PageSize:   query.PageSize,
		TotalPages: totalPages,
	}, nil
}

// GetAllByUid 获取用户所有交易记录（不分页，用于兼容旧接口）
func (m *TransactionModel) GetAllByUid(ctx context.Context, uid string) ([]*Transaction, error) {
	db, err := GetDB()
	if err != nil {
		return nil, err
	}

	query := fmt.Sprintf(`
		SELECT id, uid, type, amount, balance, description, related_uid, created_at 
		FROM %s 
		WHERE uid = ?
		ORDER BY created_at DESC
	`, GetTableName("transaction"))

	rows, err := db.QueryContext(ctx, query, uid)
	if err != nil {
		return nil, fmt.Errorf("查询交易记录失败: %w", err)
	}
	defer rows.Close()

	var list []*Transaction
	for rows.Next() {
		var tx Transaction
		var relatedUid sql.NullString
		err := rows.Scan(&tx.Id, &tx.Uid, &tx.Type, &tx.Amount, &tx.Balance,
			&tx.Description, &relatedUid, &tx.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("扫描交易记录失败: %w", err)
		}
		tx.RelatedUid = relatedUid.String
		list = append(list, &tx)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历交易记录失败: %w", err)
	}

	return list, nil
}

// DeleteByUid 删除用户的所有交易记录
func (m *TransactionModel) DeleteByUid(ctx context.Context, uid string) error {
	db, err := GetDB()
	if err != nil {
		return err
	}

	query := fmt.Sprintf(`
		DELETE FROM %s WHERE uid = ?
	`, GetTableName("transaction"))

	_, err = db.ExecContext(ctx, query, uid)
	if err != nil {
		return fmt.Errorf("删除交易记录失败: %w", err)
	}

	return nil
}

// GenerateTransactionId 生成交易ID
func GenerateTransactionId() string {
	return fmt.Sprintf("TX%d%d", time.Now().Unix(), time.Now().Nanosecond())
}
