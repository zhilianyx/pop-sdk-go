package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddKnockSupplierQueryMemberInfoByKnockIdRequest struct {
	pop.BaseRequest
	Request *PddKnockSupplierQueryMemberInfoByKnockIdRequestRequest `json:"request,omitempty"`
}

func (r *PddKnockSupplierQueryMemberInfoByKnockIdRequest) GetType() string { return "pdd.knock.supplier.query.member.info.by.knock.id" }

func (r *PddKnockSupplierQueryMemberInfoByKnockIdRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "request", r.Request)
	return m
}

type PddKnockSupplierQueryMemberInfoByKnockIdRequestRequest struct {
	KnockIdList []*string `json:"knock_id_list,omitempty"`
}
