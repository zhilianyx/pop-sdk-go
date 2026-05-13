package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddMallTicketDetailRequest struct {
	pop.BaseRequest
	TicketId *string `json:"ticket_id,omitempty"`
}

func (r *PddMallTicketDetailRequest) GetType() string { return "pdd.mall.ticket.detail" }

func (r *PddMallTicketDetailRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "ticket_id", r.TicketId)
	return m
}
