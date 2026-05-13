package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddKnockSupplierQueryMemberInfoByMobileMd5Request struct {
	pop.BaseRequest
	Request *PddKnockSupplierQueryMemberInfoByMobileMd5RequestRequest `json:"request,omitempty"`
}

func (r *PddKnockSupplierQueryMemberInfoByMobileMd5Request) GetType() string { return "pdd.knock.supplier.query.member.info.by.mobile.md5" }

func (r *PddKnockSupplierQueryMemberInfoByMobileMd5Request) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "request", r.Request)
	return m
}

type PddKnockSupplierQueryMemberInfoByMobileMd5RequestRequest struct {
	Md5Mobiles []*string `json:"md5_mobiles,omitempty"`
}
