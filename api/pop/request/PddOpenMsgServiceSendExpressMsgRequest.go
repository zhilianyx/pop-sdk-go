package request

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddOpenMsgServiceSendExpressMsgRequest struct {
	pop.BaseRequest
	OutId *string `json:"out_id,omitempty"`
	SignName *string `json:"sign_name,omitempty"`
	SmsUpExtendCode *string `json:"sms_up_extend_code,omitempty"`
	TemplateCode *int64 `json:"template_code,omitempty"`
	WaybillCodes []*string `json:"waybill_codes,omitempty"`
	WpCode *string `json:"wp_code,omitempty"`
}

func (r *PddOpenMsgServiceSendExpressMsgRequest) GetType() string { return "pdd.open.msg.service.send.express.msg" }

func (r *PddOpenMsgServiceSendExpressMsgRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "out_id", r.OutId)
	pop.SetParam(m, "sign_name", r.SignName)
	pop.SetParam(m, "sms_up_extend_code", r.SmsUpExtendCode)
	pop.SetParam(m, "template_code", r.TemplateCode)
	pop.SetParam(m, "waybill_codes", r.WaybillCodes)
	pop.SetParam(m, "wp_code", r.WpCode)
	return m
}
