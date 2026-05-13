package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddPopMallBindTokenGetRequest struct {
	pop.BaseRequest
	BindCode *string `json:"bind_code,omitempty"`
	ExternalUid *string `json:"external_uid,omitempty"`
	MallList []*int64 `json:"mall_list,omitempty"`
}

func (r *PddPopMallBindTokenGetRequest) GetType() string { return "pdd.pop.mall.bind.token.get" }

func (r *PddPopMallBindTokenGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "bind_code", r.BindCode)
	pop.SetParam(m, "external_uid", r.ExternalUid)
	pop.SetParam(m, "mall_list", r.MallList)
	return m
}
