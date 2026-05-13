package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddOrderNumberListIncrementGetRequest struct {
	pop.BaseRequest
	EndUpdatedAt *int64 `json:"end_updated_at,omitempty"`
	IsLuckyFlag *int `json:"is_lucky_flag,omitempty"`
	OrderStatus *int `json:"order_status,omitempty"`
	Page *int `json:"page,omitempty"`
	PageSize *int `json:"page_size,omitempty"`
	RefundStatus *int `json:"refund_status,omitempty"`
	StartUpdatedAt *int64 `json:"start_updated_at,omitempty"`
	TradeType *int `json:"trade_type,omitempty"`
	UseHasNext *bool `json:"use_has_next,omitempty"`
}

func (r *PddOrderNumberListIncrementGetRequest) GetType() string { return "pdd.order.number.list.increment.get" }

func (r *PddOrderNumberListIncrementGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "end_updated_at", r.EndUpdatedAt)
	pop.SetParam(m, "is_lucky_flag", r.IsLuckyFlag)
	pop.SetParam(m, "order_status", r.OrderStatus)
	pop.SetParam(m, "page", r.Page)
	pop.SetParam(m, "page_size", r.PageSize)
	pop.SetParam(m, "refund_status", r.RefundStatus)
	pop.SetParam(m, "start_updated_at", r.StartUpdatedAt)
	pop.SetParam(m, "trade_type", r.TradeType)
	pop.SetParam(m, "use_has_next", r.UseHasNext)
	return m
}
