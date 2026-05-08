package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddServiceAftersalesPhoneQueryRequest struct {
	pop.BaseRequest
	Request *PddServiceAftersalesPhoneQueryRequestRequest `json:"request,omitempty"`
}

func (r *PddServiceAftersalesPhoneQueryRequest) GetType() string { return "pdd.service.aftersales.phone.query" }

func (r *PddServiceAftersalesPhoneQueryRequest) GetPlatform() int { return 1 }

func (r *PddServiceAftersalesPhoneQueryRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "request", r.Request)
	return m
}

type PddServiceAftersalesPhoneQueryRequestRequest struct {
	ServOrderSn *string `json:"servOrderSn,omitempty"`
}
