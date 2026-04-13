// Package yangfen 氧分系统业务逻辑层
// 提供氧分相关的业务逻辑处理，包括充值、消费、转账、退款等操作
package yangfen

import (
	"context"
	"fmt"
	"time"

	yangfenModel "github.com/armylong/armylong-go/internal/model/yangfen"
)

type yangfenBusiness struct {
	balanceModel     *yangfenModel.BalanceModel
	transactionModel *yangfenModel.TransactionModel
}

// YangfenBusiness 氧分业务实例
var YangfenBusiness = &yangfenBusiness{
	balanceModel:     yangfenModel.NewBalanceModel(),
	transactionModel: yangfenModel.NewTransactionModel(),
}

// GetBalance 查询用户余额
func (b *yangfenBusiness) GetBalance(ctx context.Context, uid string) (int, error) {
	// 检查并清除过期余额
	if err := b.balanceModel.CheckAndClearExpired(ctx, uid); err != nil {
		return 0, err
	}

	balance, err := b.balanceModel.GetByUid(ctx, uid)
	if err != nil {
		return 0, err
	}
	if balance == nil {
		return 0, nil
	}
	return balance.Balance, nil
}

// Recharge 充值
func (b *yangfenBusiness) Recharge(ctx context.Context, uid string, amount int, expireSec int64) error {
	if amount <= 0 {
		return fmt.Errorf("充值金额必须大于0")
	}

	// 检查并清除过期余额
	if err := b.balanceModel.CheckAndClearExpired(ctx, uid); err != nil {
		return err
	}

	// 获取当前余额
	balance, err := b.balanceModel.GetByUid(ctx, uid)
	if err != nil {
		return err
	}

	currentBalance := 0
	if balance != nil {
		currentBalance = balance.Balance
	}

	newBalance := currentBalance + amount
	expireAt := time.Now().Add(time.Duration(expireSec) * time.Second).Unix()

	// 更新余额
	if err := b.balanceModel.UpdateBalance(ctx, uid, newBalance, expireAt); err != nil {
		return err
	}

	// 创建交易记录
	tx := &yangfenModel.Transaction{
		Id:          yangfenModel.GenerateTransactionId(),
		Uid:         uid,
		Type:        "recharge",
		Amount:      amount,
		Balance:     newBalance,
		Description: "充值",
		CreatedAt:   time.Now().Unix(),
	}

	return b.transactionModel.Create(ctx, tx)
}

// Consume 消费
func (b *yangfenBusiness) Consume(ctx context.Context, uid string, amount int) error {
	if amount <= 0 {
		return fmt.Errorf("消费金额必须大于0")
	}

	// 检查并清除过期余额
	if err := b.balanceModel.CheckAndClearExpired(ctx, uid); err != nil {
		return err
	}

	// 原子性扣减余额
	newBalance, err := b.balanceModel.UpdateBalanceWithCheck(ctx, uid, amount)
	if err != nil {
		return err
	}

	// 创建交易记录
	tx := &yangfenModel.Transaction{
		Id:          yangfenModel.GenerateTransactionId(),
		Uid:         uid,
		Type:        "consume",
		Amount:      amount,
		Balance:     newBalance,
		Description: fmt.Sprintf("消费%d积分", amount),
		CreatedAt:   time.Now().Unix(),
	}

	return b.transactionModel.Create(ctx, tx)
}

// Transfer 转账
func (b *yangfenBusiness) Transfer(ctx context.Context, fromUid, toUid string, amount int) error {
	if amount <= 0 {
		return fmt.Errorf("转账金额必须大于0")
	}
	if fromUid == toUid {
		return fmt.Errorf("不能转给自己")
	}

	// 检查并清除过期余额
	if err := b.balanceModel.CheckAndClearExpired(ctx, fromUid); err != nil {
		return err
	}
	if err := b.balanceModel.CheckAndClearExpired(ctx, toUid); err != nil {
		return err
	}

	// 原子性转账
	fromBalance, toBalance, err := b.balanceModel.Transfer(ctx, fromUid, toUid, amount)
	if err != nil {
		return err
	}

	now := time.Now().Unix()

	// 创建转出交易记录
	outTx := &yangfenModel.Transaction{
		Id:          yangfenModel.GenerateTransactionId(),
		Uid:         fromUid,
		Type:        "transfer_out",
		Amount:      amount,
		Balance:     fromBalance,
		Description: fmt.Sprintf("转出给%s", toUid),
		RelatedUid:  toUid,
		CreatedAt:   now,
	}
	if err := b.transactionModel.Create(ctx, outTx); err != nil {
		return err
	}

	// 创建转入交易记录
	inTx := &yangfenModel.Transaction{
		Id:          yangfenModel.GenerateTransactionId(),
		Uid:         toUid,
		Type:        "transfer_in",
		Amount:      amount,
		Balance:     toBalance,
		Description: fmt.Sprintf("从%s转入", fromUid),
		RelatedUid:  fromUid,
		CreatedAt:   now,
	}

	return b.transactionModel.Create(ctx, inTx)
}

// Refund 退款
func (b *yangfenBusiness) Refund(ctx context.Context, uid string, transactionId string) error {
	// 查询原交易记录
	tx, err := b.transactionModel.GetById(ctx, uid, transactionId)
	if err != nil {
		return err
	}
	if tx == nil {
		return fmt.Errorf("交易记录不存在")
	}

	// 只能退款消费记录
	if tx.Type != "consume" {
		return fmt.Errorf("只能退款消费记录")
	}

	// 检查并清除过期余额
	if err := b.balanceModel.CheckAndClearExpired(ctx, uid); err != nil {
		return err
	}

	// 获取当前余额
	balance, err := b.balanceModel.GetByUid(ctx, uid)
	if err != nil {
		return err
	}

	currentBalance := 0
	if balance != nil {
		currentBalance = balance.Balance
	}

	newBalance := currentBalance + tx.Amount

	// 更新余额
	if err := b.balanceModel.UpdateBalance(ctx, uid, newBalance, 0); err != nil {
		return err
	}

	// 创建退款交易记录
	refundTx := &yangfenModel.Transaction{
		Id:          yangfenModel.GenerateTransactionId(),
		Uid:         uid,
		Type:        "refund",
		Amount:      tx.Amount,
		Balance:     newBalance,
		Description: fmt.Sprintf("退款-交易号:%s", transactionId),
		CreatedAt:   time.Now().Unix(),
	}

	return b.transactionModel.Create(ctx, refundTx)
}

// GetTransactions 查询用户交易记录（兼容旧接口，返回所有记录）
func (b *yangfenBusiness) GetTransactions(ctx context.Context, uid string) ([]map[string]any, error) {
	list, err := b.transactionModel.GetAllByUid(ctx, uid)
	if err != nil {
		return nil, err
	}

	result := make([]map[string]any, 0, len(list))
	for _, tx := range list {
		result = append(result, map[string]any{
			"id":          tx.Id,
			"uid":         tx.Uid,
			"type":        tx.Type,
			"amount":      tx.Amount,
			"balance":     tx.Balance,
			"description": tx.Description,
			"createdAt":   tx.CreatedAt,
		})
	}

	return result, nil
}

// GetTransactionsWithQuery 分页查询交易记录（新接口）
func (b *yangfenBusiness) GetTransactionsWithQuery(ctx context.Context, query *yangfenModel.TransactionQuery) (*yangfenModel.TransactionListResult, error) {
	return b.transactionModel.List(ctx, query)
}

// ClearData 清除用户数据
func (b *yangfenBusiness) ClearData(ctx context.Context, uid string) error {
	// 删除余额记录
	if err := b.balanceModel.DeleteByUid(ctx, uid); err != nil {
		return err
	}

	// 删除交易记录
	return b.transactionModel.DeleteByUid(ctx, uid)
}
