package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddLogisticsCsMessageSendRequest struct {
	pop.BaseRequest
	SessionId *string `json:"session_id,omitempty"`
	WpSessionId *string `json:"wp_session_id,omitempty"`
	ActionTime *string `json:"action_time,omitempty"`
	MessageType *int `json:"message_type,omitempty"`
	Text *string `json:"text,omitempty"`
	Attach *string `json:"attach,omitempty"`
	Preview *string `json:"preview,omitempty"`
}

func (r *PddLogisticsCsMessageSendRequest) GetType() string { return "pdd.logistics.cs.message.send" }

func (r *PddLogisticsCsMessageSendRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "session_id", r.SessionId)
	pop.SetParam(m, "wp_session_id", r.WpSessionId)
	pop.SetParam(m, "action_time", r.ActionTime)
	pop.SetParam(m, "message_type", r.MessageType)
	pop.SetParam(m, "text", r.Text)
	pop.SetParam(m, "attach", r.Attach)
	pop.SetParam(m, "preview", r.Preview)
	return m
}
