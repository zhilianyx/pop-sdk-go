package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddOrderSearchOrderRequest struct {
	pop.BaseRequest
	EndCreatedAt *int64 `json:"end_created_at,omitempty"`
	ReceiverName *string `json:"receiver_name,omitempty"`
	ReceiverPhone *string `json:"receiver_phone,omitempty"`
	StartCreatedAt *int64 `json:"start_created_at,omitempty"`
	VirtualMobile *string `json:"virtual_mobile,omitempty"`
	ExtNumber *string `json:"ext_number,omitempty"`
}

func (r *PddOrderSearchOrderRequest) GetType() string { return "pdd.order.search.order" }

func (r *PddOrderSearchOrderRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "end_created_at", r.EndCreatedAt)
	pop.SetParam(m, "receiver_name", r.ReceiverName)
	pop.SetParam(m, "receiver_phone", r.ReceiverPhone)
	pop.SetParam(m, "start_created_at", r.StartCreatedAt)
	pop.SetParam(m, "virtual_mobile", r.VirtualMobile)
	pop.SetParam(m, "ext_number", r.ExtNumber)
	return m
}
