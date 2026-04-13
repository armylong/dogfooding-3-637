// Package yangfen 提供氧分系统的业务逻辑处理
// 使用SQLite作为持久化存储
package yangfen

import (
	"context"
	"fmt"
	"time"

	"github.com/armylong/armylong-go/internal/model/yangfen"
)

type yangfenBusiness struct{}

var YangfenBusiness = &yangfenBusiness{}

func (b *yangfenBusiness) GetBalance(ctx context.Context, uid string) (int, error) {
	return yangfen.Balance.GetBalance(ctx, uid)
}

func (b *yangfenBusiness) Recharge(ctx context.Context, uid string, amount int, expireSec int64) error {
	if amount <= 0 {
		return fmt.Errorf("充值金额必须大于0")
	}

	if err := yangfen.Balance.Recharge(ctx, uid, amount, expireSec); err != nil {
		return err
	}

	newBalance, _ := yangfen.Balance.GetBalance(ctx, uid)

	transaction := &yangfen.Transaction{
		Id:          yangfen.CreateTransactionID(),
		Uid:         uid,
		Type:        "recharge",
		Amount:      amount,
		Balance:     newBalance,
		Description: "充值",
		CreatedAt:   time.Now().Unix(),
	}

	return yangfen.TransactionModelIns.AddTransaction(ctx, nil, transaction)
}

func (b *yangfenBusiness) Consume(ctx context.Context, uid string, amount int) error {
	if amount <= 0 {
		return fmt.Errorf("消费金额必须大于0")
	}

	newBalance, err := yangfen.Balance.Consume(ctx, uid, amount)
	if err != nil {
		return err
	}

	transaction := &yangfen.Transaction{
		Id:          yangfen.CreateTransactionID(),
		Uid:         uid,
		Type:        "consume",
		Amount:      amount,
		Balance:     newBalance,
		Description: fmt.Sprintf("消费%d积分", amount),
		CreatedAt:   time.Now().Unix(),
	}

	return yangfen.TransactionModelIns.AddTransaction(ctx, nil, transaction)
}

func (b *yangfenBusiness) Transfer(ctx context.Context, fromUid, toUid string, amount int) error {
	if amount <= 0 {
		return fmt.Errorf("转账金额必须大于0")
	}
	if fromUid == toUid {
		return fmt.Errorf("不能转给自己")
	}

	newFromBalance, newToBalance, err := yangfen.Balance.Transfer(ctx, fromUid, toUid, amount)
	if err != nil {
		return err
	}

	fromTransaction := &yangfen.Transaction{
		Id:          yangfen.CreateTransactionID(),
		Uid:         fromUid,
		Type:        "transfer_out",
		Amount:      amount,
		Balance:     newFromBalance,
		Description: fmt.Sprintf("转出给%s", toUid),
		CreatedAt:   time.Now().Unix(),
	}

	toTransaction := &yangfen.Transaction{
		Id:          yangfen.CreateTransactionID(),
		Uid:         toUid,
		Type:        "transfer_in",
		Amount:      amount,
		Balance:     newToBalance,
		Description: fmt.Sprintf("从%s转入", fromUid),
		CreatedAt:   time.Now().Unix(),
	}

	if err := yangfen.TransactionModelIns.AddTransaction(ctx, nil, fromTransaction); err != nil {
		return err
	}

	return yangfen.TransactionModelIns.AddTransaction(ctx, nil, toTransaction)
}

func (b *yangfenBusiness) Refund(ctx context.Context, uid string, transactionId string) error {
	transaction, err := yangfen.TransactionModelIns.GetTransaction(ctx, uid, transactionId)
	if err != nil {
		return fmt.Errorf("交易记录不存在")
	}

	if transaction.Type != "consume" {
		return fmt.Errorf("只能退款消费记录")
	}

	if err := yangfen.Balance.AddBalance(ctx, uid, transaction.Amount); err != nil {
		return err
	}

	newBalance, _ := yangfen.Balance.GetBalance(ctx, uid)

	refundTransaction := &yangfen.Transaction{
		Id:          yangfen.CreateTransactionID(),
		Uid:         uid,
		Type:        "refund",
		Amount:      transaction.Amount,
		Balance:     newBalance,
		Description: fmt.Sprintf("退款-交易号:%s", transactionId),
		CreatedAt:   time.Now().Unix(),
	}

	return yangfen.TransactionModelIns.AddTransaction(ctx, nil, refundTransaction)
}

func (b *yangfenBusiness) GetTransactions(ctx context.Context, uid string) ([]map[string]any, error) {
	transactions, err := yangfen.TransactionModelIns.GetAllTransactions(ctx, uid)
	if err != nil {
		return nil, err
	}

	result := make([]map[string]any, 0, len(transactions))
	for _, t := range transactions {
		result = append(result, map[string]any{
			"id":          t.Id,
			"uid":         t.Uid,
			"type":        t.Type,
			"amount":      t.Amount,
			"balance":     t.Balance,
			"description": t.Description,
			"createdAt":   t.CreatedAt,
		})
	}
	return result, nil
}

func (b *yangfenBusiness) GetTransactionsWithPage(ctx context.Context, params *yangfen.TransactionQueryParams) (*yangfen.TransactionListResult, error) {
	return yangfen.TransactionModelIns.GetTransactions(ctx, params)
}

func (b *yangfenBusiness) ClearData(ctx context.Context, uid string) error {
	if err := yangfen.Balance.ClearData(ctx, uid); err != nil {
		return err
	}
	return yangfen.TransactionModelIns.ClearTransactions(ctx, uid)
}
