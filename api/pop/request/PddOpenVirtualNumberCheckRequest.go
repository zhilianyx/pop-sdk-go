package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddOpenVirtualNumberCheckRequest struct {
	pop.BaseRequest
	IdentifyNumber *string `json:"identify_number,omitempty"`
	OrderSn *string `json:"order_sn,omitempty"`
	VirtualNumber *string `json:"virtual_number,omitempty"`
}

func (r *PddOpenVirtualNumberCheckRequest) GetType() string { return "pdd.open.virtual.number.check" }

func (r *PddOpenVirtualNumberCheckRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "identify_number", r.IdentifyNumber)
	pop.SetParam(m, "order_sn", r.OrderSn)
	pop.SetParam(m, "virtual_number", r.VirtualNumber)
	return m
}
