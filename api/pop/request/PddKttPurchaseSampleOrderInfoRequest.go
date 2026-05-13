package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddKttPurchaseSampleOrderInfoRequest struct {
	pop.BaseRequest
	Request *PddKttPurchaseSampleOrderInfoRequestRequest `json:"request,omitempty"`
}

func (r *PddKttPurchaseSampleOrderInfoRequest) GetType() string { return "pdd.ktt.purchase.sample.order.info" }

func (r *PddKttPurchaseSampleOrderInfoRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "request", r.Request)
	return m
}

type PddKttPurchaseSampleOrderInfoRequestRequest struct {
	OrderSn *string `json:"order_sn,omitempty"`
}
