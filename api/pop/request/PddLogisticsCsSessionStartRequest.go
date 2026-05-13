package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddLogisticsCsSessionStartRequest struct {
	pop.BaseRequest
	SessionId *string `json:"session_id,omitempty"`
	WpSessionId *string `json:"wp_session_id,omitempty"`
	ActionTime *string `json:"action_time,omitempty"`
	BizType *int `json:"biz_type,omitempty"`
	DealerId *string `json:"dealer_id,omitempty"`
	QueueId *string `json:"queue_id,omitempty"`
	QueueName *string `json:"queue_name,omitempty"`
	QueueIndex *int `json:"queue_index,omitempty"`
	ExceptionCode *int `json:"exception_code,omitempty"`
	ExceptionMsg *string `json:"exception_msg,omitempty"`
	QueueAddress *string `json:"queue_address,omitempty"`
}

func (r *PddLogisticsCsSessionStartRequest) GetType() string { return "pdd.logistics.cs.session.start" }

func (r *PddLogisticsCsSessionStartRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "session_id", r.SessionId)
	pop.SetParam(m, "wp_session_id", r.WpSessionId)
	pop.SetParam(m, "action_time", r.ActionTime)
	pop.SetParam(m, "biz_type", r.BizType)
	pop.SetParam(m, "dealer_id", r.DealerId)
	pop.SetParam(m, "queue_id", r.QueueId)
	pop.SetParam(m, "queue_name", r.QueueName)
	pop.SetParam(m, "queue_index", r.QueueIndex)
	pop.SetParam(m, "exception_code", r.ExceptionCode)
	pop.SetParam(m, "exception_msg", r.ExceptionMsg)
	pop.SetParam(m, "queue_address", r.QueueAddress)
	return m
}
