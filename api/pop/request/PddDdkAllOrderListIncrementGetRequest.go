package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddDdkAllOrderListIncrementGetRequest struct {
	pop.BaseRequest
	EndUpdateTime *int64 `json:"end_update_time,omitempty"`
	Page *int `json:"page,omitempty"`
	PageSize *int `json:"page_size,omitempty"`
	QueryOrderType *int `json:"query_order_type,omitempty"`
	StartUpdateTime *int64 `json:"start_update_time,omitempty"`
}

func (r *PddDdkAllOrderListIncrementGetRequest) GetType() string { return "pdd.ddk.all.order.list.increment.get" }

func (r *PddDdkAllOrderListIncrementGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "end_update_time", r.EndUpdateTime)
	pop.SetParam(m, "page", r.Page)
	pop.SetParam(m, "page_size", r.PageSize)
	pop.SetParam(m, "query_order_type", r.QueryOrderType)
	pop.SetParam(m, "start_update_time", r.StartUpdateTime)
	return m
}
