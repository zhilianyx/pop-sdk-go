package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddDdkOauthPidMediaidBindRequest struct {
	pop.BaseRequest
	MediaId *int64 `json:"media_id,omitempty"`
	PidList []*string `json:"pid_list,omitempty"`
}

func (r *PddDdkOauthPidMediaidBindRequest) GetType() string { return "pdd.ddk.oauth.pid.mediaid.bind" }

func (r *PddDdkOauthPidMediaidBindRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "media_id", r.MediaId)
	pop.SetParam(m, "pid_list", r.PidList)
	return m
}
