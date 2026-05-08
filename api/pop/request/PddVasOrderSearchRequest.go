package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddVasOrderSearchRequest struct {
	pop.BaseRequest
	CreateTimeEnd *int64 `json:"create_time_end,omitempty"`
	CreateTimeStart *int64 `json:"create_time_start,omitempty"`
	MallId *int64 `json:"mall_id,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
	OrderStatus *int `json:"order_status,omitempty"`
	Page *int `json:"page,omitempty"`
	PageSize *int `json:"page_size,omitempty"`
	PayTimeEnd *int64 `json:"pay_time_end,omitempty"`
	PayTimeStart *int64 `json:"pay_time_start,omitempty"`
	SkuId *int64 `json:"sku_id,omitempty"`
	RefundStatus *int `json:"refund_status,omitempty"`
}

func (r *PddVasOrderSearchRequest) GetType() string { return "pdd.vas.order.search" }

func (r *PddVasOrderSearchRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "create_time_end", r.CreateTimeEnd)
	pop.SetParam(m, "create_time_start", r.CreateTimeStart)
	pop.SetParam(m, "mall_id", r.MallId)
	pop.SetParam(m, "order_sn", r.OrderSn)
	pop.SetParam(m, "order_status", r.OrderStatus)
	pop.SetParam(m, "page", r.Page)
	pop.SetParam(m, "page_size", r.PageSize)
	pop.SetParam(m, "pay_time_end", r.PayTimeEnd)
	pop.SetParam(m, "pay_time_start", r.PayTimeStart)
	pop.SetParam(m, "sku_id", r.SkuId)
	pop.SetParam(m, "refund_status", r.RefundStatus)
	return m
}
