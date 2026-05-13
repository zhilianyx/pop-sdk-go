package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddPopMallBindTicketGetRequest struct {
	pop.BaseRequest
	ExternalUid *string `json:"external_uid,omitempty"`
	MallList []*int64 `json:"mall_list,omitempty"`
}

func (r *PddPopMallBindTicketGetRequest) GetType() string { return "pdd.pop.mall.bind.ticket.get" }

func (r *PddPopMallBindTicketGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "external_uid", r.ExternalUid)
	pop.SetParam(m, "mall_list", r.MallList)
	return m
}
