package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddMallInfoGroupQueryPostRequest struct {
	pop.BaseRequest
	PageNumber *int `json:"page_number,omitempty"`
	PageSize *int `json:"page_size,omitempty"`
}

func (r *PddMallInfoGroupQueryPostRequest) GetType() string { return "pdd.mall.info.group.query.post" }

func (r *PddMallInfoGroupQueryPostRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "page_number", r.PageNumber)
	pop.SetParam(m, "page_size", r.PageSize)
	return m
}
