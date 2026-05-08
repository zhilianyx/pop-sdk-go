package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddDdkPidMediaidBindRequest struct {
	pop.BaseRequest
	MediaId *int64 `json:"media_id,omitempty"`
	PidList []*string `json:"pid_list,omitempty"`
}

func (r *PddDdkPidMediaidBindRequest) GetType() string { return "pdd.ddk.pid.mediaid.bind" }

func (r *PddDdkPidMediaidBindRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "media_id", r.MediaId)
	pop.SetParam(m, "pid_list", r.PidList)
	return m
}
