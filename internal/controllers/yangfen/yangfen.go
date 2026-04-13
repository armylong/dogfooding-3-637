// Package yangfen 氧分系统控制器层
// 提供氧分相关的HTTP接口处理
package yangfen

import (
	"errors"
	"strings"

	yangfenBusiness "github.com/armylong/armylong-go/internal/business/yangfen"
	yangfenCs "github.com/armylong/armylong-go/internal/cs/yangfen"
	yangfenModel "github.com/armylong/armylong-go/internal/model/yangfen"
	"github.com/gin-gonic/gin"
)

// YangfenController 氧分控制器
type YangfenController struct {
}

// checkUid 检查用户ID是否有效
func (c *YangfenController) checkUid(uid string) error {
	if uid == "" {
		return errors.New("uid不能为空")
	}
	return nil
}

// ActionGetBalance 查询余额
func (c *YangfenController) ActionGetBalance(ctx *gin.Context, req *yangfenCs.BaseRequest) (*yangfenCs.BalanceResponse, error) {
	if err := c.checkUid(req.Uid); err != nil {
		return nil, err
	}

	balance, err := yangfenBusiness.YangfenBusiness.GetBalance(ctx, req.Uid)
	if err != nil {
		return nil, err
	}

	return &yangfenCs.BalanceResponse{
		Uid:     req.Uid,
		Balance: balance,
	}, nil
}

// ActionRecharge 充值
func (c *YangfenController) ActionRecharge(ctx *gin.Context, req *yangfenCs.RechargeRequest) (*yangfenCs.BalanceResponse, error) {
	if err := c.checkUid(req.Uid); err != nil {
		return nil, err
	}

	if req.Amount <= 0 {
		return nil, errors.New("充值金额必须大于0")
	}

	err := yangfenBusiness.YangfenBusiness.Recharge(ctx, req.Uid, req.Amount, req.ExpireSec)
	if err != nil {
		return nil, err
	}

	balance, _ := yangfenBusiness.YangfenBusiness.GetBalance(ctx, req.Uid)

	return &yangfenCs.BalanceResponse{
		Uid:     req.Uid,
		Balance: balance,
	}, nil
}

// ActionConsume 消费
func (c *YangfenController) ActionConsume(ctx *gin.Context, req *yangfenCs.ConsumeRequest) (*yangfenCs.BalanceResponse, error) {
	if err := c.checkUid(req.Uid); err != nil {
		return nil, err
	}

	if req.Amount <= 0 {
		return nil, errors.New("消费金额必须大于0")
	}

	err := yangfenBusiness.YangfenBusiness.Consume(ctx, req.Uid, req.Amount)
	if err != nil {
		return nil, err
	}

	balance, _ := yangfenBusiness.YangfenBusiness.GetBalance(ctx, req.Uid)

	return &yangfenCs.BalanceResponse{
		Uid:     req.Uid,
		Balance: balance,
	}, nil
}

// ActionTransfer 转账
func (c *YangfenController) ActionTransfer(ctx *gin.Context, req *yangfenCs.TransferRequest) (*yangfenCs.CommonResponse, error) {
	if err := c.checkUid(req.Uid); err != nil {
		return nil, err
	}

	if req.ToUid == "" {
		return nil, errors.New("目标用户不能为空")
	}

	if req.Amount <= 0 {
		return nil, errors.New("转账金额必须大于0")
	}

	err := yangfenBusiness.YangfenBusiness.Transfer(ctx, req.Uid, req.ToUid, req.Amount)
	if err != nil {
		return nil, err
	}

	fromBalance, _ := yangfenBusiness.YangfenBusiness.GetBalance(ctx, req.Uid)
	toBalance, _ := yangfenBusiness.YangfenBusiness.GetBalance(ctx, req.ToUid)

	return &yangfenCs.CommonResponse{
		Success: true,
		Message: "转账成功",
		Data: map[string]any{
			"fromUid":     req.Uid,
			"fromBalance": fromBalance,
			"toUid":       req.ToUid,
			"toBalance":   toBalance,
		},
	}, nil
}

// ActionRefund 退款
func (c *YangfenController) ActionRefund(ctx *gin.Context, req *yangfenCs.RefundRequest) (*yangfenCs.BalanceResponse, error) {
	if err := c.checkUid(req.Uid); err != nil {
		return nil, err
	}

	if req.TransactionId == "" {
		return nil, errors.New("交易号不能为空")
	}

	err := yangfenBusiness.YangfenBusiness.Refund(ctx, req.Uid, req.TransactionId)
	if err != nil {
		return nil, err
	}

	balance, _ := yangfenBusiness.YangfenBusiness.GetBalance(ctx, req.Uid)

	return &yangfenCs.BalanceResponse{
		Uid:     req.Uid,
		Balance: balance,
	}, nil
}

// ActionGetTransactions 查看交易记录（旧接口，兼容原有功能）
func (c *YangfenController) ActionGetTransactions(ctx *gin.Context, req *yangfenCs.BaseRequest) (*yangfenCs.TransactionListResponse, error) {
	if err := c.checkUid(req.Uid); err != nil {
		return nil, err
	}

	transactions, err := yangfenBusiness.YangfenBusiness.GetTransactions(ctx, req.Uid)
	if err != nil {
		return nil, err
	}

	return &yangfenCs.TransactionListResponse{
		List:  convertTransactions(transactions),
		Total: len(transactions),
	}, nil
}

// ActionGetTransactionsV2 查看交易记录（新接口，支持分页、筛选、排序）
func (c *YangfenController) ActionGetTransactionsV2(ctx *gin.Context, req *yangfenCs.TransactionListRequest) (*yangfenCs.TransactionListResponseV2, error) {
	if err := c.checkUid(req.Uid); err != nil {
		return nil, err
	}

	// 构建查询参数
	query := &yangfenModel.TransactionQuery{
		Uid:      req.Uid,
		Page:     req.Page,
		PageSize: req.PageSize,
		OrderBy:  req.OrderBy,
		Order:    req.Order,
	}

	// 处理类型筛选
	if req.Type != "" {
		query.Types = strings.Split(req.Type, ",")
	}

	// 查询数据
	result, err := yangfenBusiness.YangfenBusiness.GetTransactionsWithQuery(ctx, query)
	if err != nil {
		return nil, err
	}

	// 转换数据格式
	records := make([]yangfenCs.TransactionRecord, 0, len(result.List))
	for _, tx := range result.List {
		records = append(records, yangfenCs.TransactionRecord{
			Id:          tx.Id,
			Uid:         tx.Uid,
			Type:        tx.Type,
			Amount:      tx.Amount,
			Balance:     tx.Balance,
			Description: tx.Description,
			CreatedAt:   tx.CreatedAt,
		})
	}

	return &yangfenCs.TransactionListResponseV2{
		List:       records,
		Total:      result.Total,
		Page:       result.Page,
		PageSize:   result.PageSize,
		TotalPages: result.TotalPages,
	}, nil
}

// convertTransactions 转换交易记录格式
func convertTransactions(transactions []map[string]any) []yangfenCs.TransactionRecord {
	result := make([]yangfenCs.TransactionRecord, 0, len(transactions))
	for _, t := range transactions {
		record := yangfenCs.TransactionRecord{}
		if id, ok := t["id"].(string); ok {
			record.Id = id
		}
		if uid, ok := t["uid"].(string); ok {
			record.Uid = uid
		}
		if txType, ok := t["type"].(string); ok {
			record.Type = txType
		}
		if amount, ok := t["amount"].(int); ok {
			record.Amount = amount
		}
		if balance, ok := t["balance"].(int); ok {
			record.Balance = balance
		}
		if desc, ok := t["description"].(string); ok {
			record.Description = desc
		}
		if createdAt, ok := t["createdAt"].(int64); ok {
			record.CreatedAt = createdAt
		}
		result = append(result, record)
	}
	return result
}

// ActionClearData 清除数据
func (c *YangfenController) ActionClearData(ctx *gin.Context, req *yangfenCs.BaseRequest) (*yangfenCs.CommonResponse, error) {
	if err := c.checkUid(req.Uid); err != nil {
		return nil, err
	}

	err := yangfenBusiness.YangfenBusiness.ClearData(ctx, req.Uid)
	if err != nil {
		return nil, err
	}

	return &yangfenCs.CommonResponse{
		Success: true,
		Message: "清除成功",
	}, nil
}
