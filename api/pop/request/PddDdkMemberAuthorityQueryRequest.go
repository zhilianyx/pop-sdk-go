package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddDdkMemberAuthorityQueryRequest struct {
	pop.BaseRequest
	CustomParameters *string `json:"custom_parameters,omitempty"`
	Pid *string `json:"pid,omitempty"`
}

func (r *PddDdkMemberAuthorityQueryRequest) GetType() string { return "pdd.ddk.member.authority.query" }

func (r *PddDdkMemberAuthorityQueryRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "custom_parameters", r.CustomParameters)
	pop.SetParam(m, "pid", r.Pid)
	return m
}
