package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddLogisticsTicketProblemTypeGetRequest struct {
	pop.BaseRequest
}

func (r *PddLogisticsTicketProblemTypeGetRequest) GetType() string { return "pdd.logistics.ticket.problem.type.get" }

func (r *PddLogisticsTicketProblemTypeGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	return m
}
