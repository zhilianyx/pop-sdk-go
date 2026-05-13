package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddOrderInformationGetRequest struct {
	pop.BaseRequest
	OrderSn *string `json:"order_sn,omitempty"`
}

func (r *PddOrderInformationGetRequest) GetType() string { return "pdd.order.information.get" }

func (r *PddOrderInformationGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "order_sn", r.OrderSn)
	return m
}
