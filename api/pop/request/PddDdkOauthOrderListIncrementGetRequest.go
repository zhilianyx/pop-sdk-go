package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddDdkOauthOrderListIncrementGetRequest struct {
	pop.BaseRequest
	EndUpdateTime *int64 `json:"end_update_time,omitempty"`
	Page *int `json:"page,omitempty"`
	PageSize *int `json:"page_size,omitempty"`
	StartUpdateTime *int64 `json:"start_update_time,omitempty"`
}

func (r *PddDdkOauthOrderListIncrementGetRequest) GetType() string { return "pdd.ddk.oauth.order.list.increment.get" }

func (r *PddDdkOauthOrderListIncrementGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "end_update_time", r.EndUpdateTime)
	pop.SetParam(m, "page", r.Page)
	pop.SetParam(m, "page_size", r.PageSize)
	pop.SetParam(m, "start_update_time", r.StartUpdateTime)
	return m
}
