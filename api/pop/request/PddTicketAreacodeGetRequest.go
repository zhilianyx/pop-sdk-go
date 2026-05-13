package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddTicketAreacodeGetRequest struct {
	pop.BaseRequest
}

func (r *PddTicketAreacodeGetRequest) GetType() string { return "pdd.ticket.areacode.get" }

func (r *PddTicketAreacodeGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	return m
}
