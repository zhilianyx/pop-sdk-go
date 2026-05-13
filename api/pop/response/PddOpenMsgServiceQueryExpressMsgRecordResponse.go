package response

import "github.com/zhilianyx/pop-sdk-go/pop"

type PddOpenMsgServiceQueryExpressMsgRecordResponse struct {
	pop.PopBaseResponse
	ResultCode *string `json:"result_code,omitempty"`
	ResultMessage *string `json:"result_message,omitempty"`
	SmsSendDetails []PddOpenMsgServiceQueryExpressMsgRecordResponseSmsSendDetailsItem `json:"sms_send_details,omitempty"`
	TotalCount *int64 `json:"total_count,omitempty"`
}

type PddOpenMsgServiceQueryExpressMsgRecordResponseSmsSendDetailsItem struct {
	Content *string `json:"content,omitempty"`
	ErrorCode *int64 `json:"error_code,omitempty"`
	OutId *string `json:"out_id,omitempty"`
	PhoneNumber *string `json:"phone_number,omitempty"`
	ReceiveTime *string `json:"receive_time,omitempty"`
	SendStatus *int `json:"send_status,omitempty"`
	SendTime *string `json:"send_time,omitempty"`
	TemplateCode *int64 `json:"template_code,omitempty"`
}
