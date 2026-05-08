package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddDdkGoodsPidQueryRequest struct {
	pop.BaseRequest
	Page *int `json:"page,omitempty"`
	PageSize *int `json:"page_size,omitempty"`
	PidList []*string `json:"pid_list,omitempty"`
	Status *int `json:"status,omitempty"`
}

func (r *PddDdkGoodsPidQueryRequest) GetType() string { return "pdd.ddk.goods.pid.query" }

func (r *PddDdkGoodsPidQueryRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "page", r.Page)
	pop.SetParam(m, "page_size", r.PageSize)
	pop.SetParam(m, "pid_list", r.PidList)
	pop.SetParam(m, "status", r.Status)
	return m
}
