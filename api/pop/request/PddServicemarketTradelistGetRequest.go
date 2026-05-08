package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddServicemarketTradelistGetRequest struct {
	pop.BaseRequest
	BeginTime *int `json:"begin_time,omitempty"`
	EndTime *int `json:"end_time,omitempty"`
	GroupType *int `json:"group_type,omitempty"`
	Page *int `json:"page,omitempty"`
	PageSize *int `json:"page_size,omitempty"`
	ServiceOrderSn *string `json:"service_order_sn,omitempty"`
}

func (r *PddServicemarketTradelistGetRequest) GetType() string { return "pdd.servicemarket.tradelist.get" }

func (r *PddServicemarketTradelistGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "begin_time", r.BeginTime)
	pop.SetParam(m, "end_time", r.EndTime)
	pop.SetParam(m, "group_type", r.GroupType)
	pop.SetParam(m, "page", r.Page)
	pop.SetParam(m, "page_size", r.PageSize)
	pop.SetParam(m, "service_order_sn", r.ServiceOrderSn)
	return m
}
