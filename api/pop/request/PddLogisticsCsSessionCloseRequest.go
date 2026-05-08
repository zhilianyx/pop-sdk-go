package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddLogisticsCsSessionCloseRequest struct {
	pop.BaseRequest
	SessionId *string `json:"session_id,omitempty"`
	WpSessionId *string `json:"wp_session_id,omitempty"`
	ActionTime *string `json:"action_time,omitempty"`
}

func (r *PddLogisticsCsSessionCloseRequest) GetType() string { return "pdd.logistics.cs.session.close" }

func (r *PddLogisticsCsSessionCloseRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "session_id", r.SessionId)
	pop.SetParam(m, "wp_session_id", r.WpSessionId)
	pop.SetParam(m, "action_time", r.ActionTime)
	return m
}
