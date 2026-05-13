package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddWaybillCancelRequest struct {
	pop.BaseRequest
	WaybillCode *string `json:"waybill_code,omitempty"`
	WpCode *string `json:"wp_code,omitempty"`
}

func (r *PddWaybillCancelRequest) GetType() string { return "pdd.waybill.cancel" }

func (r *PddWaybillCancelRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "waybill_code", r.WaybillCode)
	pop.SetParam(m, "wp_code", r.WpCode)
	return m
}
