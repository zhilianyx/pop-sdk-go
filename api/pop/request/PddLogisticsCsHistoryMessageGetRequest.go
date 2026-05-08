package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddLogisticsCsHistoryMessageGetRequest struct {
	pop.BaseRequest
	SessionId *string `json:"session_id,omitempty"`
}

func (r *PddLogisticsCsHistoryMessageGetRequest) GetType() string { return "pdd.logistics.cs.history.message.get" }

func (r *PddLogisticsCsHistoryMessageGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "session_id", r.SessionId)
	return m
}
