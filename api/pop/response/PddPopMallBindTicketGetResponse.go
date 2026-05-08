package response

import "github.com/gavin5210/pop-sdk-go/pop"

type PddPopMallBindTicketGetResponse struct {
	pop.PopBaseResponse
	Response *PddPopMallBindTicketGetResponseResponse `json:"response,omitempty"`
}

type PddPopMallBindTicketGetResponseResponse struct {
	Ticket *string `json:"ticket,omitempty"`
}
