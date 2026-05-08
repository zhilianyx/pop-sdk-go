package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddTrainCallbackMessageVerifyRequest struct {
	pop.BaseRequest
	Code *int `json:"code,omitempty"`
	CrhAccount *string `json:"crh_account,omitempty"`
	Message *string `json:"message,omitempty"`
}

func (r *PddTrainCallbackMessageVerifyRequest) GetType() string { return "pdd.train.callback.message.verify" }

func (r *PddTrainCallbackMessageVerifyRequest) GetPlatform() int { return 1 }

func (r *PddTrainCallbackMessageVerifyRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "code", r.Code)
	pop.SetParam(m, "crh_account", r.CrhAccount)
	pop.SetParam(m, "message", r.Message)
	return m
}
