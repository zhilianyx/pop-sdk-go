package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddSmsDetailbillPushRequest struct {
	pop.BaseRequest
	Account *string `json:"account,omitempty"`
	BatchVersion *int64 `json:"batch_version,omitempty"`
	Date *string `json:"date,omitempty"`
	Details []PddSmsDetailbillPushRequestDetailsItem `json:"details,omitempty"`
}

func (r *PddSmsDetailbillPushRequest) GetType() string { return "pdd.sms.detailbill.push" }

func (r *PddSmsDetailbillPushRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "account", r.Account)
	pop.SetParam(m, "batch_version", r.BatchVersion)
	pop.SetParam(m, "date", r.Date)
	pop.SetParam(m, "details", r.Details)
	return m
}

type PddSmsDetailbillPushRequestDetailsItem struct {
	DeliverTime *string `json:"deliver_time,omitempty"`
	ErrorCode *string `json:"error_code,omitempty"`
	MsgId *int64 `json:"msg_id,omitempty"`
	SubmitTime *string `json:"submit_time,omitempty"`
}
