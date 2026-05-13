package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddMallInfoGroupListStoreGetRequest struct {
	pop.BaseRequest
	GroupId *int64 `json:"group_id,omitempty"`
	PageNumber *int `json:"page_number,omitempty"`
	PageSize *int `json:"page_size,omitempty"`
}

func (r *PddMallInfoGroupListStoreGetRequest) GetType() string { return "pdd.mall.info.group.list.store.get" }

func (r *PddMallInfoGroupListStoreGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "group_id", r.GroupId)
	pop.SetParam(m, "page_number", r.PageNumber)
	pop.SetParam(m, "page_size", r.PageSize)
	return m
}
