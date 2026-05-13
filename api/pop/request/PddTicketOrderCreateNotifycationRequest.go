package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddTicketOrderCreateNotifycationRequest struct {
	pop.BaseRequest
	CodeType *int `json:"code_type,omitempty"`
	FailedCode *int `json:"failed_code,omitempty"`
	FailedReason *string `json:"failed_reason,omitempty"`
	OrderNo *string `json:"order_no,omitempty"`
	OutOrderSn *string `json:"out_order_sn,omitempty"`
	Status *int `json:"status,omitempty"`
	Tickets []PddTicketOrderCreateNotifycationRequestTicketsItem `json:"tickets,omitempty"`
	TicketType *int `json:"ticket_type,omitempty"`
}

func (r *PddTicketOrderCreateNotifycationRequest) GetType() string { return "pdd.ticket.order.create.notifycation" }

func (r *PddTicketOrderCreateNotifycationRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "code_type", r.CodeType)
	pop.SetParam(m, "failed_code", r.FailedCode)
	pop.SetParam(m, "failed_reason", r.FailedReason)
	pop.SetParam(m, "order_no", r.OrderNo)
	pop.SetParam(m, "out_order_sn", r.OutOrderSn)
	pop.SetParam(m, "status", r.Status)
	pop.SetParam(m, "tickets", r.Tickets)
	pop.SetParam(m, "ticket_type", r.TicketType)
	return m
}

type PddTicketOrderCreateNotifycationRequestTicketsItem struct {
	Additional *string `json:"additional,omitempty"`
	Code *string `json:"code,omitempty"`
	File *string `json:"file,omitempty"`
	Url *string `json:"url,omitempty"`
}
