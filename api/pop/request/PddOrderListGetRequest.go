package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddOrderListGetRequest struct {
	pop.BaseRequest
	EndConfirmAt *int64 `json:"end_confirm_at,omitempty"`
	OrderStatus *int `json:"order_status,omitempty"`
	Page *int `json:"page,omitempty"`
	PageSize *int `json:"page_size,omitempty"`
	RefundStatus *int `json:"refund_status,omitempty"`
	StartConfirmAt *int64 `json:"start_confirm_at,omitempty"`
	TradeType *int `json:"trade_type,omitempty"`
	UseHasNext *bool `json:"use_has_next,omitempty"`
}

func (r *PddOrderListGetRequest) GetType() string { return "pdd.order.list.get" }

func (r *PddOrderListGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "end_confirm_at", r.EndConfirmAt)
	pop.SetParam(m, "order_status", r.OrderStatus)
	pop.SetParam(m, "page", r.Page)
	pop.SetParam(m, "page_size", r.PageSize)
	pop.SetParam(m, "refund_status", r.RefundStatus)
	pop.SetParam(m, "start_confirm_at", r.StartConfirmAt)
	pop.SetParam(m, "trade_type", r.TradeType)
	pop.SetParam(m, "use_has_next", r.UseHasNext)
	return m
}
