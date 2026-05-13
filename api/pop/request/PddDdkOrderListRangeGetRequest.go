package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddDdkOrderListRangeGetRequest struct {
	pop.BaseRequest
	CashGiftOrder *bool `json:"cash_gift_order,omitempty"`
	EndTime *string `json:"end_time,omitempty"`
	LastOrderId *string `json:"last_order_id,omitempty"`
	PageSize *int `json:"page_size,omitempty"`
	QueryOrderType *int `json:"query_order_type,omitempty"`
	StartTime *string `json:"start_time,omitempty"`
}

func (r *PddDdkOrderListRangeGetRequest) GetType() string { return "pdd.ddk.order.list.range.get" }

func (r *PddDdkOrderListRangeGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "cash_gift_order", r.CashGiftOrder)
	pop.SetParam(m, "end_time", r.EndTime)
	pop.SetParam(m, "last_order_id", r.LastOrderId)
	pop.SetParam(m, "page_size", r.PageSize)
	pop.SetParam(m, "query_order_type", r.QueryOrderType)
	pop.SetParam(m, "start_time", r.StartTime)
	return m
}
