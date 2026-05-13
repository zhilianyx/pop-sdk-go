package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddDdkOauthGoodsPidQueryRequest struct {
	pop.BaseRequest
	Page *int `json:"page,omitempty"`
	PageSize *int `json:"page_size,omitempty"`
	PidList []*string `json:"pid_list,omitempty"`
}

func (r *PddDdkOauthGoodsPidQueryRequest) GetType() string { return "pdd.ddk.oauth.goods.pid.query" }

func (r *PddDdkOauthGoodsPidQueryRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "page", r.Page)
	pop.SetParam(m, "page_size", r.PageSize)
	pop.SetParam(m, "pid_list", r.PidList)
	return m
}
