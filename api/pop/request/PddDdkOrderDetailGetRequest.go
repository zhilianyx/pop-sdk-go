package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddDdkOrderDetailGetRequest struct {
	pop.BaseRequest
	OrderSn *string `json:"order_sn,omitempty"`
	QueryOrderType *int `json:"query_order_type,omitempty"`
}

func (r *PddDdkOrderDetailGetRequest) GetType() string { return "pdd.ddk.order.detail.get" }

func (r *PddDdkOrderDetailGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "order_sn", r.OrderSn)
	pop.SetParam(m, "query_order_type", r.QueryOrderType)
	return m
}
