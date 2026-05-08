package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddOrderStatusGetRequest struct {
	pop.BaseRequest
	OrderSns *string `json:"order_sns,omitempty"`
}

func (r *PddOrderStatusGetRequest) GetType() string { return "pdd.order.status.get" }

func (r *PddOrderStatusGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "order_sns", r.OrderSns)
	return m
}
