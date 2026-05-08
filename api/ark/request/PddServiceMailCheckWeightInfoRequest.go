package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddServiceMailCheckWeightInfoRequest struct {
	pop.BaseRequest
	Request *PddServiceMailCheckWeightInfoRequestRequest `json:"request,omitempty"`
}

func (r *PddServiceMailCheckWeightInfoRequest) GetType() string { return "pdd.service.mail.check.weight.info" }

func (r *PddServiceMailCheckWeightInfoRequest) GetPlatform() int { return 1 }

func (r *PddServiceMailCheckWeightInfoRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "request", r.Request)
	return m
}

type PddServiceMailCheckWeightInfoRequestRequest struct {
	CenterWeight *int `json:"centerWeight,omitempty"`
	CheckWeight *int `json:"checkWeight,omitempty"`
	ExpressCode *string `json:"expressCode,omitempty"`
	IsUseVolumetric *bool `json:"isUseVolumetric,omitempty"`
	MailNo *string `json:"mailNo,omitempty"`
	Volume *int `json:"volume,omitempty"`
}
