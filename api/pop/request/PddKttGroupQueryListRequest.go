package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddKttGroupQueryListRequest struct {
	pop.BaseRequest
	EndUpdateTime *int64 `json:"end_update_time,omitempty"`
	Page *int `json:"page,omitempty"`
	Size *int `json:"size,omitempty"`
	StartUpdateTime *int64 `json:"start_update_time,omitempty"`
}

func (r *PddKttGroupQueryListRequest) GetType() string { return "pdd.ktt.group.query.list" }

func (r *PddKttGroupQueryListRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "end_update_time", r.EndUpdateTime)
	pop.SetParam(m, "page", r.Page)
	pop.SetParam(m, "size", r.Size)
	pop.SetParam(m, "start_update_time", r.StartUpdateTime)
	return m
}
