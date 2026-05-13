package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddMallTicketListRequest struct {
	pop.BaseRequest
	CreateEndTime *int `json:"create_end_time,omitempty"`
	CreateStartTime *int `json:"create_start_time,omitempty"`
	PageNum *int `json:"page_num,omitempty"`
	PageSize *int `json:"page_size,omitempty"`
	Progress *int `json:"progress,omitempty"`
}

func (r *PddMallTicketListRequest) GetType() string { return "pdd.mall.ticket.list" }

func (r *PddMallTicketListRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "create_end_time", r.CreateEndTime)
	pop.SetParam(m, "create_start_time", r.CreateStartTime)
	pop.SetParam(m, "page_num", r.PageNum)
	pop.SetParam(m, "page_size", r.PageSize)
	pop.SetParam(m, "progress", r.Progress)
	return m
}
