package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddOrderSubmallInformationGetRequest struct {
	pop.BaseRequest
	OrderSn *string `json:"order_sn,omitempty"`
}

func (r *PddOrderSubmallInformationGetRequest) GetType() string { return "pdd.order.submall.information.get" }

func (r *PddOrderSubmallInformationGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "order_sn", r.OrderSn)
	return m
}
