package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddServicemarketSettlementbillGetRequest struct {
	pop.BaseRequest
	Page *int `json:"page,omitempty"`
	PageSize *int `json:"page_size,omitempty"`
	ServiceOrderSn *string `json:"service_order_sn,omitempty"`
	SettleMonth *string `json:"settle_month,omitempty"`
}

func (r *PddServicemarketSettlementbillGetRequest) GetType() string { return "pdd.servicemarket.settlementbill.get" }

func (r *PddServicemarketSettlementbillGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "page", r.Page)
	pop.SetParam(m, "page_size", r.PageSize)
	pop.SetParam(m, "service_order_sn", r.ServiceOrderSn)
	pop.SetParam(m, "settle_month", r.SettleMonth)
	return m
}
