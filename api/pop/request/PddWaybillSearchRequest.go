package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddWaybillSearchRequest struct {
	pop.BaseRequest
	WpCode *string `json:"wp_code,omitempty"`
}

func (r *PddWaybillSearchRequest) GetType() string { return "pdd.waybill.search" }

func (r *PddWaybillSearchRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "wp_code", r.WpCode)
	return m
}
