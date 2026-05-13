package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddOrderVirtualInformationGetRequest struct {
	pop.BaseRequest
	OrderSn *string `json:"order_sn,omitempty"`
}

func (r *PddOrderVirtualInformationGetRequest) GetType() string { return "pdd.order.virtual.information.get" }

func (r *PddOrderVirtualInformationGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "order_sn", r.OrderSn)
	return m
}
