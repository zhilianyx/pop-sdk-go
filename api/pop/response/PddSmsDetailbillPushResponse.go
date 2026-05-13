package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddSmsDetailbillPushResponse struct {
	pop.PopBaseResponse
	SmsDetailbillPushResposne *PddSmsDetailbillPushResponseSmsDetailbillPushResposne `json:"sms_detailbill_push_resposne,omitempty"`
}

type PddSmsDetailbillPushResponseSmsDetailbillPushResposne struct {
	Success *bool `json:"success,omitempty"`
}
