package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddCloudSecurityEventTrackingLoginRequest struct {
	pop.BaseRequest
	LoginMessage *string `json:"loginMessage,omitempty"`
	LoginResult *bool `json:"loginResult,omitempty"`
	MallIdList []*int64 `json:"mallIdList,omitempty"`
	Pati *string `json:"pati,omitempty"`
	Timestamp *int64 `json:"timestamp,omitempty"`
	UserId *string `json:"userId,omitempty"`
	UserIp *string `json:"userIp,omitempty"`
}

func (r *PddCloudSecurityEventTrackingLoginRequest) GetType() string { return "pdd.cloud.security.event.tracking.login" }

func (r *PddCloudSecurityEventTrackingLoginRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "loginMessage", r.LoginMessage)
	pop.SetParam(m, "loginResult", r.LoginResult)
	pop.SetParam(m, "mallIdList", r.MallIdList)
	pop.SetParam(m, "pati", r.Pati)
	pop.SetParam(m, "timestamp", r.Timestamp)
	pop.SetParam(m, "userId", r.UserId)
	pop.SetParam(m, "userIp", r.UserIp)
	return m
}
