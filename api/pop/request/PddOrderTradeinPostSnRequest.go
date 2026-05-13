package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddOrderTradeinPostSnRequest struct {
	pop.BaseRequest
	Request *PddOrderTradeinPostSnRequestRequest `json:"request,omitempty"`
}

func (r *PddOrderTradeinPostSnRequest) GetType() string { return "pdd.order.tradein.post.sn" }

func (r *PddOrderTradeinPostSnRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "request", r.Request)
	return m
}

type PddOrderTradeinPostSnRequestRequest struct {
	OrderSn *string `json:"order_sn,omitempty"`
	Sn *string `json:"sn,omitempty"`
}
