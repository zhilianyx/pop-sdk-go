package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddPmcUserPermitRequest struct {
	pop.BaseRequest
	Topics *string `json:"topics,omitempty"`
}

func (r *PddPmcUserPermitRequest) GetType() string { return "pdd.pmc.user.permit" }

func (r *PddPmcUserPermitRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "topics", r.Topics)
	return m
}
