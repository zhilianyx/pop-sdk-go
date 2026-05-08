package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddKttOrderGetRequest struct {
	pop.BaseRequest
	OrderSn *string `json:"order_sn,omitempty"`
}

func (r *PddKttOrderGetRequest) GetType() string { return "pdd.ktt.order.get" }

func (r *PddKttOrderGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "order_sn", r.OrderSn)
	return m
}
