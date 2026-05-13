package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddOrderSpecificOrderInformationGetRequest struct {
	pop.BaseRequest
	OrderSn *string `json:"order_sn,omitempty"`
}

func (r *PddOrderSpecificOrderInformationGetRequest) GetType() string { return "pdd.order.specific.order.information.get" }

func (r *PddOrderSpecificOrderInformationGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "order_sn", r.OrderSn)
	return m
}
