package request

import "github.com/gavin5210/pop-sdk-go/pop"

type PddOpenMsgServiceQueryExpressMsgRecordRequest struct {
	pop.BaseRequest
	BizId *string `json:"biz_id,omitempty"`
	PageNumber *int `json:"page_number,omitempty"`
	PageSize *int `json:"page_size,omitempty"`
	SendDate *string `json:"send_date,omitempty"`
	WaybillCode *string `json:"waybill_code,omitempty"`
	WpCode *string `json:"wp_code,omitempty"`
}

func (r *PddOpenMsgServiceQueryExpressMsgRecordRequest) GetType() string { return "pdd.open.msg.service.query.express.msg.record" }

func (r *PddOpenMsgServiceQueryExpressMsgRecordRequest) GetUserParams() map[string]string {
	m := map[string]string{}
	pop.SetParam(m, "biz_id", r.BizId)
	pop.SetParam(m, "page_number", r.PageNumber)
	pop.SetParam(m, "page_size", r.PageSize)
	pop.SetParam(m, "send_date", r.SendDate)
	pop.SetParam(m, "waybill_code", r.WaybillCode)
	pop.SetParam(m, "wp_code", r.WpCode)
	return m
}
