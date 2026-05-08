package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddDdkOauthOrderDetailGetRequest struct {
	pop.BaseRequest
	OrderSn *string `json:"order_sn,omitempty"`
	QueryOrderType *int `json:"query_order_type,omitempty"`
}

func (r *PddDdkOauthOrderDetailGetRequest) GetType() string { return "pdd.ddk.oauth.order.detail.get" }

func (r *PddDdkOauthOrderDetailGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "order_sn", r.OrderSn)
	pop.SetParam(m, "query_order_type", r.QueryOrderType)
	return m
}
