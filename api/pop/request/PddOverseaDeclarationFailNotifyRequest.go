package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddOverseaDeclarationFailNotifyRequest struct {
	pop.BaseRequest
	FailReason *int `json:"fail_reason,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
}

func (r *PddOverseaDeclarationFailNotifyRequest) GetType() string { return "pdd.oversea.declaration.fail.notify" }

func (r *PddOverseaDeclarationFailNotifyRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "fail_reason", r.FailReason)
	pop.SetParam(m, "order_sn", r.OrderSn)
	return m
}
