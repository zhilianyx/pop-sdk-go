package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddKttOrderRefundGetRequest struct {
	pop.BaseRequest
	OrderSn *string `json:"order_sn,omitempty"`
	PageNumber *int `json:"page_number,omitempty"`
	PageSize *int `json:"page_size,omitempty"`
}

func (r *PddKttOrderRefundGetRequest) GetType() string { return "pdd.ktt.order.refund.get" }

func (r *PddKttOrderRefundGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "order_sn", r.OrderSn)
	pop.SetParam(m, "page_number", r.PageNumber)
	pop.SetParam(m, "page_size", r.PageSize)
	return m
}
