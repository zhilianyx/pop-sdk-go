package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddServiceAftersalesVerifyCheckRequest struct {
	pop.BaseRequest
	Request *PddServiceAftersalesVerifyCheckRequestRequest `json:"request,omitempty"`
}

func (r *PddServiceAftersalesVerifyCheckRequest) GetType() string { return "pdd.service.aftersales.verify.check" }

func (r *PddServiceAftersalesVerifyCheckRequest) GetPlatform() int { return 1 }

func (r *PddServiceAftersalesVerifyCheckRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "request", r.Request)
	return m
}

type PddServiceAftersalesVerifyCheckRequestRequest struct {
	Attributes *string `json:"attributes,omitempty"`
	ExecuteTime *string `json:"executeTime,omitempty"`
	ServOrderSn *string `json:"servOrderSn,omitempty"`
	VerifyCode *string `json:"verifyCode,omitempty"`
}
