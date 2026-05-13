package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddLogisticsTicketGetRequest struct {
	pop.BaseRequest
	EndUpdatedAt *int64 `json:"end_updated_at,omitempty"`
	Page *int `json:"page,omitempty"`
	PageSize *int `json:"page_size,omitempty"`
	StartUpdatedAt *int64 `json:"start_updated_at,omitempty"`
}

func (r *PddLogisticsTicketGetRequest) GetType() string { return "pdd.logistics.ticket.get" }

func (r *PddLogisticsTicketGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "end_updated_at", r.EndUpdatedAt)
	pop.SetParam(m, "page", r.Page)
	pop.SetParam(m, "page_size", r.PageSize)
	pop.SetParam(m, "start_updated_at", r.StartUpdatedAt)
	return m
}
