package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddRefundStatusCheckRequest struct {
	pop.BaseRequest
	OrderSns *string `json:"order_sns,omitempty"`
}

func (r *PddRefundStatusCheckRequest) GetType() string { return "pdd.refund.status.check" }

func (r *PddRefundStatusCheckRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "order_sns", r.OrderSns)
	return m
}
