package yangfen

import (
	"errors"

	yangfenBusiness "github.com/armylong/armylong-go/internal/business/yangfen"
	yangfenCs "github.com/armylong/armylong-go/internal/cs/yangfen"
	yangfenModel "github.com/armylong/armylong-go/internal/model/yangfen"
	"github.com/gin-gonic/gin"
)

type YangfenController struct {
}

func (c *YangfenController) checkUid(uid string) error {
	if uid == "" {
		return errors.New("uid不能为空")
	}
	return nil
}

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

func (c *YangfenController) ActionGetTransactions(ctx *gin.Context, req *yangfenCs.TransactionQueryRequest) (*yangfenCs.TransactionListResponse, error) {
	if err := c.checkUid(req.Uid); err != nil {
		return nil, err
	}

	query := &yangfenModel.TransactionQuery{
		Uid:      req.Uid,
		Type:     req.Type,
		Page:     req.Page,
		PageSize: req.PageSize,
		OrderBy:  req.OrderBy,
		Order:    req.Order,
	}

	result, err := yangfenBusiness.YangfenBusiness.QueryTransactions(ctx, query)
	if err != nil {
		return nil, err
	}

	return &yangfenCs.TransactionListResponse{
		List:       convertTransactions(result.List),
		Total:      result.Total,
		Page:       result.Page,
		PageSize:   result.PageSize,
		TotalPages: result.TotalPages,
	}, nil
}

func convertTransactions(transactions []*yangfenModel.Transaction) []yangfenCs.TransactionRecord {
	result := make([]yangfenCs.TransactionRecord, 0, len(transactions))
	for _, t := range transactions {
		result = append(result, yangfenCs.TransactionRecord{
			Id:          t.Id,
			Uid:         t.Uid,
			Type:        t.Type,
			Amount:      t.Amount,
			Balance:     t.Balance,
			Description: t.Description,
			CreatedAt:   t.CreatedAt,
		})
	}
	return result
}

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
