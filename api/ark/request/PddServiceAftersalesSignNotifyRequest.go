package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddServiceAftersalesSignNotifyRequest struct {
	pop.BaseRequest
	Request *PddServiceAftersalesSignNotifyRequestRequest `json:"request,omitempty"`
}

func (r *PddServiceAftersalesSignNotifyRequest) GetType() string { return "pdd.service.aftersales.sign.notify" }

func (r *PddServiceAftersalesSignNotifyRequest) GetPlatform() int { return 1 }

func (r *PddServiceAftersalesSignNotifyRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "request", r.Request)
	return m
}

type PddServiceAftersalesSignNotifyRequestRequest struct {
	Attributes *string `json:"attributes,omitempty"`
	MallId *int64 `json:"mallId,omitempty"`
	ServType *string `json:"servType,omitempty"`
	SignOrderSn *string `json:"signOrderSn,omitempty"`
	VerifyInfo *string `json:"verifyInfo,omitempty"`
	VerifyStatus *string `json:"verifyStatus,omitempty"`
}
