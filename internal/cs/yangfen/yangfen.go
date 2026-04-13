// Package yangfen 氧分系统控制器层数据结构定义
package yangfen

// BaseRequest 基础请求
type BaseRequest struct {
	Uid string `json:"uid" form:"uid"`
}

// BalanceResponse 余额响应
type BalanceResponse struct {
	Uid     string `json:"uid"`
	Balance int    `json:"balance"`
}

// RechargeRequest 充值请求
type RechargeRequest struct {
	BaseRequest
	Amount    int   `json:"amount" form:"amount"`
	ExpireSec int64 `json:"expire_sec" form:"expire_sec"`
}

// ConsumeRequest 消费请求
type ConsumeRequest struct {
	BaseRequest
	Amount int `json:"amount" form:"amount"`
}

// TransferRequest 转账请求
type TransferRequest struct {
	BaseRequest
	ToUid  string `json:"toUid" form:"toUid"`
	Amount int    `json:"amount" form:"amount"`
}

// RefundRequest 退款请求
type RefundRequest struct {
	BaseRequest
	TransactionId string `json:"transactionId" form:"transactionId"`
}

// TransactionRecord 交易记录
type TransactionRecord struct {
	Id          string `json:"id"`
	Uid         string `json:"uid"`
	Type        string `json:"type"`
	Amount      int    `json:"amount"`
	Balance     int    `json:"balance"`
	Description string `json:"description"`
	CreatedAt   int64  `json:"createdAt"`
}

// TransactionListResponse 交易记录列表响应（旧接口兼容）
type TransactionListResponse struct {
	List  []TransactionRecord `json:"list"`
	Total int                 `json:"total"`
}

// TransactionListRequest 交易记录列表查询请求（新接口）
type TransactionListRequest struct {
	BaseRequest
	Page     int    `json:"page" form:"page"`           // 页码，从1开始
	PageSize int    `json:"pageSize" form:"pageSize"`   // 每页条数，默认10
	Type     string `json:"type" form:"type"`           // 交易类型筛选，可选
	OrderBy  string `json:"orderBy" form:"orderBy"`     // 排序字段，默认createdAt
	Order    string `json:"order" form:"order"`         // 排序方向，asc/desc，默认desc
}

// TransactionListResponseV2 交易记录列表响应（新接口，支持分页信息）
type TransactionListResponseV2 struct {
	List       []TransactionRecord `json:"list"`
	Total      int                 `json:"total"`
	Page       int                 `json:"page"`
	PageSize   int                 `json:"pageSize"`
	TotalPages int                 `json:"totalPages"`
}

// CommonResponse 通用响应
type CommonResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}
