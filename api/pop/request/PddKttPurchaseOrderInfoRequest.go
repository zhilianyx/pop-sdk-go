package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddKttPurchaseOrderInfoRequest struct {
	pop.BaseRequest
	OrderSn *string `json:"order_sn,omitempty"`
}

func (r *PddKttPurchaseOrderInfoRequest) GetType() string { return "pdd.ktt.purchase.order.info" }

func (r *PddKttPurchaseOrderInfoRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "order_sn", r.OrderSn)
	return m
}
