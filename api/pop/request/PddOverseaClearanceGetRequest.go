package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddOverseaClearanceGetRequest struct {
	pop.BaseRequest
	OrderSn *string `json:"order_sn,omitempty"`
	NeedImage *bool `json:"need_image,omitempty"`
}

func (r *PddOverseaClearanceGetRequest) GetType() string { return "pdd.oversea.clearance.get" }

func (r *PddOverseaClearanceGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "order_sn", r.OrderSn)
	pop.SetParam(m, "need_image", r.NeedImage)
	return m
}
