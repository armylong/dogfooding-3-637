// 交易记录数据模型
// 提供交易记录的增删改查及分页、筛选、排序查询功能
package yangfen

import (
	"fmt"
	"time"
)

type Transaction struct {
	Id          string `json:"id"`
	Uid         string `json:"uid"`
	Type        string `json:"type"`
	Amount      int    `json:"amount"`
	Balance     int    `json:"balance"`
	Description string `json:"description"`
	CreatedAt   int64  `json:"created_at"`
}

type TransactionQuery struct {
	Uid      string `json:"uid"`
	Type     string `json:"type"`
	Page     int    `json:"page"`
	PageSize int    `json:"page_size"`
	OrderBy  string `json:"order_by"`
	Order    string `json:"order"`
}

type TransactionListResult struct {
	List       []*Transaction `json:"list"`
	Total      int            `json:"total"`
	Page       int            `json:"page"`
	PageSize   int            `json:"page_size"`
	TotalPages int            `json:"total_pages"`
}

func AddTransaction(tx *Transaction) error {
	Lock()
	defer Unlock()

	_, err := db.Exec(`
		INSERT INTO yangfen_db_transaction (id, uid, type, amount, balance, description, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`, tx.Id, tx.Uid, tx.Type, tx.Amount, tx.Balance, tx.Description, tx.CreatedAt)

	return err
}

func GetTransaction(uid string, transactionId string) (*Transaction, error) {
	RLock()
	defer RUnlock()

	var tx Transaction
	err := db.QueryRow(`
		SELECT id, uid, type, amount, balance, description, created_at
		FROM yangfen_db_transaction 
		WHERE uid = ? AND id = ?
	`, uid, transactionId).Scan(&tx.Id, &tx.Uid, &tx.Type, &tx.Amount, &tx.Balance, &tx.Description, &tx.CreatedAt)

	if err != nil {
		return nil, fmt.Errorf("交易记录不存在")
	}

	return &tx, nil
}

func QueryTransactions(query *TransactionQuery) (*TransactionListResult, error) {
	RLock()
	defer RUnlock()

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

	validOrderBy := map[string]bool{
		"created_at": true,
		"amount":     true,
		"type":       true,
	}
	if !validOrderBy[query.OrderBy] {
		query.OrderBy = "created_at"
	}

	if query.Order != "asc" && query.Order != "desc" {
		query.Order = "desc"
	}

	whereClause := "WHERE uid = ?"
	args := []interface{}{query.Uid}

	if query.Type != "" {
		whereClause += " AND type = ?"
		args = append(args, query.Type)
	}

	countSQL := fmt.Sprintf(`
		SELECT COUNT(*) FROM yangfen_db_transaction %s
	`, whereClause)

	var total int
	err := db.QueryRow(countSQL, args...).Scan(&total)
	if err != nil {
		return nil, err
	}

	offset := (query.Page - 1) * query.PageSize

	querySQL := fmt.Sprintf(`
		SELECT id, uid, type, amount, balance, description, created_at
		FROM yangfen_db_transaction 
		%s
		ORDER BY %s %s
		LIMIT ? OFFSET ?
	`, whereClause, query.OrderBy, query.Order)

	args = append(args, query.PageSize, offset)

	rows, err := db.Query(querySQL, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	list := make([]*Transaction, 0)
	for rows.Next() {
		var tx Transaction
		err := rows.Scan(&tx.Id, &tx.Uid, &tx.Type, &tx.Amount, &tx.Balance, &tx.Description, &tx.CreatedAt)
		if err != nil {
			return nil, err
		}
		list = append(list, &tx)
	}

	totalPages := (total + query.PageSize - 1) / query.PageSize

	return &TransactionListResult{
		List:       list,
		Total:      total,
		Page:       query.Page,
		PageSize:   query.PageSize,
		TotalPages: totalPages,
	}, nil
}

func ClearTransactions(uid string) error {
	Lock()
	defer Unlock()

	_, err := db.Exec(`DELETE FROM yangfen_db_transaction WHERE uid = ?`, uid)
	return err
}

func GenerateTransactionId() string {
	return fmt.Sprintf("TX%d", time.Now().UnixNano())
}
