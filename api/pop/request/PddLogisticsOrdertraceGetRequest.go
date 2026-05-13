package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddLogisticsOrdertraceGetRequest struct {
	pop.BaseRequest
	CompanyCode *string `json:"company_code,omitempty"`
	MailNo *string `json:"mail_no,omitempty"`
}

func (r *PddLogisticsOrdertraceGetRequest) GetType() string { return "pdd.logistics.ordertrace.get" }

func (r *PddLogisticsOrdertraceGetRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "company_code", r.CompanyCode)
	pop.SetParam(m, "mail_no", r.MailNo)
	return m
}
