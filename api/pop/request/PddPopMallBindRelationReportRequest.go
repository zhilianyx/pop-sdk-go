package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddPopMallBindRelationReportRequest struct {
	pop.BaseRequest
	BindAt *int64 `json:"bind_at,omitempty"`
	BindType *int `json:"bind_type,omitempty"`
	ExternalUid *string `json:"external_uid,omitempty"`
	InviteeMallId *int64 `json:"invitee_mall_id,omitempty"`
	InviterMallId *int64 `json:"inviter_mall_id,omitempty"`
	MallList []*int64 `json:"mall_list,omitempty"`
}

func (r *PddPopMallBindRelationReportRequest) GetType() string { return "pdd.pop.mall.bind.relation.report" }

func (r *PddPopMallBindRelationReportRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "bind_at", r.BindAt)
	pop.SetParam(m, "bind_type", r.BindType)
	pop.SetParam(m, "external_uid", r.ExternalUid)
	pop.SetParam(m, "invitee_mall_id", r.InviteeMallId)
	pop.SetParam(m, "inviter_mall_id", r.InviterMallId)
	pop.SetParam(m, "mall_list", r.MallList)
	return m
}
