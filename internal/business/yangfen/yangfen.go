package yangfen

import (
	"context"
	"fmt"
	"time"

	yangfenModel "github.com/armylong/armylong-go/internal/model/yangfen"
)

type yangfenBusiness struct {
	initErr error
}

var YangfenBusiness = &yangfenBusiness{}

func init() {
	YangfenBusiness.initErr = yangfenModel.InitDB()
}

func (b *yangfenBusiness) checkInit() error {
	if b.initErr != nil {
		return fmt.Errorf("数据库初始化失败: %w", b.initErr)
	}
	return nil
}

func (b *yangfenBusiness) GetBalance(ctx context.Context, uid string) (int, error) {
	if err := b.checkInit(); err != nil {
		return 0, err
	}
	return yangfenModel.GetBalance(uid)
}

func (b *yangfenBusiness) Recharge(ctx context.Context, uid string, amount int, expireSec int64) error {
	if err := b.checkInit(); err != nil {
		return err
	}
	if amount <= 0 {
		return fmt.Errorf("充值金额必须大于0")
	}

	balance, _ := yangfenModel.GetBalance(uid)
	newBalance := balance + amount

	expireTime := time.Now().Add(time.Duration(expireSec) * time.Second).Unix()

	err := yangfenModel.UpdateBalance(uid, newBalance, expireTime)
	if err != nil {
		return err
	}

	b.addTransaction(uid, "recharge", amount, newBalance, "充值")
	return nil
}

func (b *yangfenBusiness) Consume(ctx context.Context, uid string, amount int) error {
	if err := b.checkInit(); err != nil {
		return err
	}
	if amount <= 0 {
		return fmt.Errorf("消费金额必须大于0")
	}

	balance, _ := yangfenModel.GetBalance(uid)

	if balance < amount {
		return fmt.Errorf("余额不足")
	}

	newBalance := balance - amount

	err := yangfenModel.UpdateBalance(uid, newBalance, 0)
	if err != nil {
		return err
	}

	b.addTransaction(uid, "consume", amount, newBalance, fmt.Sprintf("消费%d积分", amount))
	return nil
}

func (b *yangfenBusiness) Transfer(ctx context.Context, fromUid, toUid string, amount int) error {
	if err := b.checkInit(); err != nil {
		return err
	}
	if amount <= 0 {
		return fmt.Errorf("转账金额必须大于0")
	}
	if fromUid == toUid {
		return fmt.Errorf("不能转给自己")
	}

	fromBalance, _ := yangfenModel.GetBalance(fromUid)

	if fromBalance < amount {
		return fmt.Errorf("余额不足")
	}

	toBalance, _ := yangfenModel.GetBalance(toUid)

	newFromBalance := fromBalance - amount
	newToBalance := toBalance + amount

	err := yangfenModel.UpdateBalance(fromUid, newFromBalance, 0)
	if err != nil {
		return err
	}

	err = yangfenModel.UpdateBalance(toUid, newToBalance, 0)
	if err != nil {
		return err
	}

	b.addTransaction(fromUid, "transfer_out", amount, newFromBalance, fmt.Sprintf("转出给%s", toUid))
	b.addTransaction(toUid, "transfer_in", amount, newToBalance, fmt.Sprintf("从%s转入", fromUid))
	return nil
}

func (b *yangfenBusiness) Refund(ctx context.Context, uid string, transactionId string) error {
	if err := b.checkInit(); err != nil {
		return err
	}
	transaction, err := yangfenModel.GetTransaction(uid, transactionId)
	if err != nil {
		return fmt.Errorf("交易记录不存在")
	}

	if transaction.Type != "consume" {
		return fmt.Errorf("只能退款消费记录")
	}

	balance, _ := yangfenModel.GetBalance(uid)

	refundAmount := transaction.Amount
	newBalance := balance + refundAmount

	err = yangfenModel.UpdateBalance(uid, newBalance, 0)
	if err != nil {
		return err
	}

	b.addTransaction(uid, "refund", refundAmount, newBalance, fmt.Sprintf("退款-交易号:%s", transactionId))
	return nil
}

func (b *yangfenBusiness) GetTransactions(ctx context.Context, uid string) ([]*yangfenModel.Transaction, error) {
	if err := b.checkInit(); err != nil {
		return nil, err
	}
	query := &yangfenModel.TransactionQuery{
		Uid:      uid,
		Page:     1,
		PageSize: 100,
		OrderBy:  "created_at",
		Order:    "desc",
	}
	result, err := yangfenModel.QueryTransactions(query)
	if err != nil {
		return nil, err
	}
	return result.List, nil
}

func (b *yangfenBusiness) QueryTransactions(ctx context.Context, query *yangfenModel.TransactionQuery) (*yangfenModel.TransactionListResult, error) {
	if err := b.checkInit(); err != nil {
		return nil, err
	}
	return yangfenModel.QueryTransactions(query)
}

func (b *yangfenBusiness) addTransaction(uid string, txType string, amount int, balance int, desc string) {
	transaction := &yangfenModel.Transaction{
		Id:          yangfenModel.GenerateTransactionId(),
		Uid:         uid,
		Type:        txType,
		Amount:      amount,
		Balance:     balance,
		Description: desc,
		CreatedAt:   time.Now().Unix(),
	}
	_ = yangfenModel.AddTransaction(transaction)
}

func (b *yangfenBusiness) ClearData(ctx context.Context, uid string) error {
	if err := b.checkInit(); err != nil {
		return err
	}
	_ = yangfenModel.ClearBalance(uid)
	_ = yangfenModel.ClearTransactions(uid)
	return nil
}
