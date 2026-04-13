// Package yangfen 定义氧分系统的请求和响应数据结构
package yangfen

type BaseRequest struct {
	Uid string `json:"uid" form:"uid"`
}

type BalanceResponse struct {
	Uid     string `json:"uid"`
	Balance int    `json:"balance"`
}

type RechargeRequest struct {
	BaseRequest
	Amount    int   `json:"amount" form:"amount"`
	ExpireSec int64 `json:"expire_sec" form:"expire_sec"`
}

type ConsumeRequest struct {
	BaseRequest
	Amount int `json:"amount" form:"amount"`
}

type TransferRequest struct {
	BaseRequest
	ToUid  string `json:"toUid" form:"toUid"`
	Amount int    `json:"amount" form:"amount"`
}

type RefundRequest struct {
	BaseRequest
	TransactionId string `json:"transactionId" form:"transactionId"`
}

type TransactionListRequest struct {
	BaseRequest
	Type     string `json:"type" form:"type"`
	Page     int    `json:"page" form:"page"`
	PageSize int    `json:"pageSize" form:"pageSize"`
	OrderBy  string `json:"orderBy" form:"orderBy"`
	Order    string `json:"order" form:"order"`
}

type TransactionRecord struct {
	Id          string `json:"id"`
	Uid         string `json:"uid"`
	Type        string `json:"type"`
	Amount      int    `json:"amount"`
	Balance     int    `json:"balance"`
	Description string `json:"description"`
	CreatedAt   int64  `json:"createdAt"`
}

type TransactionListResponse struct {
	List       []TransactionRecord `json:"list"`
	Total      int                 `json:"total"`
	Page       int                 `json:"page"`
	PageSize   int                 `json:"pageSize"`
	TotalPages int                 `json:"totalPages"`
}

type CommonResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}
