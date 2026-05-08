package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddMallTicketNotifyRequest struct {
	pop.BaseRequest
	Content *string `json:"content,omitempty"`
	SynToUser *bool `json:"syn_to_user,omitempty"`
	TicketId *string `json:"ticket_id,omitempty"`
}

func (r *PddMallTicketNotifyRequest) GetType() string { return "pdd.mall.ticket.notify" }

func (r *PddMallTicketNotifyRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "content", r.Content)
	pop.SetParam(m, "syn_to_user", r.SynToUser)
	pop.SetParam(m, "ticket_id", r.TicketId)
	return m
}
