package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddKttAfterSalesIncrementListRequest struct {
	pop.BaseRequest
	EndUpdatedAt *int64 `json:"end_updated_at,omitempty"`
	PageNumber *int `json:"page_number,omitempty"`
	PageSize *int `json:"page_size,omitempty"`
	QueryType *int `json:"query_type,omitempty"`
	StartUpdatedAt *int64 `json:"start_updated_at,omitempty"`
}

func (r *PddKttAfterSalesIncrementListRequest) GetType() string { return "pdd.ktt.after.sales.increment.list" }

func (r *PddKttAfterSalesIncrementListRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "end_updated_at", r.EndUpdatedAt)
	pop.SetParam(m, "page_number", r.PageNumber)
	pop.SetParam(m, "page_size", r.PageSize)
	pop.SetParam(m, "query_type", r.QueryType)
	pop.SetParam(m, "start_updated_at", r.StartUpdatedAt)
	return m
}
