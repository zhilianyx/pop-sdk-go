package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddDdkOauthMemberAuthorityQueryRequest struct {
	pop.BaseRequest
	Pid *string `json:"pid,omitempty"`
	CustomParameters *string `json:"custom_parameters,omitempty"`
}

func (r *PddDdkOauthMemberAuthorityQueryRequest) GetType() string { return "pdd.ddk.oauth.member.authority.query" }

func (r *PddDdkOauthMemberAuthorityQueryRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "pid", r.Pid)
	pop.SetParam(m, "custom_parameters", r.CustomParameters)
	return m
}
