package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddKnockSupplierQueryMemberInfoByUserNumberRequest struct {
	pop.BaseRequest
	Request *PddKnockSupplierQueryMemberInfoByUserNumberRequestRequest `json:"request,omitempty"`
}

func (r *PddKnockSupplierQueryMemberInfoByUserNumberRequest) GetType() string { return "pdd.knock.supplier.query.member.info.by.user.number" }

func (r *PddKnockSupplierQueryMemberInfoByUserNumberRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "request", r.Request)
	return m
}

type PddKnockSupplierQueryMemberInfoByUserNumberRequestRequest struct {
	UserNumbers []*string `json:"user_numbers,omitempty"`
}
